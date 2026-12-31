package server

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"bosho/internal/i18n"
)

// The public home page in English (/), Bangla (/bn), Hindi (/hi) and Arabic (/ar), and what search engines and AI search
// tools read: robots.txt, sitemap.xml, llms.txt, the title, description, link previews and
// structured data (JSON-LD). Every other page is marked noindex (see indexable).

// indexable reports whether search engines may list this path. Everything else (guest table
// links, staff, owner and admin pages, login, signup) gets "X-Robots-Tag: noindex". The blog
// (blog.go) is public.
func indexable(path string) bool {
	switch path {
	case "/", "/robots.txt", "/sitemap.xml", "/llms.txt", "/favicon.ico":
		return true
	}
	if strings.HasPrefix(path, "/static/") {
		return true
	}
	for _, l := range i18n.Langs {
		home, blog := homePath(l), blogBase(l)
		if path == home || path == blog || strings.HasPrefix(path, blog+"/") {
			return true
		}
	}
	return false
}

func (a *App) seoRoutes(mux *http.ServeMux) {
	for _, l := range i18n.Langs {
		if l == i18n.Default {
			continue // English is / (guestRoutes)
		}
		mux.HandleFunc("GET "+homePath(l), func(w http.ResponseWriter, r *http.Request) {
			if a.goInside(w, r) {
				return
			}
			a.render(w, r, "home", a.homeData(r, l))
		})
	}
	mux.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		fmt.Fprintf(w, robotsTxt, a.base(r))
	})
	mux.HandleFunc("GET /sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Write([]byte(a.sitemap(r)))
	})
	mux.HandleFunc("GET /llms.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Write([]byte(a.llmsTxt(r)))
	})
	a.blogRoutes(mux)
}

// robotsTxt: the "*" group covers every crawler, AI search ones (GPTBot, ClaudeBot,
// PerplexityBot, Google-Extended) included, so they may read the public pages too.
const robotsTxt = `User-agent: *
Allow: /
Disallow: /t/
Disallow: /staff
Disallow: /owner
Disallow: /admin
Disallow: /login
Disallow: /signup
Disallow: /forgot
Disallow: /reset
Disallow: /verify-email
Disallow: /auth/
Disallow: /events
Disallow: /uploads/
Disallow: /icon/
Disallow: /lang

Sitemap: %s/sitemap.xml
`

// SEO is what a public page puts in its <head> (see "phead").
type SEO struct {
	Lang, Title, Description string
	Canonical                string // absolute address
	Alts                     []Alt  // the page in every language it exists in (hreflang); none for a page in one language
	Image                    string // absolute address of the 1200×630 link-preview picture
	ImageAlt                 string // what Image shows; empty = the home page's picture text
	LocaleOG                 string // og:locale, from the language registry: en_US, bn_BD, hi_IN, ar_AR
	FBAppID                  string // FACEBOOK_APP_ID; empty = no fb:app_id tag
	OGType                   string // og:type: "website" when empty, "article" for blog articles
	JSONLD                   template.JS
}

type faqItem struct{ Q, A string }

type homePlanCard struct {
	Name, For string
	Lines     []string
	CTA, Href string
	Free, Mid bool
	External  bool
}

// homeData is everything the home template needs in one language.
func (a *App) homeData(r *http.Request, lang string) M {
	b := a.base(r)
	t := homeT(lang)
	faq := homeFAQIn(lang)
	page := b + homePath(lang)
	seo := SEO{Lang: lang, Title: string(t["title"]), Description: string(t["description"]),
		Canonical: page, Alts: homeAlts(b), Image: b + asset("img/og.png"), LocaleOG: i18n.Get(lang).Locale, FBAppID: a.cfg.FacebookAppID}
	seo.JSONLD = jsonLD(b, page, lang, seo.Description, faq)
	// Nums are the figures in the "Proof" strip, in this language's digits (home.js counts up to them).
	nums := M{"zero": num(lang, 0), "ten": num(lang, 10), "free": num(lang, freePlan.Dishes), "free_n": freePlan.Dishes, "four": num(lang, 4)}
	return M{"SEO": seo, "H": t, "FAQ": faq, "Plans": homePlans(lang), "Lang": lang, "Home": true, "Pre": "",
		"Nums": nums, "Swatches": Swatches[:6], "LangLinks": a.langLinks(r, lang, homePath)}
}

// homePlans turns the plans (plans.go) into the home page's cards, so the page always shows the
// limits the code enforces.
func homePlans(lang string) []homePlanCard {
	t := homeT(lang)
	var out []homePlanCard
	for _, p := range plans {
		c := homePlanCard{Name: p.Name, Free: p.Key == freePlan.Key, Mid: p.Key == "pro"}
		c.For = string(t["plan_for_"+p.Key])
		if p.Dishes > 0 {
			c.Lines = append(c.Lines, fmt.Sprintf(string(t["plan_dishes_upto"]), num(lang, p.Dishes)))
		} else {
			c.Lines = append(c.Lines, string(t["plan_dishes_unl"]))
		}
		switch p.Branches {
		case 0:
			c.Lines = append(c.Lines, string(t["plan_branches_unl"]))
		case 1:
			c.Lines = append(c.Lines, string(t["plan_branch_1"]))
		default:
			c.Lines = append(c.Lines, fmt.Sprintf(string(t["plan_branches_n"]), num(lang, p.Branches)))
		}
		c.Lines = append(c.Lines, string(t["plan_feat1"]), string(t["plan_feat2"]))
		if c.Free {
			c.CTA, c.Href = string(t["plan_start"]), "/signup"
		} else {
			c.CTA, c.Href, c.External = fmt.Sprintf(string(t["plan_ask"]), p.Name), contact.WhatsApp, true
		}
		out = append(out, c)
	}
	return out
}

