package server

import (
	"bosho/internal/i18n"

	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"time"

	"bosho/web"
)

// The blog: short articles for restaurant owners at /blog (English), /bn/blog, /hi/blog and
// /ar/blog. Each article is one more page search engines can list (see docs/seo-plan.md). The text
// lives in web/blog/<lang>/<slug>.html; this list says what exists. An article usually has the same
// slug in every language, so each one links to its translations; one language alone is fine too.
//
// Each article has a 1200×630 banner, web/static/img/blog/<slug>-<lang>.jpg, shown at the top, on
// its card and in link previews. The banners are made by business/tools/blog-images (on the
// laptop, not in git).
//
// To add an article: write web/blog/<lang>/<slug>.html in each language, make its banners, add a
// blogPost per language at the top of blogPosts, and run the tests (blog_test.go checks the files
// and fields).

type blogPost struct {
	Slug, Lang         string
	Title, Description string // the page title and search snippet; also the card on the index
	ImageAlt           string // what the banner shows, for screen readers and link previews
	Published, Updated string // YYYY-MM-DD; Updated may be empty
	ReadMin            int
}

// blogPosts, newest first.
var blogPosts = []blogPost{
	{Slug: "qr-menu-for-restaurant", Lang: "hi", Published: "2026-12-22", ReadMin: 5,
		Title:       "QR मेन्यू कैसे बनाएँ: रेस्टोरेंट के लिए स्टेप बाय स्टेप",
		ImageAlt:    "बिरयानी की फ़ोटो के ऊपर टेबल 4 का QR कार्ड और एक फ़ोन, जिस पर डिशों की फ़ोटो के साथ रेस्टोरेंट का मेन्यू दिख रहा है।",
		Description: "QR मेन्यू क्या है, PDF मेन्यू और ऑर्डर लेने वाले QR मेन्यू में फ़र्क, और लगभग 10 मिनट में अपने रेस्टोरेंट का डिजिटल मेन्यू बनाने के आसान कदम।"},
	{Slug: "qr-menu-for-restaurant", Lang: "ar", Published: "2026-12-22", ReadMin: 4,
		Title:       "منيو QR للمطاعم: كيف تنشئ قائمة طعام رقمية خطوة بخطوة",
		ImageAlt:    "بطاقة QR للطاولة 4 وهاتف يعرض قائمة طعام مطعم مع صور الأطباق، فوق صورة طبق برياني.",
		Description: "دليل عملي لإنشاء منيو QR لمطعمك: الفرق بين منيو PDF ومنيو يستقبل الطلبات، وما تحتاجه القائمة الجيدة، وخطوات التجهيز في نحو عشر دقائق."},
	{Slug: "reduce-wrong-orders", Lang: "hi", Published: "2026-12-22", ReadMin: 4,
		Title:       "रेस्टोरेंट में गलत ऑर्डर कम करने के 5 तरीके",
		ImageAlt:    "कबाब की फ़ोटो के ऊपर काटी गई हाथ से लिखी ऑर्डर पर्ची, और उसके पास किचन स्क्रीन पर साफ़ दिखता ऑर्डर टिकट।",
		Description: "व्यस्त शाम में रेस्टोरेंट में गलत ऑर्डर क्यों होते हैं और उन्हें कैसे कम करें: लिखित ऑर्डर, डिश के साथ नोट, किचन डिस्प्ले, ख़त्म हुई डिशें और टेबल से ऑर्डर।"},
	{Slug: "reduce-wrong-orders", Lang: "ar", Published: "2026-12-22", ReadMin: 3,
		Title:       "5 طرق لتقليل الطلبات الخاطئة في مطعمك",
		ImageAlt:    "ورقة طلب مكتوبة بخط اليد عليها علامة شطب، بجانب تذكرة واضحة على شاشة المطبخ، فوق صورة أسياخ كباب.",
		Description: "لماذا تحدث الأطباق الخاطئة والطلبات الضائعة في الليالي المزدحمة وكيف تقللها: طلبات مكتوبة، ملاحظات بجانب الطبق، شاشة المطبخ، والطلب من الطاولة."},
	{Slug: "reduce-wrong-orders", Lang: "bn", Published: "2026-12-19", ReadMin: 5,
		Title:       "রেস্টুরেন্টে ভুল অর্ডার কমানোর ৫টি উপায়",
		ImageAlt:    "শিক কাবাবের ছবির ওপর কাটা দেওয়া হাতে লেখা অর্ডার স্লিপ, আর তার পাশে কিচেন স্ক্রিনের পরিষ্কার অর্ডার: ২টি শিক কাবাব কম ঝাল, ১টি কাচ্চি পেঁয়াজ ছাড়া, ২টি বোরহানি।",
		Description: "ব্যস্ত সন্ধ্যায় ভুল খাবার, হারানো অর্ডার আর দেরি কেন হয়, আর কীভাবে কমাবেন: লিখিত অর্ডার, নোট, কিচেনে সরাসরি অর্ডার, স্টক-আউট আর অতিথির নিজের ফোনে অর্ডার।"},
	{Slug: "reduce-wrong-orders", Lang: "en", Published: "2026-12-19", ReadMin: 5,
		Title:       "5 Ways to Cut Wrong Orders in Your Restaurant",
		ImageAlt:    "Over a photo of seekh kebabs, a crossed-out handwritten order slip next to a clear kitchen-screen ticket: 2 Seekh Kebab less spicy, 1 Kacchi Biryani no onion, 2 Borhani.",
		Description: "Why wrong dishes, lost orders and delays happen on busy evenings, and how to cut them: written orders, notes, orders straight to the kitchen, sold-out dishes and guests ordering from their own phone."},
	{Slug: "qr-menu-for-restaurant", Lang: "bn", Published: "2026-12-19", ReadMin: 6,
		Title:       "রেস্টুরেন্টের জন্য QR মেনু কীভাবে বানাবেন: ধাপে ধাপে",
		ImageAlt:    "কাচ্চি বিরিয়ানির ছবির ওপর টেবিল ৪-এর QR কার্ড আর একটি ফোনে ছবিসহ রেস্টুরেন্টের মেনু।",
		Description: "QR মেনু কী, শুধু PDF মেনু আর অর্ডার নেওয়া QR মেনুর পার্থক্য, আর ১০ মিনিটে নিজের রেস্টুরেন্টের QR মেনু বানানোর ধাপ: মেনু লেখা, ছবি, দাম, QR কার্ড প্রিন্ট।"},
	{Slug: "qr-menu-for-restaurant", Lang: "en", Published: "2026-12-19", ReadMin: 6,
		Title:       "How to Make a QR Menu for Your Restaurant, Step by Step",
		ImageAlt:    "Over a photo of kacchi biryani, a table 4 QR card and a phone showing a restaurant menu with dish photos.",
		Description: "What a QR menu is, the difference between a PDF menu and a QR menu that takes orders, and the steps to set one up for your restaurant in about ten minutes: dishes, photos, prices, printed QR cards."},
}

