package server

import (
	"bytes"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"bosho/internal/config"
	"bosho/internal/i18n"
)

// adminPages renders every admin page in lang, with data that fills each of their branches, and
// returns the HTML by page name.
func adminPages(t *testing.T, lang string) map[string]string {
	t.Helper()
	tpl, err := newTemplates()
	if err != nil {
		t.Fatal(err)
	}
	ad := &Admin{ID: 1, Email: "admin@example.com"}
	base := func(m M) M {
		m["Lang"], m["Langs"], m["Path"] = lang, []string{"en", lang}, "/admin"
		return m
	}
	b := adminBizRow{ID: 7, Name: "Kacchi Ghar", Owner: "Karim", Phone: "01700000000", Email: "k@example.com",
		Branches: 2, Max: 3, Created: 1, OrdersToday: 4, Orders: 40, Verify: "mixed", PlanKey: "pro", PlanUntil: 1, Dishes: 12}
	ended := b
	ended.ID, ended.Verified, ended.PlanKey, ended.Max = 8, true, "free", 0
	set := outreachSettings{First: defaultFirstMsg, Follow: defaultFollowMsg, TestPhone: "8801754000000"}
	leads := []Lead{
		{ID: 1, Restaurant: "Kacchi Ghar", Phone: "8801712345678", Area: "Mirpur", Status: "new", Chat: "https://wa.me/1"},
		{ID: 2, Restaurant: "Cafe Nook", Phone: "8801812345678", Status: "sent", SentAt: 1, FollowedAt: 2, Chat: "https://wa.me/2"},
		{ID: 3, Restaurant: "Tea Corner", Email: "tea@example.com", Status: "new", Note: "owner Karim"},
	}
	cats := []Cat{{ID: 1, NameEn: "Biryani", Items: []Item{{ID: 1, NameEn: "Kacchi", Prep: 15, Options: []Opt{{}}, Photo: "x.jpg", Featured: true}}}}
	pages := map[string]M{
		"admin_login": {"Err": "x"},
		"admin_code":  {"Err": "x"},
		"admin_home": {"Admin": ad, "Rows": []adminBizRow{b, ended}, "Q": "", "PlanFilter": "", "Businesses": 2, "BranchCount": 3,
			"Pro": 1, "BusinessPlan": 0, "Ended": 1, "Free": 1, "EmailVerify": true},
		"admin_business": {"Admin": ad, "B": b, "Tagline": "Best", "Color": "#8f1d21", "Logo": "l.png",
			"Branches": []adminBranchRow{{ID: 1, Label: "Mirpur", Code: "MIR", Status: "closed", Phone: "0170", Address: "Road 1", Reviews: 2, Rating: 4.5}, {ID: 2, Label: "Old", Status: "archived"}, {ID: 3, Label: "Main", Status: "active"}},
			"Total":    adminBranchRow{Reviews: 2, Rating: 4.5}, "Staff": []adminStaffRow{{Name: "Karim", Role: "owner"}, {Name: "Kamal", Role: "kitchen"}},
			"Plans": plans, "FreePlan": freePlan, "PlanEnd": "1 Jan 2027", "EmailVerify": false, "Saved": true, "Err": "x"},
		"admin_menu": {"Admin": ad, "BizID": 7, "Business": "Kacchi Ghar", "Branch": "Mirpur", "Status": "closed", "Cats": cats, "Dishes": 1},
		"admin_outreach": {"Admin": ad, "Leads": leads, "Tab": "all", "Tabs": leadTabs, "Counts": map[string]int{"todo": 1},
			"Q": "", "Today": 20, "Daily": dailyOutreach, "Statuses": leadStatus, "Set": set, "Picture": "/uploads/a.png",
			"TestFirst": "https://wa.me/t", "TestFollow": "https://wa.me/f"},
	}
	out := map[string]string{}
	for name, data := range pages {
		var buf bytes.Buffer
		if err := tpl.ExecuteTemplate(&buf, name, base(data)); err != nil {
			t.Fatalf("%s in %s: %v", name, lang, err)
		}
		out[name] = buf.String()
	}
	// an empty list and an empty business page have their own texts
	for name, data := range map[string]M{
		"admin_home":     {"Admin": ad, "Q": "x", "PlanFilter": ""},
		"admin_outreach": {"Admin": ad, "Tab": "todo", "Counts": map[string]int{}, "Set": set, "Today": 0, "Daily": dailyOutreach},
		"admin_menu":     {"Admin": ad, "Status": "archived", "Cats": []Cat{{NameEn: "Empty"}}},
	} {
		var buf bytes.Buffer
		if err := tpl.ExecuteTemplate(&buf, name, base(data)); err != nil {
			t.Fatalf("empty %s in %s: %v", name, lang, err)
		}
		out[name+"_empty"] = buf.String()
	}
	return out
}