// num writes a number in the language's digits: Bangla digits on Bangla pages (i18n.Num).
func num(lang string, n int) string { return i18n.Num(lang, n) }

// jsonLD describes Bosho for search engines and AI tools: the organisation, the website, the
// app with its free plan, and the questions and answers shown on the page.
func jsonLD(base, page, lang, desc string, faq []faqItem) template.JS {
	org := map[string]any{
		"@type": "Organization", "@id": base + "/#org", "name": "Bosho", "alternateName": "বসো",
		"url": base + "/", "logo": base + asset("img/icon-512.png"), "email": contact.Email, "telephone": contact.Phone,
		"sameAs": []string{contact.Facebook},
		"contactPoint": map[string]any{"@type": "ContactPoint", "telephone": contact.Phone, "email": contact.Email,
			"contactType": "sales", "areaServed": "BD", "availableLanguage": i18n.Langs},
	}
	site := map[string]any{"@type": "WebSite", "@id": base + "/#website", "name": "Bosho", "url": base + "/",
		"inLanguage": i18n.Langs, "publisher": map[string]string{"@id": base + "/#org"}}
	app := map[string]any{
		"@type": "SoftwareApplication", "name": "Bosho", "url": page, "description": desc,
		"applicationCategory": "BusinessApplication", "applicationSubCategory": "Restaurant QR menu and table ordering",
		"operatingSystem": "Web browser (Android, iPhone, Windows, Mac)", "inLanguage": i18n.Langs,
		"areaServed": map[string]string{"@type": "Country", "name": "Bangladesh"},
		"publisher":  map[string]string{"@id": base + "/#org"},
		"offers": map[string]any{"@type": "Offer", "name": "Free plan", "price": "0", "priceCurrency": "BDT",
			"description": fmt.Sprintf("Every feature, up to %d dishes and %d branch", freePlan.Dishes, freePlan.Branches)},
	}
	var qa []map[string]any
	for _, f := range faq {
		qa = append(qa, map[string]any{"@type": "Question", "name": f.Q,
			"acceptedAnswer": map[string]string{"@type": "Answer", "text": f.A}})
	}
	faqPage := map[string]any{"@type": "FAQPage", "@id": page + "#faq", "inLanguage": lang, "mainEntity": qa}
	out, _ := json.Marshal(map[string]any{"@context": "https://schema.org", "@graph": []any{org, site, app, faqPage}})
	return template.JS(out) // json.Marshal escapes <, > and &, so this can't close the script tag
}

// llmsTxt is a plain summary of Bosho for AI tools (https://llmstxt.org).
func (a *App) llmsTxt(r *http.Request) string {
	b := a.base(r)
	var plansText strings.Builder
	for _, c := range homePlans("en") {
		fmt.Fprintf(&plansText, "- %s (%s): %s\n", c.Name, strings.ToLower(c.For), strings.Join(c.Lines[:2], ", "))
	}
	var articles strings.Builder
	for _, p := range blogPosts {
		fmt.Fprintf(&articles, "- [%s](%s%s): %s\n", p.Title, b, p.Path(), p.Description)
	}
	var faq strings.Builder
	for _, f := range homeFAQ["en"] {
		fmt.Fprintf(&faq, "### %s\n%s\n\n", f.Q, f.A)
	}
	return fmt.Sprintf(`# Bosho

> Bosho (বসো) is a QR menu and table ordering system for restaurants in Bangladesh. Each table gets a QR code; guests scan it, read the menu in Bangla, English, Hindi or Arabic, order from their own phone and ask for the bill. Orders go to a kitchen screen. It runs in the web browser, with no app to install.

## What it does
- Guests: menu with photos, options and search; one shared cart per table; live order status and ready time; call a waiter; bill with VAT and service charge; receipt and review.
- Kitchen and waiters: a kitchen screen with new, cooking and ready columns and sound alerts; waiters order for guests who don't scan; sold-out list.
- Cashier: open bills, mark paid (cash, bKash, Nagad or card, recorded by staff), printed bill and receipt with BIN and invoice number, closing report.
- Owner: menu editor, tables and printable branded QR cards, staff accounts with roles (manager, kitchen, waiter, cashier), reports with CSV export, activity log, several branches with combined reports.
- Guests can pay by bKash or Nagad straight to the restaurant's own merchant account: Bosho shows the number and amount, the guest sends the transaction ID and staff confirm it. The restaurant's payment QR (Bangla QR included) can show at the counter and on the printed bill.
- Bosho has no payment gateway: no money goes through it and it does not verify payments automatically.

## Plans
%s
Every plan has every feature. Contact Bosho for Pro and Business prices.

## Questions
%s## Articles
%s
## Links
- Home (English): %s/
- Home (Bangla): %s/bn
- Home (Hindi): %s/hi
- Home (Arabic): %s/ar
- Blog: %s/blog, %s/bn/blog, %s/hi/blog and %s/ar/blog
- Sign up: %s/signup
- Facebook: %s

## Contact
- Phone and WhatsApp: %s
- Email: %s
`, plansText.String(), faq.String(), articles.String(), b, b, b, b, b, b, b, b, b, contact.Facebook, contact.Phone, contact.Email)
}

