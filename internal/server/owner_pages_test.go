package server

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"
)

// The owner pages render with typical data, without a database: an owner with two branches,
// staff in every role, a menu with an empty category, and the activity log grouped by day.
// A template that fails here would answer 500 to the owner.
func TestOwnerPagesRender(t *testing.T) {
	tpl, err := newTemplates()
	if err != nil {
		t.Fatal(err)
	}
	r := Restaurant{ID: 1, BusinessID: 1, Name: "Kacchi Ghar", BranchName: "Gulshan", Color: "#8f1d21", VAT: 5, Service: 10, IsOpen: true, WarnMinutes: 10, LateMinutes: 20}
	owner := &Staff{ID: 1, Name: "Rahim", Phone: "01910000000", Role: "owner", R: r, Lang: "en",
		Branches: []Branch{{ID: 1, Label: "Gulshan"}, {ID: 2, Label: "Dhanmondi"}}}
	cats := []Cat{
		{ID: 1, Names: Names{"bn": "বিরিয়ানি"}, NameEn: "Biryani", Items: []Item{
			{ID: 7, CatID: 1, Names: Names{"bn": "কাচ্চি"}, NameEn: "Kacchi", Price: 32000, Prep: 15, Available: true, Featured: true, Options: []Opt{{ID: 1, Name: "Large", Extra: 5000}}},
			{ID: 8, CatID: 1, Names: Names{"bn": "তেহারি"}, NameEn: "Tehari", Price: 18000, Prep: 10},
		}},
		{ID: 2, Names: Names{"bn": "পানীয়"}, NameEn: "Drinks"},
	}
	plan := BizPlan{Plan: freePlan, Chosen: freePlan, Used: 2, MaxBranches: 3}
	people := []staffRow{{ID: 1, Name: "Rahim", Phone: "01910000000", Role: "owner"}}
	for i, role := range []string{"manager", "kitchen", "waiter", "cashier"} {
		people = append(people, staffRow{ID: int64(i + 2), Name: "Person " + role, Phone: "0170000000" + fmt.Sprint(i), Role: role, Password: "secret123", CanManage: true})
	}
	all := *owner // "All branches" mode: the activity log gets a branch column
	all.AllBranches = true
	day := auditDay{Label: "Today", Rows: []auditRow{{Who: "Rahim", Action: "bill paid", Detail: "invoice 2", Time: "3:04 pm", Tone: "ok", Branch: "Gulshan"}}}
	pages := map[string]M{
		"owner_menu":     {"Staff": owner, "Page": "menu", "Cats": cats, "Plan": plan, "Add": "dish", "AddCat": int64(1)},
		"owner_item":     {"Staff": owner, "Page": "menu", "It": cats[0].Items[0], "Cats": cats, "AllGroups": []OptGroup{{ID: 1, Name: "Size", Min: 1, Max: 1}}, "Saved": true},
		"owner_staff":    {"Staff": owner, "Page": "staff", "People": people, "Err": "That phone number is taken."},
		"owner_settings": {"Staff": owner, "Page": "settings", "Saved": true, "NetCount": 1},
		"owner_profile": {"Staff": owner, "Page": "profile", "Swatches": Swatches,
			"F": profileForm{Action: "/owner/profile", P: r, Brand: true, Details: true, Override: true}},
		"owner_activity": {"Staff": &all, "Page": "activity", "Days": []auditDay{day}, "Shown": 1, "Total": 1, "Limit": auditLimit,
			"From": "2026-12-01", "To": "2026-12-19", "Today": "2026-12-19", "Filtered": true, "Ranges": []auditRange{{Label: "All time"}}},
		"owner_branches": {"Staff": owner, "Page": "branches", "Plan": plan, "Max": 3, "InUse": 2, "Done": "saved",
			"Rows": []branchRow{{ID: 1, BranchName: "Gulshan", Code: "GUL", Status: "active", Sales: 120000, Tables: 4, People: 3},
				{ID: 2, Status: "closed"}, {ID: 3, BranchName: "Old", Status: "archived"}}},
	}
	wants := map[string][]string{
		"owner_menu":     {`data-dish-search`, `href="/owner/items/7"`, `Add the first dish`, `id="nomatch"`},
		"owner_item":     {`name="price"`, `name="featured"`, `On the menu`, `Delete dish`, `Size`},
		"owner_staff":    {`rolebadge role-kitchen`, `name="role" value="manager"`, `Who sees what`, `Move to another branch`},
		"owner_settings": {`name="is_open"`, `name="require_accept"`, `name="vat"`, `name="warn_minutes"`, `Save settings`},
		"owner_profile":  {`id="pform"`, `id="usebiz"`, `id="brandpart"`, `id="colourpart"`, `id="logofile"`},
		"owner_activity": {`name="from" value="2026-12-01"`, `tone tone-ok`, `<span class="badge">Gulshan</span>`, `Clear`},
		"owner_branches": {`Closed for now`, `Archived`, `name="copy_menu"`, `Edit details`},
	}
	for name, data := range pages {
		var b bytes.Buffer
		if err := tpl.ExecuteTemplate(&b, name, data); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, w := range wants[name] {
			if !strings.Contains(b.String(), w) {
				t.Errorf("%s lacks %q", name, w)
			}
		}
	}
	// My account, for the owner (confirmed email, Google) and for kitchen staff in Bangla, whose
	// password the owner sets.
	cook := &Staff{ID: 5, Name: "Karim", Phone: "01710000000", Role: "kitchen", R: r, Lang: "bn"}
	owner.Email, owner.EmailVerified, owner.HasPassword = "rahim@example.com", true, true
	for _, c := range []struct {
		s    *Staff
		want []string
	}{{owner, []string{`action="/staff/account/email"`, `action="/staff/account/password"`, `rahim@example.com`, `logout-all`}},
		{cook, []string{`কল করুন`, `logout-all`, `মালিক ঠিক করেন`}}} {
		var b bytes.Buffer
		if err := tpl.ExecuteTemplate(&b, "staff_account", M{"Staff": c.s, "Page": "account", "Google": true}); err != nil {
			t.Fatalf("staff_account (%s): %v", c.s.Role, err)
		}
		for _, w := range c.want {
			if !strings.Contains(b.String(), w) {
				t.Errorf("staff_account (%s) lacks %q", c.s.Role, w)
			}
		}
	}
	// With nothing recorded, the activity log says so instead of showing an empty list.
	var b bytes.Buffer
	if err := tpl.ExecuteTemplate(&b, "owner_activity", M{"Staff": owner, "Page": "activity", "Filtered": true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "Nothing recorded in this period") {
		t.Error("an empty filtered activity log does not say so")
	}
}

func TestAuditToneAndDayLabel(t *testing.T) {
	for action, want := range map[string]string{"bill paid": "ok", "closed without payment": "bad", "discount": "warn", "staff added": "info"} {
		if got := auditTone(action); got != want {
			t.Errorf("auditTone(%q) = %q, want %q", action, got, want)
		}
	}
	loc := time.FixedZone("BD", 6*3600)
	today := time.Date(2026, 12, 19, 0, 0, 0, 0, loc)
	for d, want := range map[time.Time]string{
		today:                                   "Today",
		today.AddDate(0, 0, -1):                 "Yesterday",
		time.Date(2026, 12, 2, 0, 0, 0, 0, loc): "Wednesday, 2 December",
		time.Date(2025, 12, 2, 0, 0, 0, 0, loc): "Tue, 2 Dec 2025",
	} {
		if got := dayLabel(d, today); got != want {
			t.Errorf("dayLabel(%s) = %q, want %q", d.Format("2006-01-02"), got, want)
		}
	}
}

// The activity log shows only the days asked for, both ends included, in either order.
func TestActivityFilterByDay(t *testing.T) {
	a, srv := testApp(t)
	owner := newTClient(t, srv)
	owner.do("POST", "/login", url.Values{"phone": {"01700000000"}, "password": {"demo1234"}})
	var rid int64
	a.db.QueryRow(`SELECT id FROM restaurants ORDER BY id LIMIT 1`).Scan(&rid)
	at := func(y int, m time.Month, d int) int64 { return time.Date(y, m, d, 13, 0, 0, 0, a.loc).Unix() }
	for _, e := range []struct {
		detail string
		at     int64
	}{{"entry on the first", at(2026, 11, 1)}, {"entry on the tenth", at(2026, 11, 10)}, {"entry on the twentieth", at(2026, 11, 20)}} {
		a.db.Exec(`INSERT INTO audit_log(restaurant_id,business_id,staff_name,action,detail,created_at)
			VALUES(?,(SELECT business_id FROM restaurants WHERE id=?),'Tester','price changed',?,?)`, rid, rid, e.detail, e.at)
	}
	page := owner.get("/owner/activity?from=2026-11-10&to=2026-11-20")
	if !strings.Contains(page, "entry on the tenth") || !strings.Contains(page, "entry on the twentieth") || strings.Contains(page, "entry on the first") {
		t.Error("from 10 to 20 November does not show exactly the tenth and the twentieth")
	}
	if !strings.Contains(page, "2 entries in this period") {
		t.Error("the filtered log does not count its entries")
	}
	if page := owner.get("/owner/activity?from=2026-11-10&to=2026-11-01"); !strings.Contains(page, "entry on the first") || strings.Contains(page, "entry on the twentieth") {
		t.Error("days given the wrong way round are not swapped")
	}
	if page := owner.get("/owner/activity"); !strings.Contains(page, "entry on the first") || !strings.Contains(page, "entry on the twentieth") {
		t.Error("without days the log does not show everything")
	}
}
