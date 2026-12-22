package server

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"bosho/internal/config"
	"bosho/internal/i18n"
	"bosho/web"
)

// blogApp is an App with only what the blog needs: templates and the public address. No database.
func blogApp(t *testing.T) (*App, http.Handler) {
	t.Helper()
	tpl, err := newTemplates()
	if err != nil {
		t.Fatal(err)
	}
	a := &App{cfg: config.Config{BaseURL: "https://bosho.food"}, tpl: tpl}
	mux := http.NewServeMux()
	a.blogRoutes(mux)
	mux.HandleFunc("GET /sitemap.xml", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(a.sitemap(r))) })
	mux.HandleFunc("GET /llms.txt", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(a.llmsTxt(r))) })
	return a, securityHeaders(mux)
}

func blogGet(t *testing.T, h http.Handler, path string) (int, http.Header, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec.Code, rec.Header(), rec.Body.String()
}

// Every listed article has its text file, its fields and a sane date, and no slug is listed twice
// in one language.
func TestBlogPostsAreComplete(t *testing.T) {
	seen := map[string]bool{}
	slug := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	for _, p := range blogPosts {
		key := p.Lang + "/" + p.Slug
		if seen[key] {
			t.Errorf("%s listed twice", key)
		}
		seen[key] = true
		if !i18n.Supported(p.Lang) {
			t.Errorf("%s: language %q", key, p.Lang)
		}
		if !slug.MatchString(p.Slug) {
			t.Errorf("%s: slug should be lower-case words joined by hyphens", key)
		}
		if p.Title == "" || p.Description == "" || p.ReadMin <= 0 {
			t.Errorf("%s: title, description and reading time are required", key)
		}
		if len([]rune(p.Description)) > 220 {
			t.Errorf("%s: description is %d characters; search results cut it near 160", key, len([]rune(p.Description)))
		}
		for _, d := range []string{p.Published, p.Updated} {
			if d == "" && p.Published != "" {
				continue // Updated is optional
			}
			if _, err := time.Parse("2006-01-02", d); err != nil {
				t.Errorf("%s: date %q is not YYYY-MM-DD", key, d)
			}
		}
		if p.ImageAlt == "" {
			t.Errorf("%s: ImageAlt is required (what the banner shows)", key)
		}
		if _, err := fs.Stat(web.Static, "static/img/blog/"+p.Slug+"-"+p.Lang+".jpg"); err != nil {
			t.Errorf("%s: banner web/static/img/blog/%s-%s.jpg is missing (business/tools/blog-images/render.sh)", key, p.Slug, p.Lang)
		}
		body := string(p.Body())
		if strings.TrimSpace(body) == "" {
			t.Errorf("%s: web/blog/%s/%s.html is missing or empty", key, p.Lang, p.Slug)
		}
		if strings.Contains(body, "<h1") {
			t.Errorf("%s: the article text must not have its own <h1> (the page shows the title)", key)
		}
	}
	for i := 1; i < len(blogPosts); i++ {
		if blogPosts[i].Published > blogPosts[i-1].Published {
			t.Errorf("blogPosts must be newest first: %s before %s", blogPosts[i-1].Slug, blogPosts[i].Slug)
		}
	}
}

