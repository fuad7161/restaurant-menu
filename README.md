# Bosho (বসো)

QR table ordering for restaurants. A guest scans the QR on the table, orders from the phone browser, watches the order status, asks for the bill, and leaves a review.

Go + htmx. Data, photos and Redis are free online services, so only the app runs locally (or in Docker).

How to use every feature: [docs/features](docs/features/README.md).

## Start

1. Create the online services (all have free plans):
   - **PostgreSQL**: [Supabase](https://supabase.com) -> New project -> **Connect** -> copy the **Session pooler** string and fill in the password.
   - **Photos**: [Backblaze B2](https://www.backblaze.com/sign-up/cloud-storage) (10 GB free, no card) -> **Buckets** -> **Create a Bucket** (unique name, **Private**) and note its **Endpoint**, for example `s3.us-east-005.backblazeb2.com`. Then **Application Keys** -> **Add a New Application Key** with **Read and Write** on that bucket. Copy the **keyID** and **applicationKey** (shown only once).
   - **Redis**: [Upstash](https://upstash.com) -> create database -> copy the `rediss://` URL. Optional: it lets the screens that refresh themselves skip the database when nothing changed (see `internal/cache`).
2. Fill in `.env`:

```sh
cp .env.example .env        # then paste the URLs and keys
make run                    # run with Go on this machine
# or: make up               # run in Docker
```

Open http://localhost:8081. With `DEMO=1` in `.env`, three sample businesses are created the first time, to show clients. Every password is `demo1234`:

| Sample | Owner login (phone) | Guest link for table 1 |
| --- | --- | --- |
| Demo Kitchen (restaurant, two branches; the owner starts in "All branches") | `01700000000` | http://localhost:8081/t/demo-table-1 (Dhanmondi), http://localhost:8081/t/demo-gulshan-1 (Gulshan) |
| Demo Café (coffee shop) | `01700000010` | http://localhost:8081/t/demo-cafe-1 |
| Demo Burger House (fast food) | `01700000020` | http://localhost:8081/t/demo-fastfood-1 |

Gulshan's cashier logs in with `01700000004`. Tables 1 to 4 exist in each shop. The dishes get photos (public domain, see `internal/server/demophotos/CREDITS.md`): they are uploaded to the photo store in the background at start, and again at the next start if the store could not be reached.

Set `DEMO=0` and use `/signup` for a real restaurant.

`make run` and `make up` find the laptop's Wi-Fi IP on every start and put it into the QR codes, as long as `BASE_URL` is empty in `.env`, so phones on the same Wi-Fi can scan them.

Tables are created by the migrations on the first start. Any S3-compatible store works for photos (Cloudflare R2, AWS S3, a self-hosted MinIO); only the `S3_*` settings change.

### Deploying on the Oracle Cloud server

The server holds a clone of this repo with its own `.env` and runs it with Docker Compose. On your laptop, create `~/.config/bosho/deploy.env` once:

```sh
DEPLOY_HOST=ubuntu@SERVER_IP                # opc@... on Oracle Linux
DEPLOY_DIR=/home/ubuntu/bosho               # the clone on the server
DEPLOY_KEY=$HOME/.ssh/oracle.key            # optional: the SSH private key file
DEPLOY_URL=https://bosho.food               # optional: checked at the end
#DEPLOY_SUDO=1                              # when docker needs sudo there
```

Then commit, push and run `make deploy`. It lists the new commits and migrations and asks before it changes anything, builds the image on your laptop, sends it over SSH, restarts, and waits for the health check. If the new version is not healthy, the old one is brought back.

Don't build on the server (`docker compose up --build`): it has 1 GB of memory, and compiling Go there takes the better part of an hour or never ends.

- **Back up first** (`make backup`) before a deploy that adds a migration.
- **One instance.** Live updates, rate limits and the login lock live in the app's memory, so a second instance would not see the first one's updates.
- **`BASE_URL=https://bosho.food`** in the server's `.env`, so QR codes carry the right address.
- **`TRUST_PROXY=1`** there when a reverse proxy or Cloudflare sits in front: without it every guest seems to come from the proxy and shares one rate limit. Behind Cloudflare the guest's address comes from `CF-Connecting-IP`, believed only on connections from Cloudflare's own addresses.

On a restart the app stops taking new requests and finishes the ones in flight (up to 10 seconds) before it exits.

## Settings

`make run`, `make up` and Compose read `.env` (see `.env.example`). The app itself reads these variables:

| Variable | Default | Meaning |
| --- | --- | --- |
| `ADDR` | `:8081` | Listen address |
| `BASE_URL` | request host | Public address printed into QR codes and used in the sitemap, canonical links and link previews, for example `https://bosho.food`. Set it in production so search engines always see `https://bosho.food` |
| `DATABASE_URL` | required | PostgreSQL connection string (Supabase session pooler, `sslmode=require`) |
| `S3_ENDPOINT` | required | S3-compatible host, for example `s3.us-east-005.backblazeb2.com` |
| `S3_ACCESS_KEY`, `S3_SECRET_KEY` | required | Object storage credentials |
| `S3_BUCKET` | `bosho-photos` | Bucket for photos; create it yourself on B2 (a bucket-limited key cannot create one) |
| `S3_REGION` | empty | Region from the B2 endpoint, for example `us-east-005` |
| `S3_USE_SSL` | on | `0` only for a plain-HTTP store such as a local MinIO |
| `REDIS_URL` | empty | Upstash `rediss://` URL. Optional; without it every refresh queries PostgreSQL |
| `DEMO` | off | `1` seeds the sample restaurant (two branches), coffee shop and fast food shop, with dish photos |
| `BREVO_API_KEY` | empty | Brevo API key for owner emails. Sends over HTTPS, so it works on Render's free plan, which blocks SMTP. The `EMAIL_FROM` address must be a sender verified in Brevo (a Gmail address is fine) |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD` | empty, `587` | SMTP server for owner emails (confirm email, forgot password). Gmail: `smtp.gmail.com`, your Gmail address, and an [app password](https://myaccount.google.com/apppasswords) (needs 2-Step Verification) |
| `RESEND_API_KEY` | empty | Resend instead of SMTP, once you have your own domain. With neither set, emails are printed in the log |
| `EMAIL_FROM` | `Bosho <SMTP_USER>` | Sender name and address. With Gmail it must be your Gmail address |
| `EMAIL_VERIFY` | off | `1`: guests can't order until the owner confirms their email; owners can still set up. The platform admin can override it per business at `/admin` (`global`, `required`, `off`). Off: no confirmation link is sent and the per-restaurant override is ignored |
| `PASSWORD_KEY` | stored in the database | 32 bytes in base64 (`openssl rand -base64 32`); encrypts the staff passwords the owner can look up. Don't change it once set |
| `FACEBOOK_APP_ID` | empty | Facebook App ID, added to the home page's link-preview tags as `fb:app_id` (removes the Sharing Debugger's warning and turns on Facebook's link statistics). From developers.facebook.com -> **My Apps** -> the app -> **App settings** -> **Basic** |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | empty | Sign in and sign up with Google for owners ("Continue with Google" on the login and forgot-password pages, "Sign up with Google" on signup). A Google account whose email is an owner's confirmed account email logs in; any other goes to signup with the name and confirmed email filled in. Without both, the buttons are hidden. From [Google Cloud Console](https://console.cloud.google.com/apis/credentials) -> **Create credentials** -> **OAuth client ID** -> **Web application**, with the redirect URI `<BASE_URL>/auth/google/callback` (for example `https://bosho.food/auth/google/callback`; `http://localhost:8081/auth/google/callback` for local testing). Google refuses plain-HTTP LAN addresses such as `http://192.168.x.x` |
| `TRUST_PROXY` | off | `1` when a reverse proxy (Cloudflare, Render, nginx) sits in front: guest addresses are then read from `X-Forwarded-For` (and, on connections from Cloudflare's addresses, `CF-Connecting-IP`). Needed for **Ordering network** and per-guest rate limits; leave off otherwise, or anyone could fake their address |
| `COUNTRY_OVERRIDE` | empty | A two-letter country code (`BD`, `IN`, `SA`, `US`) every visitor counts as from, to test the language menu locally. Empty: the country comes from Cloudflare's `CF-IPCountry` header when `TRUST_PROXY=1`, else from the IP database built into the app (DB-IP Lite, `internal/geo`; refresh it monthly with `make geoip`). The country decides the languages the home, blog, login, sign-up and admin pages offer: Bangla in Bangladesh, Hindi in India, Arabic in Arab countries, always with English; English only elsewhere. Guest, staff and owner pages follow the restaurant's country (owner profile) instead |
| `LOG_REQUESTS` | off | `1` logs every request (method, path, status, time) while debugging; see them with `make logs` or `docker logs -f restaurant-menu-app-1`. Off normally: refreshing screens would fill the log. Errors, refused and slow requests are always logged |

## Project layout

```
cmd/bosho/            entry point: load config, connect, start the server and the cleanup job
cmd/loadtest/         busy-evening load test (make loadtest)
scripts/              database backup and restore check
internal/
  config/             settings from environment variables
  database/           PostgreSQL connection, query helpers, migration runner
    migrations/       SQL files, applied in name order at startup
  storage/            photo upload (dish photos resized to two sizes) and serving through S3 (Backblaze B2)
  cache/              Redis change counter that lets unchanged screens skip the database
  money/              taka and poisha parsing, formatting, percentages
  mail/               sending emails through Brevo, SMTP (Gmail) or Resend, or into the log when none is set
  i18n/               the language registry, the texts in English, Bangla, Hindi and Arabic, and the languages each country is offered
  geo/                IP address to country, from the built-in DB-IP Lite database (IP Geolocation by DB-IP, https://db-ip.com, CC BY 4.0)
  server/             HTTP handlers
    server.go           app wiring, routes, rendering
    middleware.go       request ids and logging, crash recovery, security headers, cross-site check, rate limits, time limit
    maintenance.go      background cleanup every 10 minutes
    live.go             live updates: one Server-Sent Events stream per screen at /events, per table and branch
    audit.go            activity log
    reports.go          reports, closing report, CSV export
    models.go           shared types
    queries.go          shared queries: menu, orders, bill, ready-time estimate
    guest.go            scanning, groups, joining a table
    guest_cart.go       shared cart and placing an order
    guest_orders.go     order status, changes, bill, review
    auth.go             staff login, signup, sessions
    perm.go             what each role may do, checked on every route
    email.go            owner email: confirmation link, forgot password
    secret.go           encryption of the staff passwords the owner can look up
    kitchen.go          kitchen board, order and item actions, sold-out list
    counter.go          open bills, mark paid, close
    payments.go         the restaurant's bKash, Nagad and Bangla QR accounts, and the payments guests report
    waiter.go           ordering on behalf of guests
    owner_*.go          dashboard, menu, tables and QR, staff, settings, profile, branches
    admin.go            platform admin panel (/admin): login with an emailed code, businesses, branch limit
    admin_detail.go     admin's business page (numbers, people, activity, menus) and plan changes
    outreach.go         admin outreach: restaurants to contact on WhatsApp, messages, picture, CSV
    plans.go            plans (Free, Pro, Business) and their dish and branch limits
    seo.go              home page text in English and Bangla, robots.txt, sitemap.xml, llms.txt, structured data
    demo.go             sample data (demophotos/: the sample dishes' photos)
web/
  templates/          HTML pages and htmx fragments
  blog/               blog articles, one HTML file per article and language (en/, bn/, hi/, ar/)
  static/             CSS, htmx, app.js (live updates, polling fallback, alerts, dialogs, dish sheet), fonts, icons, staff app manifest;
                      home.css and home.js for the home page, with GSAP and Lenis in vendor/ (loaded only there)
Dockerfile, docker-compose.yml, Makefile, .env.example
```

Handlers keep their SQL next to the code that uses it; queries shared by several screens are in `queries.go`.

## Development

| Command | Does |
| --- | --- |
| `make run` | Run the app with Go against the online services |
| `make up` / `make down` | Start or stop the app in Docker |
| `make logs` | Follow the app log |
| `make test` | `go vet` and tests. Set `TEST_DATABASE_URL` (any PostgreSQL; the tests use a throwaway schema) to also run the order and money tests; CI does |
| `make psql` | Open a shell on the online database (needs `psql`) |
| `make backup` | Save the online database to `backups/` and check the file (uses Docker when `pg_dump` is older than 17). Run it nightly |
| `make restore-check` | Restore the newest backup into a throwaway local PostgreSQL in Docker and count the rows |
| `make deploy` | Put the newest pushed commit on the live server; asks first |
| `make loadtest` | Simulate a busy evening against a running app (`URL=...`); places real orders, so only on test data |
| `make create-admin EMAIL=you@example.com` | Add a platform admin for `/admin`, or set a new password for one (asks for it, or reads `ADMIN_PASSWORD`; 12 or more characters) |

To change the schema, add a new file such as `internal/database/migrations/0002_add_tips.sql`. It runs once at the next start. Never edit a migration that has already run. If it creates a table, also run `ALTER TABLE ... ENABLE ROW LEVEL SECURITY` on it, or Supabase's public API exposes the table.

Queries are written with `?` placeholders; `internal/database` rewrites them to PostgreSQL's `$1` form.

## Screens

| Who | Where | What |
| --- | --- | --- |
| Anyone | `/`, `/bn`, `/hi`, `/ar` | Home page in English, Bangla, Hindi and Arabic, linked to each other: how it works, features, plans, questions owners ask, refer & earn, contact. With `robots.txt`, `sitemap.xml`, `llms.txt`, link previews and structured data for search (`internal/server/seo.go`); every other page is sent with `X-Robots-Tag: noindex` |
| Anyone | `/blog`, `/bn/blog`, `/hi/blog`, `/ar/blog`, `/blog/<slug>` | Blog for restaurant owners in English, Bangla, Hindi and Arabic: article list and articles, each linked to its versions in the other languages, all in the sitemap and `llms.txt`. Articles are files in `web/blog/<lang>/<slug>.html`, listed in `internal/server/blog.go` |
| Guest | `/t/<token>` (from the QR) | Menu with search, tags and a recommended row; dish sheet with options, quantity and live total; shared cart with full total and suggestions; order status with progress and a ready alert; bill, paying by bKash or Nagad to the restaurant's own account, call waiter, receipt, review. English (default), Bangla, Hindi and Arabic (right to left), from a language menu in the header. |
| Kitchen / waiter | `/staff/kitchen` | New, Cooking, Ready columns with amber and red waiting times; kitchen accepts with a ready time, rejects and marks ready; waiter marks served and answers calls; each can undo their own tap; change requests, sound alert, keeps the screen on |
| Waiter | `/staff/tables` | Order on behalf of guests who do not scan |
| Kitchen / waiter | `/staff/stock` | Mark dishes sold out |
| Cashier | `/staff/counter`, `/owner/closing` | Open bills, confirm payments guests sent from their phone, mark paid, printed bill and receipt with BIN and the branch's invoice number (GUL-0042), closing report (the owner or a manager also gives discounts with a reason, removes items with a reason and closes without payment) |
| Manager | `/owner` | Runs one branch like the owner, except VAT and service charge, branding, other branches, and managers or the owner |
| Owner | `/owner` | Sales today, best sellers, reviews, menu (descriptions, tags, featured, option groups), tables and printable QR cards, staff (manager, kitchen, waiter, cashier; the owner sets and can look up their passwords, and moves people between branches), settings (charges, hours, orders only in hours, ticket colours), payment accounts (bKash, Nagad, Bangla QR), reports with CSV export, closing report, activity log (by day, filtered by date) |
| Owner | `/owner/branches`, `/owner/business` | Branches: add (copying menu, settings and branding as ticked), edit, close for now, archive, bring back; the sidebar switcher with "All branches" for combined dashboard, reports, closing report and activity log; the business's name and branding, which a branch can override |
| Platform admin | `/admin` | Separate login with email, password and an emailed 6-digit code; every business with its plan, owner, dishes and branches, filtered by plan; each business's numbers, branches, people, activity and read-only menus; plan (with paid-until day), branch limit and email confirmation per business, with an admin log; Outreach: restaurants to contact on WhatsApp, with the message typed and the picture to send, statuses, follow-ups and CSV import and export |
| Any staff | `/staff/account` | Log out on all devices; the owner also sets their own name and changes their own password and email here |
| Owner | `/forgot`, `/reset`, `/verify-email` | Forgot password by email link, and email confirmation |

## Rules built in

- The bill belongs to a group, not a table. A second scan on a busy table chooses "join" (needs an Allow tap from the group) or "separate order" (Group B with its own bill).
- Each guest order waits for a staff Accept by default (Settings can turn this off). Orders entered by a waiter skip the wait.
- A guest can change or cancel an item freely until the kitchen accepts. After that it is a request the staff approve or decline. After serving, only staff can remove it, with a recorded reason.
- Prices, VAT and service charge are always computed on the server. Money is stored in poisha.
- A business groups its branches, and every query is filtered by branch (or by business in the owner's "All branches" views), so one installation serves many restaurants. A branch's menu is copied when it is created and separate after that; each branch counts its own invoice numbers.
- A dish with options is added from its sheet only; required option groups must be chosen, and the server checks the rules and prices again.
- Languages follow the country. Pages after login, and login and sign-up, offer English (the default) plus the country's language: Bangla in Bangladesh, Hindi in India, Arabic in the 19 Arab countries (laid out right to left); anywhere else English only, with no language menu. A guest menu and the staff and owner pages follow the restaurant's country, set in the owner's profile (Bangladesh by default). The home page and blog offer all four languages to everyone; the login, sign-up and admin pages follow the visitor's country (`CF-IPCountry` with `TRUST_PROXY=1`, else the bundled DB-IP Lite database). The choice is kept in one cookie, but only among the languages offered. Dish and category names are kept per language (`menu_item_texts`, `menu_category_texts`); a missing one shows the English name.
- A discount (percent or taka, with a reason, by the owner or a manager) comes off the subtotal before service charge and VAT. Each paid bill gets the branch's next invoice number.
- Paying from the phone goes straight to the restaurant's merchant account. The guest's transaction ID is only a claim: the bill is paid when staff confirm it, for exactly the bill's total, and an ID counts once per restaurant (`internal/server/payments.go`). Only the owner changes the accounts.
- Money and access changes are recorded in the activity log: price changes, removed items, discounts, payments, groups closed without payment, staff and password changes.
- Each role does only its own tasks, and the server checks it on every request (`internal/server/perm.go`). One owner per business: nobody can add, remove or reset another owner. A manager runs one branch and can't touch managers, the owner, VAT or service charge.
- Plans (`internal/server/plans.go`): Free allows 100 dishes and 1 branch, Pro unlimited dishes and 10 branches, Business unlimited dishes and branches. New restaurants start on Free; the platform admin sets the plan by hand with an optional last paid day, after which the Free limits apply again. Dishes count across branches that are not archived. Limits only stop adding (a dish, a menu copy, bringing back a branch), checked with the business locked; nothing is removed.
- A business may have as many branches (not archived) as the platform admin allows; changing the plan sets it to the plan's. An archived branch's QR codes and staff logins stop working; its data stays.
- Login locks for 15 minutes after 5 wrong passwords; guest phones are limited to 60 taps a minute; posts from other websites are refused.
- Kitchen, counter and guest screens update live over Server-Sent Events (`internal/server/live.go`): a guest's change reaches their table and their branch's staff, a staff change the whole branch, and a refused request no one. Screens check once a minute as a backup, which also keeps a free Render server awake while a screen is open. Without the live connection they check every 3 to 4 seconds.
- Every write is checked; multi-step changes (paying, closing, removing items) run in one transaction. A background job tidies idle groups, old carts and calls every 10 minutes.

## Not built yet

Automatic online payment (a gateway), currencies other than taka, split bill, tips, kitchen ticket printing, subscription billing, one person working at several branches, a shared menu across branches, the rest of the admin panel (other limits, feature switches, log in as owner), allergen information, dark mode, kiosk mode for table tablets, built-in HTTPS (Render provides it; elsewhere put a reverse proxy such as Caddy in front). See `docs/missing-features.md` for the full list and status.

## Contact

- Phone and WhatsApp: +8801833885484 ([wa.me/8801833885484](https://wa.me/8801833885484))
- Email: support@bosho.food
- Facebook: [facebook.com/bosho.food](https://www.facebook.com/bosho.food)

The app shows these on the home page, under the login, sign-up and forgot-password forms, and on the staff account page. They are set in `internal/server/contact.go`.

The home page also has a **Refer & earn** offer: anyone who emails a restaurant gets ৳500 once its setup is complete (one reward per restaurant, to the first to refer it). It is paid by hand; the app does not track referrals.