// blogBase is where a language's blog lives: /blog for English, /bn/blog, /hi/blog, /ar/blog.
func blogBase(lang string) string {
	if lang == i18n.Default {
		return "/blog"
	}
	return "/" + lang + "/blog"
}

func (p blogPost) Path() string { return blogBase(p.Lang) + "/" + p.Slug }

// Translations are the same article in the other languages, in registry order.
func (p blogPost) Translations() []blogPost {
	var out []blogPost
	for _, l := range i18n.Langs {
		if l == p.Lang {
			continue
		}
		if t, ok := findPost(l, p.Slug); ok {
			out = append(out, t)
		}
	}
	return out
}

// alts is the article in every language it exists in, by language (paths), for hreflang.
func (p blogPost) alts() map[string]string {
	m := map[string]string{p.Lang: p.Path()}
	for _, t := range p.Translations() {
		m[t.Lang] = t.Path()
	}
	return m
}

func (p blogPost) LastMod() string {
	if p.Updated != "" {
		return p.Updated
	}
	return p.Published
}

// monthNames are the months as each language writes them in a date; English uses Go's own.
var monthNames = map[string][]string{
	"bn": {"জানুয়ারি", "ফেব্রুয়ারি", "মার্চ", "এপ্রিল", "মে", "জুন", "জুলাই", "আগস্ট", "সেপ্টেম্বর", "অক্টোবর", "নভেম্বর", "ডিসেম্বর"},
	"hi": {"जनवरी", "फ़रवरी", "मार्च", "अप्रैल", "मई", "जून", "जुलाई", "अगस्त", "सितंबर", "अक्टूबर", "नवंबर", "दिसंबर"},
	"ar": {"يناير", "فبراير", "مارس", "أبريل", "مايو", "يونيو", "يوليو", "أغسطس", "سبتمبر", "أكتوبر", "نوفمبر", "ديسمبر"},
}

// DateText is the publishing day as readers see it: "19 Dec 2026", "১৯ ডিসেম্বর ২০২৬",
// "19 दिसंबर 2026" or "19 ديسمبر 2026".
func (p blogPost) DateText() string {
	d, err := time.Parse("2006-01-02", p.Published)
	if err != nil {
		return p.Published
	}
	months, ok := monthNames[p.Lang]
	if !ok {
		return d.Format("2 Jan 2006")
	}
	return num(p.Lang, d.Day()) + " " + months[d.Month()-1] + " " + num(p.Lang, d.Year())
}

