package server

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// Plans (plans.go): Free allows 100 dishes and 1 branch; Pro and Business have no dish limit.

// fillDishes adds plain dishes to branch rid until the business has n dishes in use.
func fillDishes(t *testing.T, a *App, rid int64, n int) {
	t.Helper()
	var bid int64
	a.db.QueryRow(`SELECT business_id FROM restaurants WHERE id=?`, rid).Scan(&bid)
	p, err := bizPlan(a.db, bid, false)
	if err != nil {
		t.Fatal(err)
	}
	if n > p.Used {
		a.db.Exec(`INSERT INTO menu_categories(restaurant_id,name_en) SELECT ?,'Fillers' WHERE NOT EXISTS (SELECT 1 FROM menu_categories WHERE restaurant_id=?)`, rid, rid)
		if _, err := a.db.Exec(`INSERT INTO menu_items(restaurant_id,category_id,name_en,price)
			SELECT ?,(SELECT MIN(id) FROM menu_categories WHERE restaurant_id=?),'Filler '||g,1000 FROM generate_series(1,?) g`, rid, rid, n-p.Used); err != nil {
			t.Fatal(err)
		}
	}
}

func demoBiz(a *App) int64 {
	var bid int64
	a.db.QueryRow(`SELECT business_id FROM restaurants WHERE slug='demo'`).Scan(&bid)
	return bid
}

func dishCount(t *testing.T, a *App) int {
	t.Helper()
	p, err := bizPlan(a.db, demoBiz(a), false)
	if err != nil {
		t.Fatal(err)
	}
	return p.Used
}

func addDish(owner *tclient, a *App, name string) string {
	var cat int64
	a.db.QueryRow(`SELECT MIN(id) FROM menu_categories WHERE restaurant_id=?`, demoID(a)).Scan(&cat)
	_, body := owner.do("POST", "/owner/items", url.Values{"category_id": {fmt.Sprint(cat)}, "name_en": {name}, "price": {"100"}})
	return body
}

func TestFreePlanStopsAtHundredDishes(t *testing.T) {
	a, srv := testApp(t)
	owner := demoOwner(t, srv)
	fillDishes(t, a, demoID(a), 99)
	if body := owner.get("/owner/menu"); !strings.Contains(body, "99 of 100 dishes") || !strings.Contains(body, "Free plan") {
		t.Error("the menu page does not show the plan and how much is used")
	}
	addDish(owner, a, "Number 100")
	if n := dishCount(t, a); n != 100 {
		t.Fatalf("%d dishes after adding the 100th", n)
	}
	body := addDish(owner, a, "Number 101")
	if n := dishCount(t, a); n != 100 {
		t.Fatalf("%d dishes: the Free plan let a 101st in", n)
	}
	if !strings.Contains(body, "allows 100 dishes") || !strings.Contains(body, "Your menu is full") {
		t.Error("the owner is not told why the dish was not added")
	}
	// What is already there keeps working: dishes can still be edited, and deleting one makes room.
	var id int64
	a.db.QueryRow(`SELECT id FROM menu_items WHERE name_en='Number 100'`).Scan(&id)
	owner.do("POST", fmt.Sprintf("/owner/items/%d/delete", id), nil)
	addDish(owner, a, "Number 101")
	if n := dishCount(t, a); n != 100 {
		t.Fatalf("%d dishes after deleting one and adding one", n)
	}
}

func TestDishLimitHoldsUnderParallelAdds(t *testing.T) {
	a, srv := testApp(t)
	fillDishes(t, a, demoID(a), 95)
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			owner := demoOwner(t, srv)
			addDish(owner, a, fmt.Sprint("Rush ", i))
		}(i)
	}
	wg.Wait()
	if n := dishCount(t, a); n != 100 {
		t.Fatalf("%d dishes after 12 adds at once from 95, want exactly 100", n)
	}
}

