# Task prompt: languages by country

Status: **not started** (21 December 2026). Written against commit `3b6d3f1`.

## How to use this prompt

Paste the prompt below into Claude Code from the `restaurant-menu` folder. It is a single task in four phases, and each phase ends with a commit, so you can stop between them.

Before you paste it:

1. Push or pull any unpushed language work, so `main` holds everything. Otherwise Claude starts from the English and Bangla code that is on `main` today.
2. Fix `.env` so `make run` starts (placeholder lines like `<project-ref>` stop it today). Claude needs the running app to see the broken layouts.
3. Answer the open questions at the end of this file, or delete the ones you are happy to leave to Claude.

---

## The prompt

````markdown
# Task: languages by country, on every page, with layouts that hold

Bosho (this repo) is a QR table-ordering app in Go + htmx. Today it has two languages:

- `internal/i18n/i18n.go` holds the guest and staff texts as `{English, Bangla}` pairs. The guest language is the `lang` cookie (Bangla by default). The staff language is the `staff_lang` cookie (English by default).
- The home page texts are in `homeText` and `homeFAQ` in `internal/server/seo.go`. Bangla lives under `/bn`. Blog articles live in `web/blog/en` and `web/blog/bn`.
- Dish names and descriptions are stored as `name_bn` / `desc_bn` next to the English ones, and the `pick` template helper chooses between them.
- The owner pages (`web/templates/owner.html`) and the admin panel (`web/templates/admin.html`) are English only.
- Fonts: Inter (Latin) and Hind Siliguri (Bengali) in `web/static/fonts`.

Work in four phases. Finish each phase with `make test` green and its own commit before you start the next.

## Phase 1: fix the broken layouts in the existing languages

After switching language, the layout breaks on the home page, the guest menu and the staff screens (kitchen, waiter, counter).

1. Run the app (`make run`, `DEMO=1`) and open each of these pages in English and in Bangla, at 360 px, 768 px and 1280 px wide.
2. List every break you find (overflow, clipped or wrapping buttons, overlapping text, wrong line height, a half-translated page) with the page, the width and the cause.
3. Fix the causes in CSS and templates. Prefer layouts that grow with the text (flex-wrap, min-width: 0, no fixed widths on buttons and tabs) over per-language tweaks.
4. Find any text that is still hard-coded in one language (for example the EN/বাং labels in the home page phone picture) and move it into the texts.

## Phase 2: one language system with N languages

Replace the two-language design with one that takes any number of languages, before adding new ones.

- Supported languages: `en`, `bn`, `hi` (Hindi), `ar` (Arabic). English is the fallback for any missing text.
- One registry says, for each language: its code, its name in its own script (English, বাংলা, हिन्दी, العربية), its direction (`ltr`, or `rtl` for Arabic), its digits and its font.
- The texts become a lookup by language instead of `[2]string`. A test fails when a key is missing in any supported language.
- One cookie decides the language on every page (guest, staff, owner, admin). Keep reading the old `lang` and `staff_lang` cookies so nobody loses their choice.
- `<html lang dir>` comes from the registry on every template. Use CSS logical properties (`margin-inline-start`, `inset-inline-end`, `text-align: start`) so Arabic mirrors without a second stylesheet. Icons that point a direction (arrows, chevrons) flip in RTL.
- Add self-hosted fonts for Devanagari and Arabic, loaded only on pages in that language. Keep the page weight low.

## Phase 3: choose the languages by country

The visitor's country decides which languages the switcher offers:

| Country | Languages offered | Default |
| --- | --- | --- |
| Bangladesh (BD) | English, Bangla | Bangla on guest screens, as today |
| India (IN) | English, Hindi | English |
| Arab countries: SA, AE, QA, KW, BH, OM, JO, LB, EG, IQ, SY, YE, PS, MA, DZ, TN, LY, SD, MR | English, Arabic | English |
| Anywhere else | English only, no switcher | English |