// homeText is the home page's text by language: English and Bangla here, Hindi in home_hi.go,
// Arabic in home_ar.go. Every map must have the same keys (seo_test.go checks).
var homeText = map[string]map[string]template.HTML{
	"en": {
		"title":       "Bosho – QR Menu & Table Ordering for Restaurants in Bangladesh",
		"description": "Guests scan a QR code at the table, order from their phone in Bangla, English, Hindi or Arabic and ask for the bill. Kitchen screen, bills with VAT, reports. Free up to 100 dishes.",
		"nav_how":     "How it works", "nav_features": "Features", "nav_plans": "Plans", "nav_faq": "FAQ",
		"nav_refer": "Refer &amp; earn", "nav_contact": "Contact", "nav_login": "Staff login", "get_started": "Get started",
		"kicker":     "QR menu and table ordering for restaurants in Bangladesh",
		"h1":         `Guests order from the table. <span class="h1-soft">Your staff focus on the food.</span>`,
		"lead":       "Every table gets a QR code. Guests order from their own phone in Bangla, English, Hindi or Arabic, watch their food get ready and ask for the bill. No app to install.",
		"cta_signup": "Set up your restaurant, free", "cta_tour": "See how it works",
		"hero_call": "Questions? Call or WhatsApp", "skip": "Skip to content", "menu_open": "Open menu", "menu_close": "Close menu",
		"ui_items": "3 items", "ui_items2": "2 items", "ui_minutes": "10–15 min", "ui_new": "New order", "ui_paid": "Paid with bKash",
		"ui_scan": "Scan to order", "ui_point": "Point the camera at the QR", "ui_note": "less spicy", "ui_you": "You",
		// the sample dishes in the pictures; _alt is the name a guest sees in small under it
		"d_kacchi": "Kacchi Biryani", "d_kebab": "Seekh Kebab", "d_borhani": "Borhani", "d_thali": "Bhorta Thali", "d_tea": "Tea", "d_fuchka": "Fuchka",
		"d_kacchi_alt": "কাচ্চি বিরিয়ানি", "d_kebab_alt": "শিক কাবাব", "d_borhani_alt": "বোরহানি", "d_thali_alt": "ভর্তা থালি",
		"ui_you_initial": "Y", "ui_lang_local": "বাং",
		"ui_nav_main": "Main", "ui_nav_menu": "Menu", "ui_nav_footer": "Footer",
		"ui_wifi": "Orders only on your Wi-Fi", "ui_sales": "Sales, last 7 days", "ui_colour": "Try a colour", "ui_closing": "Closing report",
		"ui_c1": "Biryani", "ui_c2": "Kebab", "ui_c3": "Drinks",
		"proof_h":    "Runs on the phones, tablets and printers you already have",
		"pi_android": "Android phones", "pi_iphone": "iPhone", "pi_tablet": "Tablets", "pi_laptop": "Laptops", "pi_printer": "Any printer",
		"pi_vat": "VAT and BIN on bills", "pi_bangla": "বাংলা", "pi_english": "English",
		"stat1_l": "apps for guests to install", "stat2_u": "min", "stat2_l": "to set up a restaurant", "stat3_l": "dishes on the Free plan", "stat4_l": "languages: Bangla, English, Hindi and Arabic",
		"why_kicker": "Why Bosho", "why_h": "Busy evenings, without the chaos.", "why_lead": "The rush-hour problems every restaurant knows, solved right at the table.", "why_before": "Before",
		"why1_bad":   "Guests wave for a waiter, then wait again to order.",
		"why1_h":     "Every table orders the moment it’s ready.",
		"why1_p":     "Guests open the menu with photos, pick options, add a note for the kitchen and send the order themselves. Need water or the waiter? One tap, no shouting across the room.",
		"why2_bad":   "Orders shouted to the kitchen, or lost on paper.",
		"why2_h":     "The kitchen sees every order, exactly as written.",
		"why2_p":     "Orders arrive on the kitchen screen with a sound, notes and options included. Tickets turn amber, then red, the longer they wait.",
		"why3_bad":   "Bills added up by hand, the drawer counted at midnight.",
		"why3_h":     "Bills and closing reports add up by themselves.",
		"why3_p":     "VAT and service charge are worked out on every bill. At closing time the report shows the money by cash, bKash, Nagad and card, ready to check against the drawer.",
		"how_kicker": "For your guests", "feat_kicker": "Features",
		"setup_kicker": "Getting started", "setup_h": "Live in four steps.", "setup_lead": "Most restaurants are ready in about ten minutes. We can also set it up for you.",
		"setup1_h": "Create your restaurant", "setup1_p": "Sign up free. Your first branch is ready at once.",
		"setup2_h": "Add your menu", "setup2_p": "Dishes in Bangla and English, with photos, prices and options.",
		"setup3_h": "Print the QR cards", "setup3_p": "Each table gets its own card with your logo. Any printer will do.",
		"setup4_h": "Open for orders", "setup4_p": "Give the kitchen, waiters and cashier their own logins, and you’re live.",
		"band_wa": "WhatsApp us", "c_call": "Call", "c_wa": "WhatsApp", "c_mail": "Email", "c_fb": "Facebook",
		"foot_product": "Product", "foot_company": "Bosho", "foot_account": "Account",
		"showcase":     "How Bosho works: a guest scans the table QR, orders from the menu, the kitchen cooks, the waiter brings the food, and the guest pays.",
		"refer_kicker": "Refer &amp; earn",
		"refer_h":      `Know a restaurant? Earn <b class="refer-amt">৳500</b>`,
		"refer_p":      "Email us a restaurant that could use Bosho. When its setup is complete, we send you ৳500.",
		"refer_1":      "<b>Email us</b> the restaurant's name and area, the owner's name and phone, and your own phone number.",
		"refer_2":      "<b>We set them up</b>: menu, tables and QR cards.",
		"refer_3":      "<b>You get ৳500</b> as soon as their setup is complete.",
		"refer_note":   "One reward per restaurant, to the first person who refers it.",
		"refer_btn":    "Email a referral",
		"how_h":        "How it works", "how_lead": "Four steps from sitting down to paying.",
		"how1_h": "Scan the table", "how1_p": "Every table has its own printed QR code. The digital menu opens in the phone's browser.",
		"how2_h": "Order together", "how2_p": "Friends at one table share one cart, each from their own phone.",
		"how3_h": "Kitchen cooks", "how3_p": "Orders appear on the kitchen tablet with a sound. Guests see a live ready time.",
		"how4_h": "Pay and review", "how4_p": "Guests ask for the bill and pay cash, bKash, Nagad or card at the table.",
		"feat_h": "Built for busy restaurants", "feat_lead": "Everything runs in the browser on the phones and tablets you already have.",
		"f1_h": "Four languages", "f1_p": "Bangla, English, Hindi and Arabic. Guests switch at any time, and staff screens work in all four.",
		"f2_h": "Kitchen screen", "f2_p": "New, cooking and ready columns, with tickets that change colour as they wait.",
		"f3_h": "No fake orders", "f3_p": "Staff accept each order, and ordering can be limited to your Wi-Fi.",
		"f4_h": "Clear bills", "f4_p": "VAT and service charge shown up front, with your BIN and invoice number on bills and receipts.",
		"f5_h": "Reports", "f5_p": "Sales by day, dish and hour, a closing report and CSV export.",
		"f6_h": "Your brand", "f6_p": "Your logo and colour on every screen and every printed QR card.",
		"plans_h": "Plans", "plans_lead": "Every plan has every feature. They differ only in how many dishes and branches you can add.",
		"plan_for_free": "To get started", "plan_for_pro": "For a growing restaurant", "plan_for_business": "For restaurant chains",
		"plan_dishes_upto": "Up to %s dishes", "plan_dishes_unl": "Unlimited dishes",
		"plan_branch_1": "1 branch", "plan_branches_n": "%s branches", "plan_branches_unl": "Unlimited branches",
		"plan_feat1": "QR ordering, kitchen screen, bills and reports", "plan_feat2": "Unlimited tables, staff and orders",
		"plan_start": "Start free", "plan_ask": "Ask us about %s",
		"plans_note": "Contact us to move up: once you have paid, we switch your restaurant to the new plan. Nothing on your menu is ever removed if a plan ends.",
		"faq_h":      "Questions restaurant owners ask", "faq_lead": "Something else? Call or WhatsApp us.",
		"band_h": "Ready in ten minutes", "band_p": "Add your menu, print the QR cards and put them on the tables.", "band_btn": "Create your restaurant",
		"contact_h": "Contact us", "contact_lead": "Want a free demo at your restaurant, or help setting up? Call, WhatsApp, email or message us on Facebook.",
		"foot_signup": "Sign up",
		"nav_blog":    "Blog", "blog_href": "/blog", "crumbs": "You are here",
		"blog_title":       "Blog – Guides for Restaurant Owners in Bangladesh | Bosho",
		"blog_description": "Practical guides for restaurant owners in Bangladesh: QR menus, table ordering, fewer wrong orders, kitchen screens, bills and running several branches.",
		"blog_kicker":      "Bosho blog", "blog_h1": "Guides for restaurant owners",
		"blog_lead": "Short, practical articles on running a busier, calmer restaurant: menus, orders, the kitchen and the bill.",
		"blog_read": "%s min read", "blog_all": "All articles", "blog_more": "More articles", "blog_other": "Also in:",
		"blog_cta_h": "Try Bosho in your restaurant", "blog_cta_p": "QR menu and table ordering, free up to 100 dishes. Most restaurants are ready in about ten minutes.",
	},
	"bn": {
		"title":       "বসো (Bosho) – রেস্টুরেন্টের জন্য QR মেনু ও টেবিল অর্ডার সিস্টেম",
		"description": "টেবিলে বসে QR কোড স্ক্যান করে অতিথিরা নিজের ফোন থেকে বাংলা, ইংরেজি, হিন্দি বা আরবিতে অর্ডার দেন ও বিল চান। কিচেন স্ক্রিন, ভ্যাটসহ বিল, রিপোর্ট। ১০০টি খাবার পর্যন্ত ফ্রি।",
		"nav_how":     "কীভাবে কাজ করে", "nav_features": "সুবিধা", "nav_plans": "প্ল্যান", "nav_faq": "প্রশ্নোত্তর",
		"nav_refer": "রেফার করে আয়", "nav_contact": "যোগাযোগ", "nav_login": "স্টাফ লগইন", "get_started": "শুরু করুন",
		"kicker":     "বাংলাদেশের রেস্টুরেন্টের জন্য QR মেনু ও টেবিল অর্ডার",
		"h1":         `অতিথিরা টেবিল থেকেই অর্ডার দেন। <span class="h1-soft">আপনার স্টাফ মন দেন রান্না আর সেবায়।</span>`,
		"lead":       "প্রতিটি টেবিলে একটি QR কোড। অতিথিরা নিজের ফোন থেকে বাংলা, ইংরেজি, হিন্দি বা আরবিতে অর্ডার দেন, খাবার কখন তৈরি হবে দেখেন, আর বিল চান। কোনো অ্যাপ নামাতে হয় না।",
		"cta_signup": "ফ্রিতে আপনার রেস্টুরেন্ট চালু করুন", "cta_tour": "কীভাবে চলে দেখুন",
		"hero_call": "কিছু জানতে চান? ফোন বা হোয়াটসঅ্যাপ করুন", "skip": "মূল অংশে যান", "menu_open": "মেনু খুলুন", "menu_close": "মেনু বন্ধ করুন",
		"ui_items": "৩টি আইটেম", "ui_items2": "২টি আইটেম", "ui_minutes": "১০–১৫ মিনিট", "ui_new": "নতুন অর্ডার", "ui_paid": "বিকাশে পরিশোধিত",
		"ui_scan": "স্ক্যান করে অর্ডার দিন", "ui_point": "ক্যামেরা QR-এর দিকে ধরুন", "ui_note": "ঝাল কম", "ui_you": "আপনি",
		"d_kacchi": "কাচ্চি বিরিয়ানি", "d_kebab": "শিক কাবাব", "d_borhani": "বোরহানি", "d_thali": "ভর্তা থালি", "d_tea": "চা", "d_fuchka": "ফুচকা",
		"d_kacchi_alt": "Kacchi Biryani", "d_kebab_alt": "Seekh Kebab", "d_borhani_alt": "Borhani", "d_thali_alt": "Bhorta Thali",
		"ui_you_initial": "আ", "ui_lang_local": "বাং",
		"ui_nav_main": "প্রধান", "ui_nav_menu": "মেনু", "ui_nav_footer": "ফুটার",
		"ui_wifi": "শুধু আপনার ওয়াই-ফাইতে অর্ডার", "ui_sales": "গত ৭ দিনের বিক্রি", "ui_colour": "একটা রং বেছে দেখুন", "ui_closing": "দিনশেষের রিপোর্ট",
		"ui_c1": "বিরিয়ানি", "ui_c2": "কাবাব", "ui_c3": "পানীয়",
		"proof_h":    "আপনার কাছে থাকা ফোন, ট্যাবলেট আর প্রিন্টারেই চলে",
		"pi_android": "অ্যান্ড্রয়েড ফোন", "pi_iphone": "আইফোন", "pi_tablet": "ট্যাবলেট", "pi_laptop": "ল্যাপটপ", "pi_printer": "যেকোনো প্রিন্টার",
		"pi_vat": "বিলে ভ্যাট ও BIN", "pi_bangla": "বাংলা", "pi_english": "English",
		"stat1_l": "অ্যাপ নামাতে হয় অতিথিদের", "stat2_u": "মিনিট", "stat2_l": "রেস্টুরেন্ট চালু করতে", "stat3_l": "খাবার, ফ্রি প্ল্যানেই", "stat4_l": "ভাষা: বাংলা, ইংরেজি, হিন্দি ও আরবি",
		"why_kicker": "কেন বসো", "why_h": "ব্যস্ত সন্ধ্যা, তবু কোনো হট্টগোল নেই।", "why_lead": "প্রতিটি রেস্টুরেন্টের চেনা ভিড়ের সময়ের সমস্যা, সমাধান টেবিলেই।", "why_before": "আগে",
		"why1_bad":   "অতিথিরা হাত তুলে ওয়েটার ডাকেন, তারপর অর্ডারের জন্য আবার অপেক্ষা।",
		"why1_h":     "প্রতিটি টেবিল তৈরি হলেই অর্ডার দেয়।",
		"why1_p":     "অতিথিরা ছবিসহ মেনু খোলেন, পছন্দমতো অপশন বাছেন, রান্নাঘরের জন্য নোট লেখেন আর নিজেরাই অর্ডার পাঠান। পানি বা ওয়েটার লাগবে? এক ট্যাপেই, চেঁচিয়ে ডাকতে হয় না।",
		"why2_bad":   "চিৎকার করে রান্নাঘরে অর্ডার বলা, নয়তো কাগজে লিখে হারিয়ে ফেলা।",
		"why2_h":     "রান্নাঘর প্রতিটি অর্ডার দেখে, ঠিক যেভাবে লেখা।",
		"why2_p":     "অর্ডার শব্দসহ কিচেন স্ক্রিনে আসে, নোট আর অপশনসহ। যত বেশি অপেক্ষা, টিকিট তত হলুদ, তারপর লাল হয়।",
		"why3_bad":   "হাতে যোগ করা বিল, মাঝরাতে ক্যাশ মেলানো।",
		"why3_h":     "বিল আর দিনশেষের হিসাব নিজে থেকেই হয়।",
		"why3_p":     "প্রতিটি বিলে ভ্যাট ও সার্ভিস চার্জ নিজেই হিসাব হয়। দিনশেষের রিপোর্টে ক্যাশ, বিকাশ, নগদ আর কার্ডে কত টাকা এল দেখা যায়, ক্যাশ ড্রয়ারের সাথে মেলানোর জন্য প্রস্তুত।",
		"how_kicker": "আপনার অতিথিদের জন্য", "feat_kicker": "সুবিধা",
		"setup_kicker": "শুরু করা", "setup_h": "চার ধাপেই চালু।", "setup_lead": "বেশিরভাগ রেস্টুরেন্ট দশ মিনিটের মতো সময়েই প্রস্তুত। চাইলে আমরাই সেটআপ করে দিই।",
		"setup1_h": "রেস্টুরেন্ট তৈরি করুন", "setup1_p": "ফ্রিতে সাইন আপ করুন। প্রথম শাখা সাথে সাথেই তৈরি।",
		"setup2_h": "মেনু যোগ করুন", "setup2_p": "বাংলা ও ইংরেজিতে খাবার, ছবি, দাম আর অপশনসহ।",
		"setup3_h": "QR কার্ড ছাপান", "setup3_p": "প্রতিটি টেবিলের নিজস্ব কার্ড, আপনার লোগোসহ। যেকোনো প্রিন্টারেই চলে।",
		"setup4_h": "অর্ডার নেওয়া শুরু", "setup4_p": "কিচেন, ওয়েটার আর ক্যাশিয়ারকে আলাদা লগইন দিন, ব্যস, চালু।",
		"band_wa": "হোয়াটসঅ্যাপে কথা বলুন", "c_call": "ফোন", "c_wa": "হোয়াটসঅ্যাপ", "c_mail": "ইমেইল", "c_fb": "ফেসবুক",
		"foot_product": "প্রোডাক্ট", "foot_company": "বসো", "foot_account": "অ্যাকাউন্ট",
		"showcase":     "বসো যেভাবে কাজ করে: অতিথি টেবিলের QR স্ক্যান করেন, মেনু থেকে অর্ডার দেন, কিচেন রান্না করে, ওয়েটার খাবার দিয়ে যান, আর অতিথি বিল দেন।",
		"refer_kicker": "রেফার করে আয়",
		"refer_h":      `কোনো রেস্টুরেন্ট চেনেন? পান <b class="refer-amt">৳৫০০</b>`,
		"refer_p":      "বসো কাজে লাগবে এমন একটি রেস্টুরেন্টের খবর আমাদের ইমেইল করুন। তাদের সেটআপ শেষ হলেই আমরা আপনাকে ৳৫০০ পাঠাব।",
		"refer_1":      "<b>ইমেইল করুন</b> রেস্টুরেন্টের নাম ও এলাকা, মালিকের নাম ও ফোন নম্বর, আর আপনার নিজের ফোন নম্বর।",
		"refer_2":      "<b>আমরা সেটআপ করে দিই</b>: মেনু, টেবিল আর QR কার্ড।",
		"refer_3":      "<b>আপনি পান ৳৫০০</b>, সেটআপ শেষ হওয়ামাত্র।",
		"refer_note":   "প্রতিটি রেস্টুরেন্টের জন্য একটিই পুরস্কার, যিনি প্রথম রেফার করবেন তাঁর।",
		"refer_btn":    "রেফারেল ইমেইল করুন",
		"how_h":        "কীভাবে কাজ করে", "how_lead": "বসা থেকে বিল দেওয়া পর্যন্ত চারটি ধাপ।",
		"how1_h": "টেবিলে স্ক্যান", "how1_p": "প্রতিটি টেবিলের নিজস্ব ছাপানো QR কোড। ফোনের ব্রাউজারেই ডিজিটাল মেনু খুলে যায়।",
		"how2_h": "একসাথে অর্ডার", "how2_p": "এক টেবিলের বন্ধুরা যার যার ফোন থেকে একটি কার্টেই অর্ডার যোগ করেন।",
		"how3_h": "কিচেনে রান্না", "how3_p": "অর্ডার শব্দসহ কিচেনের ট্যাবলেটে চলে আসে। অতিথিরা দেখেন খাবার কখন তৈরি হবে।",
		"how4_h": "বিল ও রিভিউ", "how4_p": "অতিথিরা বিল চেয়ে টেবিলেই নগদ, বিকাশ, নগদ বা কার্ডে দাম দেন।",
		"feat_h": "ব্যস্ত রেস্টুরেন্টের জন্য তৈরি", "feat_lead": "আপনার কাছে থাকা ফোন আর ট্যাবলেটের ব্রাউজারেই সব চলে।",
		"f1_h": "চারটি ভাষা", "f1_p": "বাংলা, ইংরেজি, হিন্দি ও আরবি। অতিথিরা যেকোনো সময় ভাষা বদলাতে পারেন, স্টাফের স্ক্রিনও চার ভাষাতেই চলে।",
		"f2_h": "কিচেন স্ক্রিন", "f2_p": "নতুন, রান্না হচ্ছে আর তৈরি—তিন কলাম; অপেক্ষা বাড়লে টিকিটের রং বদলায়।",
		"f3_h": "ভুয়া অর্ডার নয়", "f3_p": "প্রতিটি অর্ডার স্টাফ গ্রহণ করেন, আর চাইলে শুধু আপনার ওয়াই-ফাই থেকেই অর্ডার নেওয়া যায়।",
		"f4_h": "পরিষ্কার বিল", "f4_p": "ভ্যাট ও সার্ভিস চার্জ আগেই দেখানো হয়, বিল ও রসিদে আপনার BIN আর ইনভয়েস নম্বর।",
		"f5_h": "রিপোর্ট", "f5_p": "দিন, খাবার ও ঘণ্টা অনুযায়ী বিক্রি, দিনশেষের রিপোর্ট আর CSV ডাউনলোড।",
		"f6_h": "আপনার ব্র্যান্ড", "f6_p": "প্রতিটি স্ক্রিনে আর ছাপানো প্রতিটি QR কার্ডে আপনার লোগো ও রং।",
		"plans_h": "প্ল্যান", "plans_lead": "সব প্ল্যানেই সব সুবিধা। পার্থক্য শুধু কতগুলো খাবার আর শাখা যোগ করা যায়।",
		"plan_for_free": "শুরু করার জন্য", "plan_for_pro": "বাড়তে থাকা রেস্টুরেন্টের জন্য", "plan_for_business": "রেস্টুরেন্ট চেইনের জন্য",
		"plan_dishes_upto": "%sটি খাবার পর্যন্ত", "plan_dishes_unl": "যত খুশি খাবার",
		"plan_branch_1": "১টি শাখা", "plan_branches_n": "%sটি শাখা", "plan_branches_unl": "যত খুশি শাখা",
		"plan_feat1": "QR অর্ডার, কিচেন স্ক্রিন, বিল ও রিপোর্ট", "plan_feat2": "যত খুশি টেবিল, স্টাফ ও অর্ডার",
		"plan_start": "ফ্রিতে শুরু করুন", "plan_ask": "%s নিয়ে জানতে চাই",
		"plans_note": "বড় প্ল্যান নিতে আমাদের সাথে যোগাযোগ করুন: টাকা পাওয়ার পর আমরা আপনার রেস্টুরেন্ট নতুন প্ল্যানে নিয়ে যাই। প্ল্যান শেষ হলেও আপনার মেনু থেকে কিছুই মুছে যায় না।",
		"faq_h":      "রেস্টুরেন্ট মালিকদের সাধারণ প্রশ্ন", "faq_lead": "আরও কিছু জানতে চান? ফোন বা হোয়াটসঅ্যাপ করুন।",
		"band_h": "দশ মিনিটেই প্রস্তুত", "band_p": "মেনু যোগ করুন, QR কার্ড ছাপান, টেবিলে রেখে দিন।", "band_btn": "আপনার রেস্টুরেন্ট তৈরি করুন",
		"contact_h": "যোগাযোগ", "contact_lead": "আপনার রেস্টুরেন্টে ফ্রি ডেমো বা সেটআপে সাহায্য চান? ফোন, হোয়াটসঅ্যাপ, ইমেইল বা ফেসবুকে মেসেজ দিন।",
		"foot_signup": "সাইন আপ",
		"nav_blog":    "ব্লগ", "blog_href": "/bn/blog", "crumbs": "আপনি এখানে",
		"blog_title":       "ব্লগ – বাংলাদেশের রেস্টুরেন্ট মালিকদের জন্য গাইড | বসো",
		"blog_description": "বাংলাদেশের রেস্টুরেন্ট মালিকদের জন্য কাজের গাইড: QR মেনু, টেবিলে অর্ডার, ভুল অর্ডার কমানো, কিচেন স্ক্রিন, বিল আর একাধিক শাখা চালানো।",
		"blog_kicker":      "বসো ব্লগ", "blog_h1": "রেস্টুরেন্ট মালিকদের জন্য গাইড",
		"blog_lead": "রেস্টুরেন্ট আরও সহজে চালানোর ছোট, কাজের লেখা: মেনু, অর্ডার, কিচেন আর বিল।",
		"blog_read": "%s মিনিটে পড়া", "blog_all": "সব লেখা", "blog_more": "আরও লেখা", "blog_other": "অন্য ভাষায়:",
		"blog_cta_h": "আপনার রেস্টুরেন্টে বসো চালিয়ে দেখুন", "blog_cta_p": "QR মেনু আর টেবিলে অর্ডার, ১০০টি খাবার পর্যন্ত ফ্রি। বেশিরভাগ রেস্টুরেন্ট ১০ মিনিটের মধ্যে চালু হয়ে যায়।",
	},
	"hi": homeTextHi,
	"ar": homeTextAr,
}