func TestPaidPlansHaveNoDishLimitUntilTheyEnd(t *testing.T) {
	a, srv := testApp(t)
	owner := demoOwner(t, srv)
	fillDishes(t, a, demoID(a), 100)
	a.db.Exec(`UPDATE businesses SET plan='pro',plan_until=? WHERE id=?`, now()+86400, demoBiz(a))
	addDish(owner, a, "Pro dish")
	if n := dishCount(t, a); n != 101 {
		t.Fatalf("%d dishes on Pro, want 101", n)
	}
	if body := owner.get("/owner/menu"); !strings.Contains(body, "Unlimited dishes") || !strings.Contains(body, "paid until") {
		t.Error("the menu page does not show the Pro plan and its paid-until day")
	}
	// The paid time ends: the Free limits are back, and nothing is removed.
	a.db.Exec(`UPDATE businesses SET plan_until=? WHERE id=?`, now()-1, demoBiz(a))
	addDish(owner, a, "After the end")
	if n := dishCount(t, a); n != 101 {
		t.Fatalf("%d dishes after the plan ended, want the 101 it had", n)
	}
	if body := owner.get("/owner/menu"); !strings.Contains(body, "Pro plan ended on") {
		t.Error("the owner is not told the paid plan ended")
	}
	// Business also has no limit.
	a.db.Exec(`UPDATE businesses SET plan='business',plan_until=0 WHERE id=?`, demoBiz(a))
	addDish(owner, a, "Business dish")
	if n := dishCount(t, a); n != 102 {
		t.Fatalf("%d dishes on Business, want 102", n)
	}
}

func TestBranchCopyAndRestoreKeepTheDishLimit(t *testing.T) {
	a, srv := testApp(t)
	owner := demoOwner(t, srv)
	a.db.Exec(`UPDATE businesses SET max_branches=3 WHERE id=?`, demoBiz(a)) // a business from before plans
	fillDishes(t, a, demoID(a), 60)

	// Copying 60 dishes would make 120.
	_, body := owner.do("POST", "/owner/branches", url.Values{"branch_name": {"Gulshan"}, "from": {fmt.Sprint(demoID(a))}, "copy_menu": {"1"}})
	var n int
	a.db.QueryRow(`SELECT COUNT(*) FROM restaurants WHERE business_id=?`, demoBiz(a)).Scan(&n)
	if n != 1 || !strings.Contains(body, "That adds 60 dishes") {
		t.Fatalf("a menu copy past the dish limit: %d branches", n)
	}
	// Without the menu the branch is added.
	owner.do("POST", "/owner/branches", url.Values{"branch_name": {"Gulshan"}, "from": {fmt.Sprint(demoID(a))}})
	var gul int64
	if a.db.QueryRow(`SELECT id FROM restaurants WHERE branch_name='Gulshan'`).Scan(&gul) != nil {
		t.Fatal("branch without the menu not added")
	}

	// An archived branch's dishes don't count, and bringing it back must fit.
	fillDishes(t, a, gul, 90) // 30 in Gulshan
	owner.do("POST", fmt.Sprintf("/owner/branches/%d/status", gul), url.Values{"status": {"archived"}})
	fillDishes(t, a, demoID(a), 100)
	_, body = owner.do("POST", fmt.Sprintf("/owner/branches/%d/status", gul), url.Values{"status": {"active"}})
	var status string
	a.db.QueryRow(`SELECT status FROM restaurants WHERE id=?`, gul).Scan(&status)
	if status != "archived" || !strings.Contains(body, "bringing it back") {
		t.Fatalf("an archived branch came back past the dish limit: %s", status)
	}
	a.db.Exec(`UPDATE businesses SET plan='pro' WHERE id=?`, demoBiz(a))
	owner.do("POST", fmt.Sprintf("/owner/branches/%d/status", gul), url.Values{"status": {"active"}})
	a.db.QueryRow(`SELECT status FROM restaurants WHERE id=?`, gul).Scan(&status)
	if status != "active" {
		t.Fatalf("on Pro the branch did not come back: %s", status)
	}
}

func TestSignupStartsOnFree(t *testing.T) {
	a, srv := testApp(t)
	c := newTClient(t, srv)
	c.do("POST", "/signup", url.Values{"restaurant": {"Star Kabab"}, "name": {"Karim"}, "phone": {"01920000000"},
		"email": {"karim@example.com"}, "password": {"secretpass"}})
	var plan string
	var max int
	if err := a.db.QueryRow(`SELECT b.plan,b.max_branches FROM businesses b WHERE b.name='Star Kabab'`).Scan(&plan, &max); err != nil {
		t.Fatal(err)
	}
	if plan != "free" || max != 1 {
		t.Fatalf("new business on %s with %d branches, want free and 1", plan, max)
	}
	c.do("POST", "/owner/branches", url.Values{"branch_name": {"Second"}})
	var n int
	a.db.QueryRow(`SELECT COUNT(*) FROM restaurants r JOIN businesses b ON b.id=r.business_id WHERE b.name='Star Kabab'`).Scan(&n)
	if n != 1 {
		t.Errorf("Free plan has %d branches, want 1", n)
	}
}

