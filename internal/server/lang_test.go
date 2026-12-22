package server

import (
	"bosho/internal/i18n"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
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
// a menu of all four languages. Owner pages stay English and left to right; only their sidebar
// follows the staff member's language.
func TestLanguagePagesRender(t *testing.T) {
	tpl, err := newTemplates()
	if err != nil {
		t.Fatal(err)
	}
	r := Restaurant{ID: 1, Name: "Kacchi Ghar", Color: "#8f1d21", IsOpen: true}
	cats := []Cat{{ID: 1, NameBn: "বিরিয়ানি", NameEn: "Biryani", Items: []Item{{ID: 7, CatID: 1, NameBn: "কাচ্চি", NameEn: "Kacchi", Price: 32000, Available: true}}}}
	dirs := map[string]string{"en": "ltr", "bn": "ltr", "hi": "ltr", "ar": "rtl"}
	soldOutTitle := map[string]string{"en": "Sold out today", "bn": "আজ যা শেষ", "hi": "आज ख़त्म", "ar": "ما نفد اليوم"}
	render := func(name string, data M) string {
		t.Helper()
		var b bytes.Buffer
		if err := tpl.ExecuteTemplate(&b, name, data); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return b.String()
	}
	for l, dir := range dirs {
		g := render("ghead", M{"R": r, "Lang": l, "Tok": "abc"})
		if !strings.Contains(g, `<html lang="`+l+`" dir="`+dir+`">`) {
			t.Errorf("guest %s: wrong <html> tag", l)
		}
		for _, o := range []string{"en", "bn", "hi", "ar"} {
			if !strings.Contains(g, `href="/t/abc/lang?l=`+o+`"`) {
				t.Errorf("guest %s: no link to %s", l, o)
			}
		}
		if !strings.Contains(g, `lang="`+l+`" dir="`+dir+`" aria-current="true"`) {
			t.Errorf("guest %s: the current language is not marked", l)
		}

		s := &Staff{ID: 5, Name: "Karim", Role: "owner", R: r, Lang: l}
		k := render("stock", M{"Staff": s, "Lang": l, "Cats": cats, "Page": "stock"})
		want := `<html lang="` + l + `" dir="` + dir + `">`
		if !strings.Contains(k, want) {
			t.Errorf("stock %s: no %s", l, want)
		}
		if !strings.Contains(k, soldOutTitle[l]) {
			t.Errorf("stock %s: not in %s", l, l)
		}
		if !strings.Contains(k, `action="/staff/lang"`) {
			t.Errorf("stock %s: no language dropdown", l)
		}
		for _, o := range []string{"en", "bn", "hi", "ar"} {
			opt := `<option value="` + o + `" lang="` + o + `"`
			if o == l {
				opt += ` selected`
			}
			if !strings.Contains(k, opt+`>`) {
				t.Errorf("stock %s: no option for %s", l, o)
			}
		}

		o := render("owner_menu", M{"Staff": s, "Lang": l, "Page": "menu", "Cats": cats, "Plan": BizPlan{Plan: freePlan, Chosen: freePlan}})
		if !strings.Contains(o, `<html lang="en" dir="ltr">`) {
			t.Errorf("owner menu with staff language %s: not an English, left-to-right page", l)
		}
		if !strings.Contains(o, `class="side" lang="`+l+`" dir="`+dir+`"`) {
			t.Errorf("owner menu with staff language %s: the sidebar is not in it", l)
		}
	}
}

// A guest with no language chosen sees English; one who picked Arabic sees it right to left.
func TestGuestLanguageDefault(t *testing.T) {
	_, srv := testApp(t)
	get := func(cookie string) string {
		req, _ := http.NewRequest("GET", srv.URL+"/t/demo-table-1", nil)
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
	if b := get("lang=ar"); !strings.Contains(b, `<html lang="ar" dir="rtl">`) || !strings.Contains(b, "أهلًا بك! اطلب من هاتفك.") {
		t.Error("a guest who picked Arabic does not see it")
	}
	if b := get("lang=hi"); !strings.Contains(b, "स्वागत है! अपने फ़ोन से ऑर्डर करें।") {
		t.Error("a guest who picked Hindi does not see it")
	}
	if b := get("lang=bn"); !strings.Contains(b, "স্বাগতম! ফোন থেকেই অর্ডার করুন।") {
		t.Error("a guest who picked Bangla does not see it")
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
