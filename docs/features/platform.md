# Platform: how Bosho runs

For developers and whoever looks after the server. Setup steps and every setting are in the [README](../../README.md). [All features](README.md)

## Foundations

### P-01 Web app

A Go server that sends HTML, with htmx for updates. It works in any phone browser, with nothing to install.

### P-02 Many restaurants, one installation

A business groups its branches. Every query is limited to one branch, or one business in "All branches", so restaurants never see each other's data.

### P-03 Exact money

Amounts are stored in poisha. The server works out prices, discounts, VAT and service charge. A dish's name and price are copied onto each order, so old bills never change.

### P-04 A bill belongs to a group

Not to a table. This is what lets two groups at one table have separate bills.

### P-11 Safe writes

Money changes are saved completely or not at all, and a second tap changes nothing. A cleanup job runs every 10 minutes for idle groups without orders, old carts and old calls. It never closes a group that has orders. The app keeps working when photo storage or Redis is down.

## Speed and live updates

### P-14 Live updates

Kitchen, counter and guest screens update within a moment over one open connection each (Server-Sent Events). If that fails, they check every 3 to 4 seconds instead. Live updates live in the app's memory, so run **one instance** only.

### P-05 Change counter

With Redis set, a screen that asks for news gets an empty answer when nothing changed, without touching the database. Redis is optional.

### P-09 Weak internet

A "No internet. Reconnecting…" banner, buttons that can't send twice, and screens that catch up when the connection returns. Orders can't be sent while offline.

### P-10 Fast on slow phones

The app serves its own fonts, static files are cached, and dish photos come in two sizes.

## Languages and the public site

### P-18 Languages by country

A restaurant's screens follow the country in its profile. Login, sign-up and admin pages follow the visitor's country. The home page and blog offer all four languages to everyone. Test with `COUNTRY_OVERRIDE`; refresh the country database monthly with `make geoip`.

### P-16 Home page

A tour of the product in English (`/`), Bangla (`/bn`), Hindi (`/hi`) and Arabic (`/ar`): how it works, features, setup, plans and questions. It reads completely without JavaScript.

### P-17 Blog

Guides for restaurant owners at `/blog`, `/bn/blog`, `/hi/blog` and `/ar/blog`. Articles are files in the code; there is no editor. Steps to publish one: [workflow Q in the feature guide](../feature-guide.md#q-publishing-a-blog-article-bosho-team).

### P-15 Search and link previews

Titles, descriptions, structured data, `sitemap.xml`, `robots.txt` and `llms.txt` help search engines and AI tools. Guest, staff and admin pages are kept out of search.

## Security and operations

### P-12 Security

- 60 taps a minute per guest phone and 600 per network. Above that: "Too many taps. Please wait a minute."
- Requests from other websites are refused, security headers are set, and cookies are Secure on HTTPS.
- Behind a proxy such as Render or Cloudflare, set `TRUST_PROXY=1`. Without it all guests look like one address.

### P-06 Online services

PostgreSQL (Supabase), photo storage (Backblaze B2 or any S3 store) and optional Redis (Upstash). All have free plans.

### P-07 Deploy

Docker on an Oracle Cloud server, updated with `make deploy` (see the [README](../../README.md#deploying-on-the-oracle-cloud-server)), one instance, health check at `/healthz`. Database migrations run at startup. Back up before a deploy that adds a migration.

### P-13 Backups and checks

| Command | What it does |
| --- | --- |
| `make test` | Runs all tests |
| `make backup` | Saves the online database to `backups/` |
| `make restore-check` | Restores the newest backup into a throwaway local database and counts the rows |
| `make loadtest` | Simulates a busy evening against a running app |

**Careful:** `.env` can point at the live database. Never run the load test or experiments against it.

### P-08 Demo mode

`DEMO=1` creates three sample businesses for showing Bosho. Logins and table links are in the [README](../../README.md#start). Use `DEMO=0` for a real restaurant.