// ReadText is "5 min read" or "৫ মিনিটে পড়া".
func (p blogPost) ReadText() string {
	return fmt.Sprintf(string(homeT(p.Lang)["blog_read"]), num(p.Lang, p.ReadMin))
}

// Body is the article's HTML, written by us in web/blog.
func (p blogPost) Body() template.HTML {
	b, err := fs.ReadFile(web.Blog, "blog/"+p.Lang+"/"+p.Slug+".html")
	if err != nil {
		return ""
	}
	return template.HTML(b)
}

// Image is the banner's address (versioned, see asset).
func (p blogPost) Image() string { return asset("img/blog/" + p.Slug + "-" + p.Lang + ".jpg") }

func findPost(lang, slug string) (blogPost, bool) {
	for _, p := range blogPosts {
		if p.Lang == lang && p.Slug == slug {
			return p, true
		}
	}
	return blogPost{}, false
}

func postsIn(lang string) []blogPost {
	var out []blogPost
	for _, p := range blogPosts {
		if p.Lang == lang {
			out = append(out, p)
		}
	}
	return out
}

func (a *App) blogRoutes(mux *http.ServeMux) {
	for _, lang := range blogLangs {
		mux.HandleFunc("GET "+blogBase(lang), func(w http.ResponseWriter, r *http.Request) {
			a.render(w, r, "blog_index", a.blogIndexData(r, lang))
		})
		mux.HandleFunc("GET "+blogBase(lang)+"/{slug}", func(w http.ResponseWriter, r *http.Request) {
			p, ok := findPost(lang, r.PathValue("slug"))
			if !ok {
				http.NotFound(w, r)
				return
			}
			a.render(w, r, "blog_post", a.blogPostData(r, p))
		})
	}
}

// blogLangs are the languages the blog has articles in, in registry order (every language today).
var blogLangs = func() []string {
	var out []string
	for _, l := range i18n.Langs {
		if len(postsIn(l)) > 0 {
			out = append(out, l)
		}
	}
	return out
}()

// blogPage is what the header, footer and <head> need on every blog page. alts are the page in
// its other languages (paths), for hreflang; empty for an article in one language only.
func (a *App) blogPage(r *http.Request, lang, title, desc, page string, alts map[string]string, ogType, image, imageAlt string, ld template.JS) M {
	b := a.base(r)
	if image == "" {
		image = asset("img/og.png")
	}
	seo := SEO{Lang: lang, Title: title, Description: desc, Canonical: b + page, Image: b + image, ImageAlt: imageAlt,
		LocaleOG: i18n.Get(lang).Locale, FBAppID: a.cfg.FacebookAppID, OGType: ogType, JSONLD: ld}
	if len(alts) > 1 { // hreflang only when the page exists in more than one language
		for _, l := range i18n.Langs {
			if p, ok := alts[l]; ok {
				seo.Alts = append(seo.Alts, Alt{l, b + p})
			}
		}
	}
	// the language menu: this page in that language, else that language's blog, else its home page
	links := a.langLinks(r, lang, func(l string) string {
		if p, ok := alts[l]; ok {
			return p
		}
		if slices.Contains(blogLangs, l) {
			return blogBase(l)
		}
		return homePath(l)
	})
	return M{"SEO": seo, "H": homeT(lang), "Lang": lang, "Home": true, "Blog": true,
		"Pre": homePath(lang), "LangLinks": links}
}

func (a *App) blogIndexData(r *http.Request, lang string) M {
	t := homeT(lang)
	b := a.base(r)
	posts := postsIn(lang)
	page := blogBase(lang)
	ld := blogLD(b, lang, []any{
		map[string]any{"@type": "Blog", "@id": b + page + "#blog", "name": string(t["blog_title"]), "url": b + page,
			"description": string(t["blog_description"]), "inLanguage": lang,
			"publisher": map[string]string{"@id": b + "/#org"}, "blogPost": postRefs(b, posts)},
		breadcrumbs(b, lang, string(t["blog_h1"]), page, "", ""),
	})
	blogs := map[string]string{}
	for _, l := range blogLangs {
		blogs[l] = blogBase(l)
	}
	d := a.blogPage(r, lang, string(t["blog_title"]), string(t["blog_description"]), page, blogs, "website", "", "", ld)
	d["Posts"] = posts
	return d
}