func TestBlogPages(t *testing.T) {
	_, h := blogApp(t)
	for _, lang := range blogLangs {
		base := blogBase(lang)
		code, hdr, body := blogGet(t, h, base)
		if code != 200 || hdr.Get("X-Robots-Tag") != "" {
			t.Fatalf("%s: %d, X-Robots-Tag %q", base, code, hdr.Get("X-Robots-Tag"))
		}
		for _, want := range []string{`<html lang="` + lang + `" dir="` + i18n.Dir(lang) + `">`, `rel="canonical" href="https://bosho.food` + base + `"`,
			`hreflang="en" href="https://bosho.food/blog"`, `hreflang="bn" href="https://bosho.food/bn/blog"`,
			`hreflang="hi" href="https://bosho.food/hi/blog"`, `hreflang="ar" href="https://bosho.food/ar/blog"`, `"@type":"Blog"`} {
			if !strings.Contains(body, want) {
				t.Errorf("%s lacks %s", base, want)
			}
		}
		for _, p := range postsIn(lang) {
			if !strings.Contains(body, `href="`+p.Path()+`"`) {
				t.Errorf("%s does not link %s", base, p.Path())
			}
			code, hdr, page := blogGet(t, h, p.Path())
			if code != 200 || hdr.Get("X-Robots-Tag") != "" {
				t.Fatalf("%s: %d, X-Robots-Tag %q", p.Path(), code, hdr.Get("X-Robots-Tag"))
			}
			for _, want := range []string{`<meta property="og:type" content="article">`, `"@type":"BlogPosting"`, `"@type":"BreadcrumbList"`,
				`rel="canonical" href="https://bosho.food` + p.Path() + `"`, `<time datetime="` + p.Published + `">`,
				`<meta property="og:image" content="https://bosho.food` + p.Image() + `">`, `<img src="` + p.Image() + `"`} {
				if !strings.Contains(page, want) {
					t.Errorf("%s lacks %s", p.Path(), want)
				}
			}
			for _, tr := range p.Translations() {
				if !strings.Contains(page, `href="https://bosho.food`+tr.Path()+`"`) {
					t.Errorf("%s has no hreflang link to %s", p.Path(), tr.Path())
				}
				if !strings.Contains(page, `<a href="`+tr.Path()+`" hreflang="`+tr.Lang+`"`) {
					t.Errorf("%s does not link its %s version in the text", p.Path(), tr.Lang)
				}
			}
			// The page's structured data is valid JSON.
			m := regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`).FindStringSubmatch(page)
			if m == nil || !json.Valid([]byte(m[1])) {
				t.Errorf("%s: JSON-LD missing or invalid", p.Path())
			}
		}
	}
	if code, _, _ := blogGet(t, h, "/blog/no-such-article"); code != 404 {
		t.Errorf("unknown article: %d", code)
	}
	if code, _, _ := blogGet(t, h, "/bn/blog/no-such-article"); code != 404 {
		t.Errorf("unknown Bangla article: %d", code)
	}
}

// An article in one language only has no hreflang links, and its language switch sends each
// other language to that language's blog, whatever the visitor's country.
func TestBlogPostWithoutTranslation(t *testing.T) {
	a, _ := blogApp(t)
	saved := blogPosts
	t.Cleanup(func() { blogPosts = saved })
	blogPosts = []blogPost{{Slug: "qr-menu-for-restaurant", Lang: "en", Title: "T", Description: "D", Published: "2026-12-19", ReadMin: 1}}
	a.cfg.CountryOverride = "BD"
	d := a.blogPostData(httptest.NewRequest("GET", "/blog/qr-menu-for-restaurant", nil), blogPosts[0])
	if seo := d["SEO"].(SEO); len(seo.Alts) != 0 {
		t.Errorf("hreflang for an article in one language: %v", seo.Alts)
	}
	if l := d["LangLinks"].([]LangLink); len(l) != 4 || l[1].Href != "/lang?l=bn&next=%2Fbn%2Fblog" || !l[0].Cur {
		t.Errorf("language links %v, want all four with Bangla going to /bn/blog", l)
	}
	// the same from India
	a.cfg.CountryOverride = "IN"
	d = a.blogPostData(httptest.NewRequest("GET", "/blog/qr-menu-for-restaurant", nil), blogPosts[0])
	if l := d["LangLinks"].([]LangLink); len(l) != 4 || l[2].Href != "/lang?l=hi&next=%2Fhi%2Fblog" {
		t.Errorf("language links from India %v, want Hindi going to /hi/blog", l)
	}
}

func TestBlogInSitemapAndLLMs(t *testing.T) {
	_, h := blogApp(t)
	_, _, sm := blogGet(t, h, "/sitemap.xml")
	for _, loc := range []string{"/", "/bn", "/hi", "/ar", "/blog", "/bn/blog", "/hi/blog", "/ar/blog"} {
		if !strings.Contains(sm, "<loc>https://bosho.food"+loc+"</loc>") {
			t.Errorf("sitemap lacks %s", loc)
		}
	}
	for _, p := range blogPosts {
		if !strings.Contains(sm, "<loc>https://bosho.food"+p.Path()+"</loc>\n    <lastmod>"+p.LastMod()+"</lastmod>") {
			t.Errorf("sitemap lacks %s with its date", p.Path())
		}
	}
	_, _, llms := blogGet(t, h, "/llms.txt")
	for _, p := range blogPosts {
		if !strings.Contains(llms, "https://bosho.food"+p.Path()) {
			t.Errorf("llms.txt lacks %s", p.Path())
		}
	}
}

func TestBlogIndexable(t *testing.T) {
	for path, want := range map[string]bool{"/blog": true, "/bn/blog": true, "/blog/x": true, "/bn/blog/x": true, "/hi/blog": true, "/ar/blog/x": true, "/bn/x": false, "/hi/x": false, "/blogx": false} {
		if indexable(path) != want {
			t.Errorf("indexable(%q) = %v", path, !want)
		}
	}
}

func TestBlogDates(t *testing.T) {
	p := blogPost{Lang: "bn", Published: "2026-12-19", ReadMin: 5}
	if got := p.DateText(); got != "১৯ ডিসেম্বর ২০২৬" {
		t.Errorf("Bangla date %q", got)
	}
	if got := p.ReadText(); got != "৫ মিনিটে পড়া" {
		t.Errorf("Bangla reading time %q", got)
	}
	p.Lang = "en"
	if got := p.DateText(); got != "19 Dec 2026" {
		t.Errorf("English date %q", got)
	}
	p.Lang = "hi"
	if got := p.DateText(); got != "19 दिसंबर 2026" {
		t.Errorf("Hindi date %q", got)
	}
	p.Lang = "ar"
	if got := p.DateText(); got != "19 ديسمبر 2026" {
		t.Errorf("Arabic date %q", got)
	}
}

// Hindi and Arabic articles exist for every English one, and none of them presents Bosho as working in
// rupees, riyals or with payment apps it does not support.
func TestBlogHindiAndArabic(t *testing.T) {
	for _, p := range postsIn("en") {
		for _, l := range []string{"hi", "ar"} {
			tr, ok := findPost(l, p.Slug)
			if !ok {
				t.Errorf("%s has no %s version", p.Slug, l)
				continue
			}
			body := string(tr.Body())
			for _, bad := range []string{"₹", "रुपये", "UPI", "Paytm", "ريال", "درهم", "mada", "STC"} {
				if strings.Contains(body, bad) {
					t.Errorf("%s/%s mentions %q, which Bosho does not support", l, p.Slug, bad)
				}
			}
			if !strings.Contains(body, "/signup") {
				t.Errorf("%s/%s does not link to sign-up", l, p.Slug)
			}
		}
	}
}
