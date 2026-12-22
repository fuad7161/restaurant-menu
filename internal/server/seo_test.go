package server

import (
	"bosho/internal/i18n"
	"encoding/json"
	"html/template"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// Every language with home page texts has all of English's keys and no others, and as many
// questions. Phase by phase a language may still be missing; homeT fills it with English.
func TestHomeTextHasTheSameKeysInEveryLanguage(t *testing.T) {
	for l, m := range homeText {
		for k := range homeText["en"] {
			if _, ok := m[k]; !ok {
				t.Errorf("%s home text lacks %q", l, k)
			}
		}
		for k := range m {
			if _, ok := homeText["en"][k]; !ok {
				t.Errorf("English home text lacks %q (in %s)", k, l)
			}
		}
	}
	for l, f := range homeFAQ {
		if len(f) != len(homeFAQ["en"]) {
			t.Errorf("%d English questions, %d in %s", len(homeFAQ["en"]), len(f), l)
		}
	}
}

func TestIndexable(t *testing.T) {
	for path, want := range map[string]bool{
		"/": true, "/bn": true, "/hi": true, "/ar": true, "/robots.txt": true, "/sitemap.xml": true, "/llms.txt": true, "/static/img/og.png": true,
		"/t/abc": false, "/login": false, "/signup": false, "/owner": false, "/admin": false, "/staff/kitchen": false,
	} {
		if indexable(path) != want {
			t.Errorf("indexable(%q) = %v", path, !want)
		}
	}
}

func TestPublicPagesForSearch(t *testing.T) {
	_, srv := testApp(t)
	c := newTClient(t, srv)
	get := func(path string) (*http.Response, string) {
		res, err := c.c.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res, string(b)
	}

	for _, lang := range []string{"en", "bn", "hi", "ar"} {
		path := homePath(lang)
		res, body := get(path)
		if res.StatusCode != 200 || res.Header.Get("X-Robots-Tag") != "" {
			t.Fatalf("%s: %d, X-Robots-Tag %q", path, res.StatusCode, res.Header.Get("X-Robots-Tag"))
		}
		for _, want := range []string{`<html lang="` + lang + `" dir="` + i18n.Dir(lang) + `">`, `<meta name="description"`, `rel="canonical" href="` + srv.URL + path + `"`,
			`hreflang="en" href="` + srv.URL + `/"`, `hreflang="bn" href="` + srv.URL + `/bn"`, `hreflang="hi" href="` + srv.URL + `/hi"`,
			`hreflang="ar" href="` + srv.URL + `/ar"`, `hreflang="x-default" href="` + srv.URL + `/"`,
			`property="og:locale" content="` + i18n.Get(lang).Locale + `"`, `property="og:image" content="` + srv.URL + `/static/img/og.png`,
			`application/ld+json`, `id="faq"`, `id="plans"`, string(homeT(lang)["h1"])} {
			if !strings.Contains(body, want) {
				t.Errorf("%s lacks %q", path, want)
			}
		}
		// The structured data is valid JSON and has the FAQ in this language.
		m := regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`).FindStringSubmatch(body)
		if m == nil {
			t.Fatalf("%s: no JSON-LD", path)
		}
		var ld struct {
			Graph []map[string]any `json:"@graph"`
		}
		if err := json.Unmarshal([]byte(m[1]), &ld); err != nil {
			t.Fatalf("%s: JSON-LD does not parse: %v\n%s", path, err, m[1])
		}
		types := map[string]bool{}
		for _, g := range ld.Graph {
			types[g["@type"].(string)] = true
		}
		for _, want := range []string{"Organization", "WebSite", "SoftwareApplication", "FAQPage"} {
			if !types[want] {
				t.Errorf("%s: JSON-LD lacks %s", path, want)
			}
		}
		if !strings.Contains(m[1], homeFAQIn(lang)[0].Q) {
			t.Errorf("%s: JSON-LD FAQ is not in %s", path, lang)
		}
	}
	if _, body := get("/bn"); !strings.Contains(body, "১০০টি খাবার পর্যন্ত") || !strings.Contains(body, "যত খুশি শাখা") {
		t.Error("the Bangla plans do not show the limits in Bangla")
	}

	res, body := get("/robots.txt")
	if res.StatusCode != 200 || !strings.Contains(body, "Disallow: /t/") || !strings.Contains(body, "Sitemap: "+srv.URL+"/sitemap.xml") {
		t.Errorf("robots.txt: %d\n%s", res.StatusCode, body)
	}
	res, body = get("/sitemap.xml")
	for _, want := range []string{"<loc>" + srv.URL + "/bn</loc>", "<loc>" + srv.URL + "/hi</loc>", "<loc>" + srv.URL + "/ar</loc>",
		`hreflang="ar" href="` + srv.URL + `/ar"`, `hreflang="hi" href="` + srv.URL + `/hi"`} {
		if res.StatusCode != 200 || !strings.Contains(body, want) {
			t.Errorf("sitemap.xml lacks %s: %d\n%s", want, res.StatusCode, body)
		}
	}
	if res, body = get("/llms.txt"); res.StatusCode != 200 || !strings.Contains(body, "# Bosho") || !strings.Contains(body, "Up to 100 dishes") {
		t.Errorf("llms.txt: %d\n%s", res.StatusCode, body)
	}
	if res, _ = get("/static/img/og.png"); res.StatusCode != 200 {
		t.Errorf("share image: %d", res.StatusCode)
	}
	// Private pages are kept out of search.
	for _, p := range []string{"/login", "/signup", "/t/demo-table-1", "/admin/login"} {
		if res, _ := get(p); res.Header.Get("X-Robots-Tag") != "noindex, nofollow" {
			t.Errorf("%s: X-Robots-Tag %q", p, res.Header.Get("X-Robots-Tag"))
		}
	}
}

func TestFacebookAppIDTag(t *testing.T) {
	a, srv := testApp(t)
	if strings.Contains(newTClient(t, srv).get("/"), "fb:app_id") {
		t.Error("fb:app_id shown without FACEBOOK_APP_ID")
	}
	a.cfg.FacebookAppID = "123456789012345"
	if !strings.Contains(newTClient(t, srv).get("/"), `<meta property="fb:app_id" content="123456789012345">`) {
		t.Error("fb:app_id missing with FACEBOOK_APP_ID set")
	}
}

// The Hindi and Arabic home pages are in their own language: their own h1, title and questions,
// right to left for Arabic, and none of the English sentences left over.
func TestHomeInHindiAndArabic(t *testing.T) {
	_, srv := testApp(t)
	c := newTClient(t, srv)
	for _, lang := range []string{"hi", "ar"} {
		h := homeT(lang)
		if len([]rune(string(h["title"]))) > 65 || len([]rune(string(h["description"]))) > 165 {
			t.Errorf("%s: title or description too long for search results", lang)
		}
		body := c.get(homePath(lang))
		for _, want := range []string{`<html lang="` + lang + `" dir="` + i18n.Dir(lang) + `">`, string(h["h1"]),
			"<title>" + string(h["title"]), template.HTMLEscapeString(homeFAQIn(lang)[0].Q)} {
			if !strings.Contains(body, want) {
				t.Errorf("/%s lacks %q", lang, want)
			}
		}
		for k, en := range homeText["en"] {
			s := string(en)
			if strings.HasPrefix(k, "d_") || !strings.Contains(s, " ") || len(s) < 12 || s == string(h[k]) {
				continue // dish names (English under the local name), single words, brand names
			}
			if strings.Contains(body, s) {
				t.Errorf("/%s still shows the English %s: %q", lang, k, s)
			}
		}
		for _, f := range homeFAQ["en"] {
			if strings.Contains(body, template.HTMLEscapeString(f.Q)) {
				t.Errorf("/%s still shows the English question %q", lang, f.Q)
			}
		}
	}
	if body := c.get("/ar"); !strings.Contains(body, "الضيوف يطلبون من الطاولة") {
		t.Error("/ar lacks the Arabic h1")
	}
}