- Read the country from the `CF-IPCountry` header when `TRUST_PROXY=1` (Cloudflare in front). Otherwise look it up from the client IP (`clientIP` in `internal/server/network.go`) in a free, offline IP-to-country database bundled with the app, such as DB-IP Lite. Do not call an outside service per request.
- A setting `COUNTRY_OVERRIDE` (for example `IN`) forces the country, for local testing. Document it in `README.md` and `.env.example`.
- A guest's menu follows the restaurant's country, not the guest's: a restaurant in Dhaka offers English and Bangla to every guest, including a tourist from India. Add a country to the restaurant (default BD) that the owner can set in their profile.
- A choice the visitor made in the switcher always wins over the default, but only among the languages offered.
- Search engines: keep `/` (English) and `/bn` as they are. Add `/hi` and `/ar` for the home page, with `hreflang` links between all four, and keep them in the sitemap. Crawlers come from the US, so country detection must never redirect or hide a page from them.

## Phase 4: Hindi and Arabic texts on every page

- Translate every text key into Hindi and Arabic: guest, staff, owner, admin, the home page and its FAQ, emails. Natural, short phrasing a restaurant guest or waiter would use. Keep money in the restaurant's currency format.
- Translate the owner pages and admin panel into Bangla too, since they become multilingual.
- Dishes: let the owner add a name and description per offered language (Hindi for India, Arabic for Arab countries). Replace `name_bn` / `desc_bn` with a per-language table in a new migration, carrying the Bangla data across. A missing translation falls back to English.
- Blog: no new articles. The blog shows the languages it has.
- Check each page again in Hindi and Arabic at 360, 768 and 1280 px, as in phase 1. In Arabic, check that the whole page mirrors and that numbers, prices and phone numbers still read left to right.

## Rules

- Follow `CLAUDE.md`. Run the `presentation-sync` skill at the end, because this changes what guests, staff and owners can do.
- Do not commit anything in `business/`.
- Keep the guest menu fast on a cheap Android phone: no new JavaScript framework, no font downloads that a page does not need.
- When something here conflicts with the code, stop and ask before choosing.
````

---

## Acceptance checklist

- [ ] Home page, guest menu and staff screens show no overflow or clipped text in any language at 360, 768 and 1280 px.
- [ ] With `COUNTRY_OVERRIDE=BD` the switcher shows English and বাংলা; `IN` shows English and हिन्दी; `SA` shows English and العربية; `US` shows no switcher.
- [ ] In Arabic the whole page runs right to left, while prices and phone numbers still read left to right.
- [ ] Owner pages and the admin panel switch language like every other page.
- [ ] A guest from India scanning a table in a Dhaka restaurant gets English and Bangla.
- [ ] Old `lang` and `staff_lang` cookies still pick the same language as before.
- [ ] `/`, `/bn`, `/hi` and `/ar` link to each other with `hreflang` and are in the sitemap.
- [ ] A dish with no Hindi or Arabic name shows its English name.
- [ ] `make test` passes, with a test that fails on a missing text key.
- [ ] `FEATURES.md`, `DECK.md` and `feature-guide.md` describe the new languages.

## Open questions

The prompt makes a choice on each of these. Change the prompt if you want otherwise.

- **Guest menu language:** the prompt follows the restaurant's country, not the guest's. Should a tourist get their own language too?
- **Default in India and Arab countries:** the prompt starts in English. Should guests start in Hindi or Arabic instead, as Bangladesh starts in Bangla?
- **Arab country list:** the prompt covers the 19 Arabic-speaking countries in the table. Add or remove any?
- **Hosting:** Cloudflare gives the country for free in a header. Fly and Render do not, so the app needs the bundled IP database (about 5 MB, updated monthly). Is the live site behind Cloudflare?
- **Translation quality:** Claude writes the Hindi and Arabic texts. Who checks them before restaurants in India or the Gulf see them?
- **Unpushed work:** if your earlier language work turns up, should Claude build on it or start from `main`?