func (a *App) blogPostData(r *http.Request, p blogPost) M {
	t := homeT(p.Lang)
	b := a.base(r)
	alts := p.alts()
	article := map[string]any{"@type": "BlogPosting", "@id": b + p.Path() + "#article", "headline": p.Title,
		"description": p.Description, "inLanguage": p.Lang, "url": b + p.Path(), "mainEntityOfPage": b + p.Path(),
		"datePublished": p.Published, "dateModified": p.LastMod(),
		"image":  map[string]any{"@type": "ImageObject", "url": b + p.Image(), "width": 1200, "height": 630},
		"author": map[string]string{"@id": b + "/#org"}, "publisher": map[string]string{"@id": b + "/#org"},
		"isPartOf": map[string]string{"@id": b + blogBase(p.Lang) + "#blog"}}
	ld := blogLD(b, p.Lang, []any{article,
		breadcrumbs(b, p.Lang, string(t["blog_h1"]), blogBase(p.Lang), p.Title, p.Path())})
	d := a.blogPage(r, p.Lang, p.Title+" | Bosho", p.Description, p.Path(), alts, "article", p.Image(), p.ImageAlt, ld)
	d["Post"] = p
	var more []blogPost
	for _, o := range postsIn(p.Lang) {
		if o.Slug != p.Slug && len(more) < 2 {
			more = append(more, o)
		}
	}
	d["More"] = more
	return d
}

func postRefs(base string, posts []blogPost) []map[string]string {
	var out []map[string]string
	for _, p := range posts {
		out = append(out, map[string]string{"@type": "BlogPosting", "headline": p.Title, "url": base + p.Path(), "datePublished": p.Published})
	}
	return out
}

// breadcrumbs: Bosho > Blog (> the article, when postTitle is set).
func breadcrumbs(base, lang, blogName, blogPath, postTitle, postPath string) map[string]any {
	home := base + homePath(lang)
	items := []map[string]any{
		{"@type": "ListItem", "position": 1, "name": "Bosho", "item": home},
		{"@type": "ListItem", "position": 2, "name": blogName, "item": base + blogPath},
	}
	if postTitle != "" {
		items = append(items, map[string]any{"@type": "ListItem", "position": 3, "name": postTitle, "item": base + postPath})
	}
	return map[string]any{"@type": "BreadcrumbList", "itemListElement": items}
}

// blogLD puts the blog's nodes in one graph with the organisation they refer to.
func blogLD(base, lang string, nodes []any) template.JS {
	org := map[string]any{"@type": "Organization", "@id": base + "/#org", "name": "Bosho", "alternateName": "বসো",
		"url": base + "/", "logo": base + asset("img/icon-512.png"), "sameAs": []string{contact.Facebook}}
	out, _ := json.Marshal(map[string]any{"@context": "https://schema.org", "@graph": append([]any{org}, nodes...)})
	return template.JS(out) // json.Marshal escapes <, > and &
}

// sitemap lists the home pages, the blog indexes and every article, each with its versions in
// the other languages where they exist.
func (a *App) sitemap(r *http.Request) string {
	b := a.base(r)
	var s strings.Builder
	s.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">
`)
	// url writes one page; alts are its versions by language (paths), written only when there is
	// more than one, with English as x-default
	url := func(loc string, alts map[string]string, lastmod string) {
		fmt.Fprintf(&s, "  <url>\n    <loc>%s%s</loc>\n", b, loc)
		if lastmod != "" {
			fmt.Fprintf(&s, "    <lastmod>%s</lastmod>\n", lastmod)
		}
		if len(alts) > 1 {
			for _, l := range i18n.Langs {
				if p, ok := alts[l]; ok {
					fmt.Fprintf(&s, "    <xhtml:link rel=\"alternate\" hreflang=\"%s\" href=\"%s%s\"/>\n", l, b, p)
				}
			}
			if p, ok := alts["en"]; ok {
				fmt.Fprintf(&s, "    <xhtml:link rel=\"alternate\" hreflang=\"x-default\" href=\"%s%s\"/>\n", b, p)
			}
		}
		s.WriteString("  </url>\n")
	}
	latest := ""
	for _, p := range blogPosts {
		if p.LastMod() > latest {
			latest = p.LastMod()
		}
	}
	homes := map[string]string{}
	for _, l := range i18n.Langs {
		homes[l] = homePath(l)
	}
	for _, l := range i18n.Langs {
		url(homePath(l), homes, "")
	}
	blogs := map[string]string{}
	for _, l := range blogLangs {
		blogs[l] = blogBase(l)
	}
	for _, l := range blogLangs {
		url(blogBase(l), blogs, latest)
	}
	for _, p := range blogPosts {
		url(p.Path(), p.alts(), p.LastMod())
	}
	s.WriteString("</urlset>\n")
	return s.String()
}
