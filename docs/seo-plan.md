# Bosho SEO and growth plan

As of 2026-12-22.

The goal is for restaurant owners in Bangladesh to find Bosho when they search Google, Bing or AI tools (ChatGPT, Perplexity, Gemini) for a QR menu or table ordering system, in Bangla and in English. The website side is done and live on bosho.food. What remains is mostly outside the code: listings, links, content and prices.

## Already live on bosho.food

- Home page in English (`/`), Bangla (`/bn`), Hindi (`/hi`) and Arabic (`/ar`), linked to each other with hreflang (x-default is English). A language dropdown at the top lists all four languages for every visitor; nothing is redirected or hidden from crawlers.
- Search title and description aimed at "QR menu", "table ordering" and "Bangladesh".
- Plans section (Free, Pro, Business) and a "Questions restaurant owners ask" section with 9 answers.
- Structured data for Google and AI tools: organisation, app with its Free plan, and the questions and answers.
- Link preview picture for WhatsApp and Facebook, with the Facebook App ID (`FACEBOOK_APP_ID`).
- `robots.txt`, `sitemap.xml` and `llms.txt` (a plain summary for AI tools).
- Private pages (guest table links, staff, owner, admin, login, signup) are hidden from search.
- Google Search Console verified (TXT record at Dynadot) and the sitemap submitted.

The code is in `internal/server/seo.go` (English and Bangla page text, robots, sitemap, llms.txt, structured data), `home_hi.go` and `home_ar.go` (Hindi and Arabic page text) and `blog.go` (the blog).

## This week

Six short tasks, about 1 to 2 hours in all. Bing and the keep-awake monitor matter most: Bing feeds ChatGPT search and Copilot, and a site that takes 20+ seconds to wake up can be skipped by crawlers.

- [ ] **Request indexing** for both pages in Search Console.
  URL inspection at the top: paste `https://bosho.food/`, then **Request indexing**; repeat for `https://bosho.food/bn`.
- [ ] **Bing Webmaster Tools** (bing.com/webmasters).
  Choose **Import from Google Search Console**; it brings the site and the sitemap in one step.
