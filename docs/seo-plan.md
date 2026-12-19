# Bosho SEO and growth plan

As of 2026-12-12.

The goal is for restaurant owners in Bangladesh to find Bosho when they search Google, Bing or AI tools (ChatGPT, Perplexity, Gemini) for a QR menu or table ordering system, in Bangla and in English. The website side is done and live on bosho.food. What remains is mostly outside the code: listings, links, content and prices.

## Already live on bosho.food

- Home page in English (`/`) and Bangla (`/bn`), with a বাংলা / English switch at the top.
- Search title and description aimed at "QR menu", "table ordering" and "Bangladesh".
- Plans section (Free, Pro, Business) and a "Questions restaurant owners ask" section with 9 answers.
- Structured data for Google and AI tools: organisation, app with its Free plan, and the questions and answers.
- Link preview picture for WhatsApp and Facebook, with the Facebook App ID (`FACEBOOK_APP_ID`).
- `robots.txt`, `sitemap.xml` and `llms.txt` (a plain summary for AI tools).
- Private pages (guest table links, staff, owner, admin, login, signup) are hidden from search.
- Google Search Console verified (TXT record at Dynadot) and the sitemap submitted.

The code is in `internal/server/seo.go` (page text in both languages, robots, sitemap, llms.txt, structured data).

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

## How to measure

A search for "Bosho" or "bosho.food" should find the site within days to a couple of weeks. Broad searches such as "QR menu Bangladesh" usually take 3 to 6 months of links and content. Nobody can guarantee a first place.

| When | Where | What good looks like |
| --- | --- | --- |
| After a day | UptimeRobot, or bosho.food in a private window | Page loads in 1 to 2 seconds, not 20+ |
| In 3 to 7 days | Search Console → Pages | `/` and `/bn` listed as Indexed; `/login`, `/signup` and similar shown as "Excluded by noindex" or "Blocked by robots.txt" (expected) |
| In 3 to 7 days | Search Console → Sitemaps | Status Success, 2 discovered pages |
| After 1 to 2 weeks | Search Console → Performance | Searches that show Bosho, with views and clicks; use the list to tune the page text |
| Monthly | Search Console → Security & Manual actions | "No issues detected" |
| Monthly | Google, ChatGPT, Perplexity | Ask "QR ordering system for restaurants in Bangladesh" and search "Bosho QR menu"; note whether Bosho appears |

Useful checkers:

- Google Rich Results Test: https://search.google.com/test/rich-results
- Facebook Sharing Debugger: https://developers.facebook.com/tools/debug/ (use **Scrape Again** after changing the preview)
- PageSpeed Insights: https://pagespeed.web.dev