// homeFAQ is shown on the page and repeated in the FAQPage data and llms.txt. Answers must stay
// true to the code: no payment gateway (staff confirm payments), owner pages are in English.
var homeFAQ = map[string][]faqItem{
	"en": {
		{"What is Bosho?", "Bosho is a QR menu and table ordering system for restaurants in Bangladesh. Each table gets a QR code. Guests scan it, read the menu with photos in Bangla, English, Hindi or Arabic, order from their own phone and ask for the bill. Orders go straight to a kitchen screen."},
		{"How much does Bosho cost?", "You can start for free. The Free plan has every feature, with up to 100 dishes and 1 branch. Pro has unlimited dishes and up to 10 branches, and Business has unlimited dishes and branches. Call or WhatsApp us for Pro and Business prices."},
		{"Do guests need to install an app?", "No. The QR code opens the menu in the phone's web browser, on Android or iPhone. Guests do not need an account either."},
		{"Do I need to buy special devices?", "No. Bosho runs in the browser on the phones, tablets and computers you already have. You can print the QR cards on any printer."},
		{"Can guests pay with bKash or Nagad?", "Yes, straight to your own merchant account. The guest sees your merchant number and the amount on their phone, pays in their bKash or Nagad app and sends the transaction ID; your cashier checks that the money arrived and confirms. Your payment QR, Bangla QR included, can be on the counter screen and the printed bill. Cash and card work as before. No money goes through Bosho, and it does not check payments automatically."},
		{"Does Bosho handle VAT and service charge?", "Yes. You set your VAT and service charge percentages once. Bills and receipts show them, with your BIN and invoice number, and the server always does the sums."},
		{"Does it work for a restaurant with several branches?", "Yes. Each branch has its own menu, tables, staff and invoice numbers, and the owner sees all branches together in the dashboard and reports. The Free plan has 1 branch; Pro and Business have more."},
		{"How long does it take to set up?", "Most restaurants are ready in about ten minutes: add the menu, print the QR cards and put them on the tables. We can also set it up for you."},
		{"Is Bosho in Bangla?", "Yes. Guests see the menu in English and the language of the restaurant's country: Bangla in Bangladesh, Hindi in India, Arabic in Arab countries, where pages read right to left. They can switch at any time. The owner types each dish name in English and in that language. The kitchen, waiter, counter and owner's pages work in the same languages."},
	},
	"bn": {
		{"বসো কী?", "বসো হলো বাংলাদেশের রেস্টুরেন্টের জন্য একটি QR মেনু ও টেবিল অর্ডার সিস্টেম। প্রতিটি টেবিলে একটি QR কোড থাকে। অতিথিরা সেটি স্ক্যান করে ছবিসহ মেনু বাংলা, ইংরেজি, হিন্দি বা আরবিতে দেখেন, নিজের ফোন থেকে অর্ডার দেন আর বিল চান। অর্ডার সোজা কিচেন স্ক্রিনে চলে যায়।"},
		{"বসো ব্যবহারে খরচ কত?", "ফ্রিতেই শুরু করতে পারেন। ফ্রি প্ল্যানে সব সুবিধা আছে, ১০০টি খাবার আর ১টি শাখা পর্যন্ত। প্রো প্ল্যানে যত খুশি খাবার আর ১০টি শাখা পর্যন্ত, বিজনেস প্ল্যানে যত খুশি খাবার ও শাখা। প্রো ও বিজনেসের দাম জানতে ফোন বা হোয়াটসঅ্যাপ করুন।"},
		{"অতিথিদের কি কোনো অ্যাপ নামাতে হয়?", "না। QR কোড ফোনের ব্রাউজারেই মেনু খুলে দেয়, অ্যান্ড্রয়েড বা আইফোন যেটাই হোক। অতিথিদের কোনো অ্যাকাউন্টও লাগে না।"},
		{"আলাদা কোনো যন্ত্র কিনতে হবে?", "না। আপনার কাছে থাকা ফোন, ট্যাবলেট বা কম্পিউটারের ব্রাউজারেই বসো চলে। QR কার্ড যেকোনো প্রিন্টারে ছাপানো যায়।"},
		{"অতিথিরা কি বিকাশ বা নগদে দাম দিতে পারেন?", "হ্যাঁ, সরাসরি আপনার নিজের মার্চেন্ট অ্যাকাউন্টে। অতিথি নিজের ফোনে আপনার মার্চেন্ট নম্বর ও টাকার পরিমাণ দেখেন, বিকাশ বা নগদ অ্যাপে পেমেন্ট করে ট্রানজেকশন আইডি পাঠান। টাকা এসেছে কি না দেখে ক্যাশিয়ার নিশ্চিত করেন। কাউন্টারের স্ক্রিনে ও ছাপানো বিলে আপনার পেমেন্ট QR, বাংলা QR-সহ, দেখানো যায়। ক্যাশ ও কার্ড আগের মতোই চলে। বসোর মাধ্যমে কোনো টাকা যায় না, আর বসো নিজে থেকে পেমেন্ট যাচাই করে না।"},
		{"ভ্যাট ও সার্ভিস চার্জ কি হিসাব হয়?", "হ্যাঁ। ভ্যাট ও সার্ভিস চার্জের হার একবার ঠিক করে দিলেই হয়। বিল ও রসিদে সেগুলো দেখায়, সাথে আপনার BIN আর ইনভয়েস নম্বর, আর হিসাব সবসময় সার্ভার নিজেই করে।"},
		{"একাধিক শাখার রেস্টুরেন্টে কি চলে?", "হ্যাঁ। প্রতিটি শাখার নিজস্ব মেনু, টেবিল, স্টাফ আর ইনভয়েস নম্বর থাকে, আর মালিক ড্যাশবোর্ড ও রিপোর্টে সব শাখা একসাথে দেখেন। ফ্রি প্ল্যানে ১টি শাখা; প্রো ও বিজনেসে আরও বেশি।"},
		{"সেটআপ করতে কত সময় লাগে?", "বেশিরভাগ রেস্টুরেন্ট দশ মিনিটের মতো সময়েই প্রস্তুত: মেনু যোগ করুন, QR কার্ড ছাপান, টেবিলে রাখুন। চাইলে আমরাই সেটআপ করে দিতে পারি।"},
		{"বসো কি বাংলায় চলে?", "হ্যাঁ। অতিথিরা মেনু দেখেন ইংরেজিতে আর রেস্টুরেন্টের দেশের ভাষায়: বাংলাদেশে বাংলা, ভারতে হিন্দি, আরব দেশে আরবি (ডান থেকে বামে)। যেকোনো সময় ভাষা বদলানো যায়। মালিক প্রতিটি খাবারের নাম ইংরেজিতে আর সেই ভাষায় লেখেন। কিচেন, ওয়েটার, কাউন্টার আর মালিকের পেজও একই ভাষাগুলোতে চলে।"},
	},
	"hi": homeFAQHi,
	"ar": homeFAQAr,
}
