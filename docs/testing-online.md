# Testing the live site (bosho.food)

How to check that Bosho works on bosho.food after a deploy: first that it is up, then that a whole order works from start to end, then the newest features. Use your own test restaurant, never a customer's.

## 1. Is it up?

```sh
curl -s https://bosho.food/healthz
```

`ok` means the app and the database are working. Anything else, or no answer within a minute, means something is wrong: look at Render → **Logs**.

Check that the public pages answer, and how fast:

```sh
for p in healthz "" bn login signup robots.txt sitemap.xml llms.txt static/img/og.png admin/login; do
  curl -s -o /dev/null --max-time 70 -w "/$p  %{http_code}  %{time_total}s\n" "https://bosho.food/$p"
done
```

Every line should say `200`. The first one can take 20 to 50 seconds if the free Render server was asleep; after that, each should take under a second.

**Keep watching automatically:** an UptimeRobot HTTP(s) monitor on `https://bosho.food/healthz`, every 10 minutes, with email alerts. It also keeps the free server awake.

## 2. Did the new deploy go live?

- Render → **Events**: the newest deploy shows the latest commit's message and "Deploy live".
- Render → **Logs**: a new database migration prints `applied migration <file>.sql` once, on the first start with the new code.
- Open bosho.food in a private window and press Ctrl+Shift+R, so you don't see an old copy.

## 3. A full order with a test restaurant (about 15 minutes)

You need two devices, for example a phone and a laptop.

### Set up (laptop)

1. Sign up at `https://bosho.food/signup` with a test phone number and a name like "Test Kitchen".
2. **Menu:** add a category and 2 or 3 dishes. Give one dish a photo (checks photo upload).
3. **Tables & QR:** add a table and open its QR card.
4. **Staff:** add a kitchen login.
5. Open the **Kitchen** screen and leave it open.

### Order as a guest (phone)

6. Scan the table's QR with the phone camera. The menu should open in Bangla.
7. Add a dish, open the cart and place the order.

### Kitchen and counter (laptop)

8. The order appears on the kitchen screen within a few seconds, with a sound, without reloading (checks live updates).
9. Tap **Accept**, then **Ready**. The phone's order status changes by itself.
10. On the phone, ask for the bill.
11. On **Counter**, mark the bill paid. The phone shows the receipt.
12. **Dashboard** and **Reports** show today's sale.

If every step works, the core of Bosho works online: signup, menu, photos, QR, ordering, kitchen screen, live updates, billing and reports.

## 4. The newest features

### Plans

- The test restaurant's **Menu** page shows "Free plan · N of 100 dishes".

### Admin panel

1. Log in at `https://bosho.food/admin` (email, password, then the 6-digit code from the email).
2. Open Test Kitchen: its order, sale and staff are listed.
3. Set it to **Pro**; its Menu page now says "Unlimited dishes".
4. Set it back to **Free**.

### Email

- On `https://bosho.food/forgot`, request a password reset for the test owner's email. The email arrives within a minute.

### Search and link previews

```sh
curl -s https://bosho.food/ | grep -oE "<title>[^<]*</title>|og:image\" content=\"[^\"]*|fb:app_id\" content=\"[0-9]*"
curl -s https://bosho.food/sitemap.xml | grep "<loc>"
curl -sI https://bosho.food/login | grep -i x-robots-tag
```

- The title is "Bosho – QR Menu & Table Ordering for Restaurants in Bangladesh", and the `og:image` address starts with `https://bosho.food/`.
- The sitemap lists 16 addresses: the four home pages, the four blog indexes and the eight articles (another address means `BASE_URL` on Render is wrong).
- `/login` shows `x-robots-tag: noindex, nofollow`.
- Facebook Sharing Debugger (https://developers.facebook.com/tools/debug/): paste `https://bosho.food`, click **Scrape Again**; the preview shows the red Bosho picture and title.

## 5. When a step fails

1. Note which step failed and the time.
2. Look at Render → **Logs** around that time.
3. Keep Test Kitchen, so the same check can be repeated after every big deploy.