func TestAdminSetsThePlan(t *testing.T) {
	a, fm, c := mailApp(t)
	CreateAdmin(a.db, "admin@example.com", "a-long-admin-password")
	adminLogin(t, c, fm, "admin@example.com", "a-long-admin-password")
	bid := demoBiz(a)
	page := fmt.Sprintf("/admin/businesses/%d", bid)
	plan := func() (key string, until int64, max int) {
		a.db.QueryRow(`SELECT plan,plan_until,max_branches FROM businesses WHERE id=?`, bid).Scan(&key, &until, &max)
		return
	}

	// Wrong input changes nothing.
	for _, f := range []url.Values{
		{"plan": {"gold"}},
		{"plan": {"pro"}, "until": {"not a date"}},
		{"plan": {"pro"}, "until": {"2020-01-01"}},
		{"plan": {"pro"}, "until": {time.Now().AddDate(6, 0, 0).Format("2006-01-02")}},
	} {
		c.do("POST", page+"/plan", f)
		if k, _, _ := plan(); k != "free" {
			t.Fatalf("%v changed the plan to %s", f, k)
		}
	}

	// Pro until a day: the branch limit follows the plan, and the change is logged with the note.
	day := time.Now().In(a.loc).AddDate(0, 1, 0)
	_, body := c.do("POST", page+"/plan", url.Values{"plan": {"pro"}, "until": {day.Format("2006-01-02")}, "note": {"bKash TrxID 9KX2"}})
	k, until, max := plan()
	wantUntil := time.Date(day.Year(), day.Month(), day.Day()+1, 0, 0, 0, 0, a.loc).Unix()
	if k != "pro" || until != wantUntil || max != 10 {
		t.Fatalf("plan %s until %d with %d branches; want pro until %d with 10", k, until, max, wantUntil)
	}
	if !strings.Contains(body, "Free → Pro until "+day.Format("2 Jan 2006")) || !strings.Contains(body, "bKash TrxID 9KX2") {
		t.Error("the admin log does not show the plan change and the note")
	}
	// Renewing the same plan keeps a branch limit the admin raised by hand.
	c.do("POST", page+"/branches", url.Values{"max_branches": {"7"}})
	c.do("POST", page+"/plan", url.Values{"plan": {"pro"}, "until": {day.AddDate(0, 1, 0).Format("2006-01-02")}})
	if _, _, max := plan(); max != 7 {
		t.Errorf("renewing Pro changed the branch limit to %d", max)
	}
	// Business: no branch limit. The admin's branch form can set one again, and empty means none.
	c.do("POST", page+"/plan", url.Values{"plan": {"business"}})
	if k, _, max := plan(); k != "business" || max != 0 {
		t.Errorf("business plan: %s with branch limit %d, want 0 (no limit)", k, max)
	}
	c.do("POST", page+"/branches", url.Values{"max_branches": {"12"}})
	c.do("POST", page+"/branches", url.Values{"max_branches": {""}})
	if _, _, max := plan(); max != 0 {
		t.Errorf("an empty branch limit saved %d, want 0 (no limit)", max)
	}
	if body := c.get(page); !strings.Contains(body, "12 → no limit") {
		t.Error("the admin log does not show the limit being removed")
	}
	// Back to Free: no end date, Free's branch limit.
	c.do("POST", page+"/plan", url.Values{"plan": {"free"}, "until": {day.Format("2006-01-02")}})
	if k, until, max := plan(); k != "free" || until != 0 || max != 1 {
		t.Errorf("free plan: %s until %d with %d branches", k, until, max)
	}

	// The list filters by plan.
	a.db.Exec(`UPDATE businesses SET plan='business' WHERE id=?`, bid)
	if body := c.get("/admin?plan=business"); !strings.Contains(body, "Demo Kitchen") {
		t.Error("the Business filter misses the demo")
	}
	if body := c.get("/admin?plan=free"); strings.Contains(body, "Demo Kitchen") {
		t.Error("the Free filter lists a Business plan")
	}

	// A restaurant login can't set a plan.
	jar, _ := cookiejar.New(nil)
	owner := &tclient{t, &http.Client{Jar: jar}, c.url}
	owner.do("POST", "/login", url.Values{"phone": {"01700000000"}, "password": {"demo1234"}})
	owner.do("POST", page+"/plan", url.Values{"plan": {"pro"}})
	if k, _, _ := plan(); k != "business" {
		t.Errorf("an owner changed their own plan to %s", k)
	}
}

