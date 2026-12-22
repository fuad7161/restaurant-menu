package server

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

func TestHomeTextHasTheSameKeysInBothLanguages(t *testing.T) {
	for k := range homeText["en"] {
		if _, ok := homeText["bn"][k]; !ok {
			t.Errorf("Bangla home text lacks %q", k)
		}
	}
	for k := range homeText["bn"] {
		if _, ok := homeText["en"][k]; !ok {
			t.Errorf("English home text lacks %q", k)
		}
	}
	if len(homeFAQ["en"]) != len(homeFAQ["bn"]) {
		t.Errorf("%d English questions, %d Bangla", len(homeFAQ["en"]), len(homeFAQ["bn"]))
	}
}

func TestIndexable(t *testing.T) {
	for path, want := range map[string]bool{
		"/": true, "/bn": true, "/robots.txt": true, "/sitemap.xml": true, "/llms.txt": true, "/static/img/og.png": true,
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

	for _, lang := range []string{"en", "bn"} {
		path := "/"
		if lang == "bn" {
			path = "/bn"
		}
		res, body := get(path)
		if res.StatusCode != 200 || res.Header.Get("X-Robots-Tag") != "" {
			t.Fatalf("%s: %d, X-Robots-Tag %q", path, res.StatusCode, res.Header.Get("X-Robots-Tag"))
		}
		for _, want := range []string{`<html lang="` + lang + `" dir="ltr">`, `<meta name="description"`, `rel="canonical" href="` + srv.URL + path + `"`,
			`hreflang="bn" href="` + srv.URL + `/bn"`, `property="og:image" content="` + srv.URL + `/static/img/og.png`,
			`application/ld+json`, `id="faq"`, `id="plans"`, string(homeText[lang]["h1"])} {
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
		if !strings.Contains(m[1], homeFAQ[lang][0].Q) {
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
	if res, body = get("/sitemap.xml"); res.StatusCode != 200 || !strings.Contains(body, "<loc>"+srv.URL+"/bn</loc>") {
		t.Errorf("sitemap.xml: %d\n%s", res.StatusCode, body)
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
