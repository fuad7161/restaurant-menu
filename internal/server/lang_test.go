package server

import (
	"bosho/internal/config"
	"bosho/internal/i18n"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// The language links set the one language cookie: any of the four, and English for anything
// else.
func TestLanguageSwitches(t *testing.T) {
	a := &App{}
	for l, want := range map[string]string{"en": "en", "bn": "bn", "hi": "hi", "ar": "ar", "fr": "en", "": "en"} {
		r := httptest.NewRequest("GET", "/t/abc/lang?l="+l, nil)
		r.SetPathValue("tok", "abc")
		w := httptest.NewRecorder()
		a.gLang(w, r)
		if c := w.Result().Cookies(); len(c) != 1 || c[0].Name != i18n.Cookie || c[0].Value != want {
			t.Errorf("guest ?l=%s: cookies %v, want %s=%s", l, c, i18n.Cookie, want)
		}
		if got := w.Header().Get("Location"); got != "/t/abc" {
			t.Errorf("guest ?l=%s: back to %q", l, got)
		}

		r = httptest.NewRequest("GET", "/staff/lang?l="+l+"&next=/staff/kitchen", nil)
		w = httptest.NewRecorder()
		a.staffLang(w, r, &Staff{Role: "kitchen"})
		if c := w.Result().Cookies(); len(c) != 1 || c[0].Name != i18n.Cookie || c[0].Value != want {
			t.Errorf("staff ?l=%s: cookies %v, want %s=%s", l, c, i18n.Cookie, want)
		}
		if got := w.Header().Get("Location"); got != "/staff/kitchen" {
			t.Errorf("staff ?l=%s: back to %q", l, got)
		}
	}
}

// Guest pages and staff service screens are in the chosen language, right to left in Arabic, with
// a menu of the languages of the restaurant's country. Owner pages stay English and left to right;
// only their sidebar follows the staff member's language.
func TestLanguagePagesRender(t *testing.T) {
	tpl, err := newTemplates()
	if err != nil {
		t.Fatal(err)
	}
	country := map[string]string{"en": "BD", "bn": "BD", "hi": "IN", "ar": "SA"}
	soldOutTitle := map[string]string{"en": "Sold out today", "bn": "আজ যা শেষ", "hi": "आज ख़त्म", "ar": "ما نفد اليوم"}
	render := func(name string, data M) string {
		t.Helper()
		var b bytes.Buffer
		if err := tpl.ExecuteTemplate(&b, name, data); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return b.String()
	}
	for _, l := range i18n.Langs {
		dir := i18n.Dir(l)
		r := Restaurant{ID: 1, Name: "Kacchi Ghar", Color: "#8f1d21", IsOpen: true, Country: country[l]}
		cats := []Cat{{ID: 1, Names: Names{"bn": "বিরিয়ানি"}, NameEn: "Biryani", Items: []Item{{ID: 7, CatID: 1, Names: Names{"bn": "কাচ্চি"}, NameEn: "Kacchi", Price: 32000, Available: true}}}}
		offered := i18n.Offered(country[l])

		g := render("ghead", M{"R": r, "Lang": l, "Tok": "abc"})
		if !strings.Contains(g, `<html lang="`+l+`" dir="`+dir+`">`) {
			t.Errorf("guest %s: wrong <html> tag", l)
		}
		for _, o := range i18n.Langs {
			has := strings.Contains(g, `href="/t/abc/lang?l=`+o+`"`)
			if want := slices.Contains(offered, o); has != want {
				t.Errorf("guest %s in %s: link to %s %v, want %v", l, country[l], o, has, want)
			}
		}
		if !strings.Contains(g, `lang="`+l+`" dir="`+dir+`" aria-current="true"`) {
			t.Errorf("guest %s: the current language is not marked", l)
		}
		if strings.Contains(g, "fonts-hi.css") != (l == "hi") || strings.Contains(g, "fonts-ar.css") != (l == "ar") {
			t.Errorf("guest %s: wrong fonts", l)
		}

		s := &Staff{ID: 5, Name: "Karim", Role: "owner", R: r, Lang: l}
		k := render("stock", M{"Staff": s, "Lang": l, "Cats": cats, "Page": "stock"})
		if want := `<html lang="` + l + `" dir="` + dir + `">`; !strings.Contains(k, want) {
			t.Errorf("stock %s: no %s", l, want)
		}
		if !strings.Contains(k, soldOutTitle[l]) {
			t.Errorf("stock %s: not in %s", l, l)
		}
		if !strings.Contains(k, `action="/staff/lang"`) {
			t.Errorf("stock %s: no language dropdown", l)
		}
		for _, o := range i18n.Langs {
			opt := `<option value="` + o + `" lang="` + o + `"`
			if o == l {
				opt += ` selected`
			}
			if has, want := strings.Contains(k, opt+`>`), slices.Contains(offered, o); has != want {
				t.Errorf("stock %s in %s: option for %s %v, want %v", l, country[l], o, has, want)
			}
		}

		o := render("owner_menu", M{"Staff": s, "Lang": l, "Page": "menu", "Cats": cats, "Plan": BizPlan{Plan: freePlan, Chosen: freePlan}})
		if want := `<html lang="` + l + `" dir="` + dir + `">`; !strings.Contains(o, want) {
			t.Errorf("owner menu with staff language %s: no %s", l, want)
		}
		if !strings.Contains(o, `class="side" lang="`+l+`" dir="`+dir+`"`) {
			t.Errorf("owner menu with staff language %s: the sidebar is not in it", l)
		}
	}

	// a restaurant outside the language countries: English only, no menu
	r := Restaurant{ID: 1, Name: "Diner", Color: "#8f1d21", IsOpen: true, Country: "XX"}
	if g := render("ghead", M{"R": r, "Lang": "en", "Tok": "abc"}); strings.Contains(g, "langmenu") {
		t.Error("an English-only restaurant shows a language menu")
	}
	s := &Staff{ID: 5, Name: "Karim", Role: "owner", R: r, Lang: "en"}
	if k := render("stock", M{"Staff": s, "Lang": "en", "Page": "stock"}); strings.Contains(k, `action="/staff/lang"`) {
		t.Error("an English-only restaurant shows a staff language dropdown")
	}
}

// A guest is offered the languages of the restaurant's country, whatever their own: in the
// Bangladeshi demo restaurant English (the default) and Bangla; a cookie for Arabic or Hindi
// counts only once the restaurant is in a country that has it.
func TestGuestLanguageDefault(t *testing.T) {
	a, srv := testApp(t)
	get := func(cookie string) string {
		req, _ := http.NewRequest("GET", srv.URL+"/t/demo-table-1", nil)
		req.Header.Set("CF-IPCountry", "IN") // an Indian tourist; not trusted here anyway
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		res, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return string(b)
	}
	if b := get(""); !strings.Contains(b, `<html lang="en" dir="ltr">`) || !strings.Contains(b, "Welcome! Order from your phone.") {
		t.Error("a new guest does not see English")
	}
	for _, c := range []string{"lang=bn", "staff_lang=bn", i18n.Cookie + "=bn"} {
		if b := get(c); !strings.Contains(b, "স্বাগতম! ফোন থেকেই অর্ডার করুন।") {
			t.Errorf("a guest with %s does not see Bangla", c)
		}
	}
	b := get(i18n.Cookie + "=hi")
	if !strings.Contains(b, "Welcome! Order from your phone.") || strings.Contains(b, "/lang?l=hi") || !strings.Contains(b, "/lang?l=bn") {
		t.Error("a guest who picked Hindi is not offered English and Bangla in a Bangladeshi restaurant")
	}

	var bid int64
	a.db.QueryRow(`SELECT business_id FROM restaurants WHERE slug='demo'`).Scan(&bid)
	a.db.Exec(`UPDATE businesses SET country='SA' WHERE id=?`, bid)
	if b := get("lang=ar"); !strings.Contains(b, `<html lang="ar" dir="rtl">`) || !strings.Contains(b, "أهلًا بك! اطلب من هاتفك.") {
		t.Error("a guest who picked Arabic does not see it in a Saudi restaurant")
	}
	a.db.Exec(`UPDATE businesses SET country='IN' WHERE id=?`, bid)
	if b := get("lang=hi"); !strings.Contains(b, "स्वागत है! अपने फ़ोन से ऑर्डर करें।") {
		t.Error("a guest who picked Hindi does not see it in an Indian restaurant")
	}
}

// /lang keeps the language in the one cookie and goes back to a page on this site only.
func TestLangSwitchRoute(t *testing.T) {
	a := &App{}
	for next, want := range map[string]string{
		"/login": "/login", "/owner/menu": "/owner/menu", "/bn": "/bn", "": "/",
		"https://evil.example": "/", "//evil.example": "/", "/\\evil.example": "/", "/lang?l=bn": "/",
	} {
		r := httptest.NewRequest("GET", "/lang?l=ar&next="+url.QueryEscape(next), nil)
		w := httptest.NewRecorder()
		a.langSwitch(w, r)
		if got := w.Header().Get("Location"); got != want {
			t.Errorf("next=%q: back to %q, want %q", next, got, want)
		}
		if c := w.Result().Cookies(); len(c) != 1 || c[0].Name != i18n.Cookie || c[0].Value != "ar" {
			t.Errorf("next=%q: cookies %v", next, c)
		}
	}
}

// The home page's language switch offers every language to every visitor, the page's own marked.
// The visitor's country (COUNTRY_OVERRIDE first, then Cloudflare's header, only behind a trusted
// proxy, then the IP database) still decides the login, sign-up and staff pages' languages.
func TestHomeLanguagesByCountry(t *testing.T) {
	names := func(links []LangLink) string {
		var out []string
		for _, l := range links {
			out = append(out, l.Name)
		}
		return strings.Join(out, " ")
	}
	for _, country := range []string{"BD", "IN", "SA", "US"} {
		for _, page := range i18n.Langs {
			a := &App{cfg: config.Config{CountryOverride: country}}
			links := a.homeData(httptest.NewRequest("GET", homePath(page), nil), page)["LangLinks"].([]LangLink)
			if got := names(links); got != "English বাংলা हिन्दी العربية" {
				t.Errorf("%s on %s: switch %q, want all four languages", country, page, got)
			}
			for _, l := range links {
				if l.Cur != (l.Lang == page) {
					t.Errorf("%s on %s: %s marked current %v", country, page, l.Lang, l.Cur)
				}
				if want := "/lang?l=" + l.Lang + "&next=" + url.QueryEscape(homePath(l.Lang)); l.Href != want {
					t.Errorf("%s link %q, want %q", l.Lang, l.Href, want)
				}
			}
		}
	}

	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "8.8.8.8:1234" // the US, by the IP database
	r.Header.Set("CF-IPCountry", "IN")
	if c := (&App{}).visitorCountry(r); c != "US" {
		t.Errorf("without a trusted proxy the header counts: %q", c)
	}
	if c := (&App{cfg: config.Config{TrustProxy: true}}).visitorCountry(r); c != "IN" {
		t.Errorf("behind Cloudflare: %q, want IN", c)
	}
	r.Header.Set("CF-IPCountry", "XX")
	r.Header.Set("X-Forwarded-For", "103.4.145.2") // a Bangladeshi address, added by our proxy
	if c := (&App{cfg: config.Config{TrustProxy: true}}).visitorCountry(r); c != "BD" {
		t.Errorf("unknown to Cloudflare: %q, want BD from the IP database", c)
	}
	if c := (&App{cfg: config.Config{TrustProxy: true, CountryOverride: "SA"}}).visitorCountry(r); c != "SA" {
		t.Errorf("COUNTRY_OVERRIDE: %q", c)
	}
}

// The login page, which belongs to no restaurant, is in the visitor's choice only when their
// country offers it.
func TestPageLangFollowsVisitorCountry(t *testing.T) {
	r := httptest.NewRequest("GET", "/login", nil)
	r.Header.Set("Cookie", i18n.Cookie+"=bn")
	if l := (&App{cfg: config.Config{CountryOverride: "BD"}}).pageLang(r); l != "bn" {
		t.Errorf("BD: %s", l)
	}
	if l := (&App{cfg: config.Config{CountryOverride: "IN"}}).pageLang(r); l != "en" {
		t.Errorf("IN with a Bangla cookie: %s", l)
	}
}

// The owner puts the restaurant in India: guests and staff are then offered English and Hindi,
// and a staff member who had picked Bangla sees English.
func TestOwnerSetsCountry(t *testing.T) {
	a, srv := testApp(t)
	owner := newTClient(t, srv)
	owner.do("POST", "/login", url.Values{"phone": {"01700000000"}, "password": {"demo1234"}})
	if p := owner.get("/owner/profile"); !strings.Contains(p, `<option value="BD" selected>Bangladesh</option>`) {
		t.Fatal("the profile does not show Bangladesh")
	}
	owner.do("POST", "/owner/profile", url.Values{"name": {"Demo Kitchen"}, "color": {"#8f1d21"}, "country": {"IN"}})
	var c string
	a.db.QueryRow(`SELECT country FROM businesses b JOIN restaurants r ON r.business_id=b.id WHERE r.slug='demo'`).Scan(&c)
	if c != "IN" {
		t.Fatalf("country %q, want IN", c)
	}
	owner.do("POST", "/owner/profile", url.Values{"name": {"Demo Kitchen"}, "color": {"#8f1d21"}, "country": {"US"}}) // not a choice
	if a.db.QueryRow(`SELECT country FROM businesses b JOIN restaurants r ON r.business_id=b.id WHERE r.slug='demo'`).Scan(&c); c != "IN" {
		t.Fatalf("an unknown country was saved: %q", c)
	}
	g := newTClient(t, srv)
	if b := g.get("/t/demo-table-1"); !strings.Contains(b, "/lang?l=hi") || strings.Contains(b, "/lang?l=bn") {
		t.Error("a guest in an Indian restaurant is not offered Hindi only")
	}
	owner.do("GET", "/staff/lang?l=bn&next=/staff/stock", nil)
	if k := owner.get("/staff/stock"); !strings.Contains(k, `<html lang="en"`) || !strings.Contains(k, `<option value="hi" lang="hi">`) {
		t.Error("staff in an Indian restaurant are not offered English and Hindi")
	}
}