func TestAdminSeesBusinessDetails(t *testing.T) {
	a, fm, c := mailApp(t)
	CreateAdmin(a.db, "admin@example.com", "a-long-admin-password")
	adminLogin(t, c, fm, "admin@example.com", "a-long-admin-password")
	bid := demoBiz(a)
	page := fmt.Sprintf("/admin/businesses/%d", bid)
	a.db.Exec(`INSERT INTO staff_users(restaurant_id,name,phone,password_hash,role) VALUES(?,'Kamal Cook','01755555555','x','kitchen')`, demoID(a))
	a.db.Exec(`INSERT INTO audit_log(restaurant_id,staff_name,action,detail,created_at) VALUES(?,'Demo Owner','price changed','Kacchi: 300 → 350',?)`, demoID(a), now())

	code, body := c.do("GET", page, nil)
	if code != http.StatusOK {
		t.Fatalf("business page: %d", code)
	}
	for _, want := range []string{"Demo Owner", "Kamal Cook", "01755555555", "Kitchen", "price changed", "Kacchi: 300 → 350", "Paid sales", "Free"} {
		if !strings.Contains(body, want) {
			t.Errorf("business page lacks %q", want)
		}
	}
	if strings.Contains(body, "password_hash") || strings.Contains(body, "$2a$") {
		t.Error("business page shows a password hash")
	}
	code, body = c.do("GET", fmt.Sprintf("%s/menu/%d", page, demoID(a)), nil)
	if code != http.StatusOK || !strings.Contains(body, "Kacchi Biryani") || !strings.Contains(body, "read only") {
		t.Fatalf("branch menu: %d", code)
	}
	// A branch of another business is not found under this one.
	var other int64
	a.db.QueryRow(`SELECT id FROM restaurants WHERE business_id!=? LIMIT 1`, bid).Scan(&other)
	if other == 0 {
		a.db.QueryRow(`INSERT INTO businesses(name,created_at) VALUES('Other',0) RETURNING id`).Scan(&other)
		a.db.QueryRow(`INSERT INTO restaurants(business_id,name,slug,created_at) VALUES(?,'Other','other1',0) RETURNING id`, other).Scan(&other)
	}
	if code, _ := c.do("GET", fmt.Sprintf("%s/menu/%d", page, other), nil); code != http.StatusNotFound {
		t.Errorf("another business's menu under this one: %d", code)
	}
	// Without an admin login the pages are closed.
	anon := &tclient{t, &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, c.url}
	if code, _ := anon.do("GET", page, nil); code != http.StatusSeeOther {
		t.Errorf("business page without a login: %d", code)
	}
}

func TestBusinessPlanHasNoBranchLimit(t *testing.T) {
	a, srv := testApp(t)
	owner := demoOwner(t, srv)
	a.db.Exec(`UPDATE businesses SET plan='business',max_branches=0 WHERE id=?`, demoBiz(a))
	for i := 0; i < 12; i++ {
		owner.do("POST", "/owner/branches", url.Values{"branch_name": {fmt.Sprint("B", i)}})
	}
	var n int
	a.db.QueryRow(`SELECT COUNT(*) FROM restaurants WHERE business_id=?`, demoBiz(a)).Scan(&n)
	if n != 13 {
		t.Fatalf("%d branches on Business, want 13", n)
	}
	if body := owner.get("/owner/branches"); !strings.Contains(body, "13 in use, no limit") || !strings.Contains(body, "unlimited branches") {
		t.Error("the Branches page does not say there is no limit")
	}
	// When the paid time ends, Free's 1 branch applies to new ones; the 13 stay.
	a.db.Exec(`UPDATE businesses SET plan_until=? WHERE id=?`, now()-1, demoBiz(a))
	owner.do("POST", "/owner/branches", url.Values{"branch_name": {"One more"}})
	a.db.QueryRow(`SELECT COUNT(*) FROM restaurants WHERE business_id=?`, demoBiz(a)).Scan(&n)
	if n != 13 {
		t.Fatalf("%d branches after Business ended, want the 13 it had", n)
	}
}

func TestHomeShowsThePlans(t *testing.T) {
	_, srv := testApp(t)
	body := newTClient(t, srv).get("/")
	for _, want := range []string{`id="plans"`, "Free", "Up to 100 dishes", "Pro", "10 branches", "Business", "Unlimited branches", "Start free"} {
		if !strings.Contains(body, want) {
			t.Errorf("home page lacks %q", want)
		}
	}
}