- [ ] **UptimeRobot keep-awake monitor.**
  HTTP(s) monitor on `https://bosho.food/healthz`, every 10 minutes (Render's free plan sleeps after 15 minutes without visitors). Turn on email alerts.
- [ ] **Google Business Profile** (business.google.com).
  Bosho as a business in Bangladesh: category "Software company", phone +8801833885484, website https://bosho.food. Puts Bosho on Google Maps and in local results.
- [ ] **Facebook page.**
  Set the page's website field to `https://bosho.food` and post the link once so the new preview card shows.
- [ ] **Decide Pro and Business prices.**
  Then add them to the Plans section, the questions and the structured data. Owners and AI tools look for a price.

## This month: links and mentions

Links and mentions on other sites now move rankings more than anything on the page itself, and AI tools recommend what other sites talk about. Use the same name and details everywhere: "Bosho", bosho.food, +8801833885484, bosho.food@protonmail.com.

- [ ] **LinkedIn company page** for Bosho, with the website link and a short description.
- [ ] **Restaurant-owner and business groups on Facebook** (Bangladesh).
  One good post per group: a short demo video or screenshots and the link. No repeated posting.
- [ ] **Restaurants already using Bosho.**
  Ask each to mention it on their Facebook page, for example "Order from your table with Bosho", with the link, and to leave a Google review once the Business Profile exists.
- [ ] **Free listings.**
  Bangladeshi startup and business directories; software review sites such as Capterra and G2.
- [ ] **Bangladeshi tech and startup blogs.**
  Offer a short story or a guest post, for example "How a Dhaka restaurant cut order mistakes with QR ordering".

## Content

Each useful article is one more page that can rank, and Bangla searches have far less competition than English ones. Start with a simple blog section on bosho.food, then one article every week or two, Bangla first with an English version.

| Article (Bangla) | In English | Search it answers |
| --- | --- | --- |
| রেস্টুরেন্টের জন্য QR মেনু কীভাবে বানাবেন | How to make a QR menu for your restaurant | QR menu, digital menu |
| ওয়েটারের ভুল অর্ডার কমানোর ৫টি উপায় | 5 ways to cut waiter order mistakes | wrong orders, restaurant service |
| রেস্টুরেন্ট বিলে ভ্যাট হিসাবের নিয়ম | How VAT works on restaurant bills | restaurant VAT Bangladesh |
| কিচেন স্ক্রিন কেন দরকার | Why a kitchen screen beats paper tickets | kitchen display system |
| একাধিক শাখার রেস্টুরেন্ট চালানোর সহজ উপায় | Running a restaurant with several branches | restaurant branch management |

- [x] Build the blog section on bosho.food: `/bn/blog` and `/blog` (2026-12-19). To add an article, see workflow Q in `docs/feature-guide.md`.
- [x] Write the first two articles, in Bangla and English: QR menu (`qr-menu-for-restaurant`) and wrong orders (`reduce-wrong-orders`) (2026-12-19).
- [ ] After deploying, request indexing for `/bn/blog`, `/blog` and each article in Search Console.
- [ ] Next articles from the table above, one every week or two: restaurant VAT on bills (check the current rates first), kitchen screen, several branches.
- [ ] **Larger idea, needs a product decision:** a public menu page for each restaurant (`bosho.food/r/restaurant-name`) that Google can list. Searches like "[restaurant name] menu" are common, and every page would carry a "Powered by Bosho" link.

## Hindi and Arabic (added 2026-12-22)

Who they are for: restaurant owners anywhere who search in Hindi (India) or Arabic (the Arab countries). The pages say honestly that Bosho is made in Bangladesh and that prices and bills are in Bangladeshi taka for now; they do not name Bangladesh in the search title, so they can show for general searches.

| Page | Search it aims at |
| --- | --- |
| `/hi` | QR मेन्यू, QR कोड मेन्यू, टेबल ऑर्डर सिस्टम, रेस्टोरेंट के लिए डिजिटल मेन्यू |
| `/ar` | منيو QR، قائمة طعام QR، منيو إلكتروني، نظام الطلب من الطاولة |
| `/hi/blog/qr-menu-for-restaurant`, `/ar/blog/qr-menu-for-restaurant` | how to make a QR menu (QR मेन्यू कैसे बनाएँ / كيف تنشئ منيو QR) |
| `/hi/blog/reduce-wrong-orders`, `/ar/blog/reduce-wrong-orders` | wrong orders in a restaurant (गलत ऑर्डर कम करें / تقليل الطلبات الخاطئة) |

- [x] Hindi and Arabic home pages, and both articles in Hindi and Arabic with banners; blog at `/hi/blog` and `/ar/blog`; all in the sitemap with hreflang, and in `llms.txt` (2026-12-22).
- [ ] After deploying, in Search Console: request indexing for `/hi`, `/ar`, `/hi/blog`, `/ar/blog` and the four new articles. A week later, check **Indexing → Pages** and that no hreflang errors are reported.
- [ ] Have a native Hindi and a native Arabic speaker read the home pages and the articles once. Awkward wording costs more than it gains.
- [ ] Before promoting Bosho to restaurants in India or Arab countries (directories, groups, ads), decide on other currencies: an owner who signs up and sees taka on every bill will leave. Until then the Hindi and Arabic pages mainly win searches and links, not customers.
- [ ] Links matter more than the page itself here too: a mention on a Hindi or Arabic restaurant or tech site is worth more than any wording change.

## How to measure

A search for "Bosho" or "bosho.food" should find the site within days to a couple of weeks. Broad searches such as "QR menu Bangladesh" usually take 3 to 6 months of links and content; broad Hindi and Arabic searches ("QR मेन्यू", "منيو QR") have strong competition and take longer. Nobody can guarantee a first place: Google ranks by how useful and how linked-to a page is, and the page text only gets it considered.

| When | Where | What good looks like |
| --- | --- | --- |
| After a day | UptimeRobot, or bosho.food in a private window | Page loads in 1 to 2 seconds, not 20+ |
| In 3 to 7 days | Search Console → Pages | `/` and `/bn` listed as Indexed; `/login`, `/signup` and similar shown as "Excluded by noindex" or "Blocked by robots.txt" (expected) |
| In 3 to 7 days | Search Console → Sitemaps | Status Success, 16 discovered pages |
| After 1 to 2 weeks | Search Console → Performance | Searches that show Bosho, with views and clicks; use the list to tune the page text |
| Monthly | Search Console → Security & Manual actions | "No issues detected" |
| Monthly | Google, ChatGPT, Perplexity | Ask "QR ordering system for restaurants in Bangladesh" and search "Bosho QR menu"; note whether Bosho appears |

Useful checkers:

- Google Rich Results Test: https://search.google.com/test/rich-results
- Facebook Sharing Debugger: https://developers.facebook.com/tools/debug/ (use **Scrape Again** after changing the preview)
- PageSpeed Insights: https://pagespeed.web.dev