// The admin pages are in the admin's language, right to left in Arabic, with a language menu,
// and no English text is left on them apart from names (Bosho, Free, Pro, Business, WhatsApp, CSV
// column names) and the data shown.
func TestAdminPagesTranslated(t *testing.T) {
	tags := regexp.MustCompile(`(?s)<script.*?</script>|<style.*?</style>|<[^>]*>`)
	// English words of the admin panel's texts; none should be left in another language.
	english := regexp.MustCompile(`\b(Businesses|Branches|branches|dishes|Search|Owner|Phone|Plan|Save|Status|Delete|Restaurant|Messages|Picture|picture|Login|Log in|Log out|Continue|Password|Sent|Follow-up|Open chat|Mark sent|Download|Import|Saved|Nothing|No dishes|Menu|read only|categories|orders|confirmed|since|joined|active|limit|required|Platform)\b`)
	for _, l := range []string{"bn", "hi", "ar"} {
		for name, html := range adminPages(t, l) {
			if !strings.Contains(html, `<html lang="`+l+`" dir="`+i18n.Dir(l)+`">`) {
				t.Errorf("%s in %s: wrong <html> tag", name, l)
			}
			if !strings.Contains(html, `class="langpick"`) {
				t.Errorf("%s in %s: no language menu", name, l)
			}
			text := tags.ReplaceAllString(html, " ")
			// data and names that stay as they are
			for _, keep := range []string{defaultFirstMsg, defaultFollowMsg, "Kacchi Ghar", "Demo Restaurant"} {
				text = strings.ReplaceAll(text, keep, "")
			}
			if m := english.FindAllString(text, -1); len(m) > 0 {
				t.Errorf("%s in %s: English left: %v", name, l, m)
			}
			for _, attr := range regexp.MustCompile(`(?:placeholder|aria-label|alt|data-confirm)="([^"]*)"`).FindAllStringSubmatch(html, -1) {
				if english.MatchString(attr[1]) {
					t.Errorf("%s in %s: English attribute %q", name, l, attr[0])
				}
			}
		}
	}
	ar := adminPages(t, "ar")
	for name, want := range map[string]string{"admin_login": "دخول المشرف", "admin_home": "الأنشطة التجارية", "admin_business": "حد الفروع", "admin_outreach": "فتح المحادثة", "admin_menu": "للعرض فقط"} {
		if !strings.Contains(ar[name], want) {
			t.Errorf("%s in Arabic lacks %q", name, want)
		}
	}
	// English stays as it was
	en := adminPages(t, "en")
	for name, want := range map[string]string{"admin_login": "Admin login", "admin_business": "Paid sales, all time", "admin_menu": "read only", "admin_outreach": "Follow-up due"} {
		if !strings.Contains(en[name], want) {
			t.Errorf("%s in English lacks %q", name, want)
		}
	}
}

// In an Arab country, an admin who picked Arabic gets the login page and its errors in Arabic,
// right to left, with the language menu; elsewhere the page stays English with no menu.
func TestAdminLoginInArabic(t *testing.T) {
	_, srv := testAppWith(t, config.Config{Demo: true, CountryOverride: "SA"})
	c := newTClient(t, srv)
	u, _ := url.Parse(srv.URL)
	c.c.Jar.SetCookies(u, []*http.Cookie{{Name: i18n.Cookie, Value: "ar"}})
	body := c.get("/admin/login")
	if !strings.Contains(body, `<html lang="ar" dir="rtl">`) || !strings.Contains(body, "دخول المشرف") || !strings.Contains(body, `class="langpick"`) {
		t.Fatalf("admin login is not in Arabic:\n%s", body)
	}
	body = c.post("/admin/login", url.Values{"email": {"nobody@example.com"}, "password": {"wrong-password"}})
	if !strings.Contains(body, i18n.T("ar", "a_err_wrong")) {
		t.Error("the wrong-password message is not in Arabic")
	}

	_, srv = testAppWith(t, config.Config{Demo: true, CountryOverride: "US"})
	c = newTClient(t, srv)
	u, _ = url.Parse(srv.URL)
	c.c.Jar.SetCookies(u, []*http.Cookie{{Name: i18n.Cookie, Value: "ar"}})
	if body := c.get("/admin/login"); !strings.Contains(body, "Admin login") || strings.Contains(body, `class="langpick"`) {
		t.Error("outside the Arab countries the admin login is not English only")
	}
}
