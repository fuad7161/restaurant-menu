# Bosho (বসো): Complete Feature Guide

QR table ordering for restaurants. A guest scans the QR code on the table, orders from their phone's browser, follows the order while it cooks, asks for the bill and leaves a review. No app to install, no signup for guests.

For how to use each feature, one section per feature, see [docs/features](features/README.md).

This guide lists everything Bosho does, role by role, and then walks through each workflow from start to end. Written against commit `7bf13f4` (2027-01-01), plus paying to the restaurant's own accounts.

---

## Roles at a glance

| Role | Where they work | Starts on | Main job |
| --- | --- | --- | --- |
| **Guest** | Their own phone, after scanning the table QR | Menu | Order, track food, call staff, ask for the bill, review |
| **Kitchen** | Tablet in the kitchen | Kitchen board | Accept or reject orders, cook, mark ready, mark dishes sold out |
| **Waiter** | Phone or tablet on the floor | Take order | Order for guests who don't scan, serve food, answer calls |
| **Cashier** | Counter tablet or computer | Counter | Take payment, print bills, closing report |
| **Manager** | Any device | Dashboard | Runs one branch: everything above, plus discounts, menu, tables, staff, settings, reports |
| **Owner** | Any device | Dashboard ("All branches" when there are several) | Everything, in every branch of the business, plus branches, VAT and service charge, branding |
| **Platform admin** | `/admin`, a separate login | Business list | Sets each business's plan, branch limit and email verification; sees each business's numbers, people, activity and menus; keeps the list of restaurants to contact on WhatsApp (Outreach) |

Each role sees only the screens it may use, and the server checks the role on every action, so hiding a button is never the only protection. Everyone except the owner and the platform admin works in exactly one branch, and every staff screen shows that branch's name.

---

## 1. Guest

### Getting in
- Scan the table QR and the restaurant's menu opens, already knowing the table.
- The restaurant's own branding on every screen: logo, brand colour, tagline, address, phone. In a business with several branches the header reads "Kacchi Ghar · Gulshan", with that branch's address and phone.
- A branch the owner has closed for now shows "Temporarily closed" and takes no orders. The QR code of an archived branch, a switched-off table or a renewed code shows a page, in the guest's language, saying the code is no longer in use and to ask the staff.
- English (the default) and the language of the restaurant's country: Bangla in Bangladesh, Hindi in India, Arabic in Arab countries (read right to left). Picked from the language button at the top and switchable at any time. A restaurant in any other country is English only, with no language button.
- Dish names show in the guest's language when the owner typed one, otherwise in English.
- Opening hours are shown, with a "last orders at …" notice in the last 30 minutes before.
- A privacy note: only the name the guest types is kept. No phone number, no account.
- If the restaurant allows ordering only on its Wi-Fi, a guest outside it is asked to connect first.

### Sharing a table
- The first guest at a table starts a group. Everyone in the group shares one cart and one bill.
- A newcomer at a busy table chooses:
  - **Join**: someone already in the group must tap **Allow**.
  - **Separate order**: a new group (Group B) with its own bill.

### Menu
- Dishes by category, with photos, short descriptions, prices in taka and tags (Popular, Chef's pick, New, Vegetarian, spice level).
- A "Recommended" row of the owner's featured dishes.
- Search in any of the menu's languages, and a category bar that follows the scroll.
- Sold-out dishes are greyed out.
- Each dish card has its own Add button in the restaurant's colour; it fills and shows "Added" once the dish is in the cart. The cart button in the bottom bar shows the number of items and the total.
- A line says which charges (VAT, service charge) are added on top.
- Tapping a dish opens a sheet with a big photo, the full description, options with their rules ("Size: required, choose 1", "up to 3"), a note, quantity and a live total.

### Cart and ordering
- One shared cart. Every item shows who added it.
- A warning if someone already added the same dish ("Rafi already added 1 biryani. Add another?").
- Notes per item ("less spicy"), quantity changes, and **Undo** after removing an item.
- "Goes well with" suggestions under the cart.
- A confirmation that lists the items and the estimated total with VAT and service charge, then "Order sent".
- Order again later: each new round is added to the same bill.

### After ordering
- Live status: Received → Cooking → Ready → Served, with an estimated ready time and a progress bar.
- When the food is ready, the phone vibrates, beeps if it can and shows "Ready" in the tab title.
- Change or cancel an item freely until the kitchen accepts it. After that, the guest sends a request and staff approve or decline it.
- Call a waiter, or ask for water or tissue. The button shows when it was called and when staff answered.

### Bill, payment and review
- Ask for the bill: itemised, with any discount, VAT and service charge. Can be withdrawn to keep ordering.
- Pay from the phone by bKash or Nagad, when the restaurant offers it: copy the merchant number and amount, pay in the app, send the transaction ID. Staff check it before the bill is marked paid.
- After the cashier marks it paid, the guest sees a receipt to print or save as a PDF. It shows the branch's VAT number (BIN), the invoice number (with the branch's code, such as GUL-0042), items, discount, charges, total, payment method and time.
- Review: 1 to 5 stars for the visit with a comment, plus optional stars for each dish. Guests who give 4 or 5 stars are offered the restaurant's Google review page.

---

## 2. Kitchen

- **Kitchen board** with New, Cooking and Ready columns. New orders and changes appear on it within a moment, with large text and buttons.
- Each ticket shows how long it has been waiting, and turns amber, then red, after the times set by the owner.
- **Accept** an order with a ready time, or **Reject** it with a reason.
- **Mark ready**, with **Undo** for one minute.
- Approve or decline guests' change requests on accepted items.
- A sound alert for new orders and change requests. It repeats every 15 seconds until the order is accepted.
- **Sold out**: switch a dish off or back on, and guests see the change at once.
- Keeps the tablet screen awake, and can be installed on the home screen like an app.
- English or the restaurant country's language (Bangla, Hindi or Arabic, which reads right to left), picked from the language dropdown at the bottom of the sidebar.

---

## 3. Waiter

- **Take order**: open a table and order for guests who don't scan, from the same menu. These orders go straight to the kitchen without waiting for Accept.
- Sees the kitchen board: **Mark served**, with **Undo** for one minute.
- Answers guest calls (waiter, water, tissue) and marks them done.
- Approves or declines change requests.
- Marks dishes sold out.
- Can view a bill and print it.
- English or the restaurant country's language (Bangla, Hindi or Arabic, which reads right to left), picked from the language dropdown at the bottom of the sidebar.

---

## 4. Cashier

- **Counter**: every open bill as a card. Bills where guests asked to pay come first, with a sound alert.
- **Bill detail**: every order and item, subtotal, discount, service charge, VAT and total.
- **Take payment**: mark paid by cash, bKash, Nagad, Bangla QR or card. The method is recorded; no money moves through Bosho. Tapping twice records only one payment. The amount recorded is the total shown on the button: if the bill changed since the page was opened (a new order, a removed item, a discount), nothing is recorded and the page shows the new total to check first.
- **Check a guest's payment**: when a guest sends a bKash or Nagad transaction ID, the bill moves to the top with a sound. Find it in the merchant account, then tap **Money received, mark as paid** or **Not received**.
- **Payment QR**: the restaurant's own QR shows on the bill page and the printed bill for guests to scan.
- **A paid bill is final**: once a bill is paid or closed, the kitchen can't reject its orders, and nobody can remove its items or approve a guest's change.
- **Print bill**: for a receipt printer or A4. Before payment it prints the table's bill; after payment, the receipt with the BIN and invoice number.
- Each paid bill gets the branch's next invoice number (1, 2, 3 …), printed with the branch's code when it has one ("GUL-0042").
- Discounts are given by the owner or a manager, not the cashier.
- **Closing report** for any day.
- English or the restaurant country's language (Bangla, Hindi or Arabic, which reads right to left), picked from the language dropdown at the bottom of the sidebar.

---

## 5. Manager

A manager runs one branch. They can do everything the owner does in that branch (section 6), except:
- No branch switcher, no "All branches" views, no Branches page, no Business profile.
- They can't change VAT or service charge (Settings shows them, read only).
- They can't open Payment accounts.
- They can't change the logo, colour or tagline; on Profile they edit the branch's address, phone, BIN and Google review link.
- On Staff they add, remove and set passwords for kitchen, waiter and cashier only, never for a manager or the owner, and they don't see those passwords.
- The activity log, reports and closing report show their branch only.

On a bill, a manager can give a **discount** (a percent or a taka amount with a required reason; it comes off the subtotal before service charge and VAT, can be changed or removed until the bill is paid, and is recorded in the activity log), remove an item, and close a bill without payment.

---

## 6. Owner

The owner can do everything the other roles can, in every branch of the business, plus the following.

Every owner page follows the language picked at the bottom of the sidebar: English or the restaurant country's language, like the service screens. Arabic pages read right to left.

### Branches
- **Branches page**: every branch with its status, today's sales, tables and staff, and the plan line: the plan, dishes used and how many branches it allows.
- **Plans**: Free (up to 100 dishes, 1 branch), Pro (unlimited dishes, 10 branches) and Business (unlimited dishes and branches). Every new restaurant starts on Free. To move up, the owner pays Bosho and the platform admin changes the plan; a paid plan can have a last paid day, after which the Free limits apply again until it is renewed. Dishes are counted across all branches that are not archived. A limit only stops adding: nothing already on the menu is removed. The home page's **Plans** section shows the three side by side for anyone thinking of signing up: "Start free" opens signup, and "Ask us about Pro" or "Business" opens WhatsApp to Bosho. No prices are shown.
- **Add a branch**: name, invoice code (up to 6 letters, such as GUL), address, phone. Optionally copy from another branch, with tick boxes: the menu (categories, dishes, prices, photos, options), the settings (VAT, service charge, hours, ticket colours, accept rule), and the logo, colour and tagline. Tables and staff are never copied. After the copy each branch's menu is its own.
- **Edit** a branch's name, code, address and phone.
- **Close for now**: guests see "Temporarily closed"; staff can still log in.
- **Archive**: the branch is hidden, its QR codes and staff logins stop working, and its sales stay in the reports. Refused while it has open bills, and for the last branch in use. **Bring back** an archived branch at any time (if the limit allows).
- **Branch switcher** at the top of the sidebar: "All branches" or any branch. A new login starts in "All branches". The kitchen board, counter, menu, tables, staff, settings and profile work on one branch, so in "All branches" they first ask which branch.
- **Move a staff member** to another branch from the Staff page; they are logged out and work in the new branch from their next login.

### Dashboard

### Dashboard
- Today: sales, bills paid, open bills, average rating.
- In "All branches": today's sales, bills, open bills and rating of each branch side by side, with the totals; tap a branch to open it.
- Today's takings by payment method, to check against the cash drawer.
- Best sellers of the last 30 days, and the latest reviews.
- A get-started checklist for a new restaurant: profile, menu, tables, VAT, kitchen screen.

### Menu
- Categories, and dishes named in English and in the restaurant country's language (a field for each), with descriptions, price, photo, preparation time, tags and "featured".
- Photos are resized for phones automatically.
- Options with extra prices, optionally in groups with rules: required (choose 1), up to N, or any.
- The top of the page shows the plan and how many dishes are used, with a bar that turns amber near the limit. When the menu is full, "Add a dish" is replaced by a note with WhatsApp and call buttons to reach Bosho; deleting a dish makes room again. The manager sees the same.

### Tables and QR codes
- Add tables, or switch one off (it is hidden from guests).
- Branded QR codes with the restaurant's logo or initial in the middle.
- Print QR cards for all tables or for one. They say "Scan to order" in the restaurant country's language with English under it (Bangla in Bangladesh, Hindi in India, Arabic in Arab countries), or in English alone elsewhere.
- Renew a table's QR code, so old photos of it stop working.

### Staff
- Add manager, kitchen, waiter and cashier accounts in the branch being worked on.
- Set each staff member's password, look it up again later (it is stored encrypted), or change it, which logs that person out everywhere.
- One owner per business.

### Profile
- The business's country (Bangladesh by default). It decides the languages: Bangla in Bangladesh, Hindi in India, Arabic in Arab countries, English only elsewhere. English is always there. It also sets the time zone: opening hours, "today" on the dashboard and closing report, the busiest hours, receipts and exports follow the restaurant's local time ("Other" uses Bangladesh time).
- Logo, brand colour (12 ready colours, all easy to read, or your own if it is dark enough), tagline, and with one branch the restaurant name.
- For each branch: address, phone, VAT registration number (BIN) for bills and receipts, and Google review link.
- The logo also shows, in a circle, as the browser-tab icon on the staff and guest pages. Without a logo the tab shows Bosho's red ব.
- With several branches, the **Business profile** holds the name, logo, colour and tagline of every branch, and a branch's Profile can use the business's branding or its own.

### Settings
Each branch has its own settings.
- VAT % and service charge % (owner only).
- **Payment accounts** (owner only): bKash, Nagad and Bangla QR, each on or off, with the merchant number, a QR picture and where to show them (guest's phone, bill).
- Open or closed for orders.
- Staff must accept each guest order (on by default, which stops fake orders).
- Opening hours shown to guests, and an option to take guest orders only during those hours.
- The minutes after which kitchen tickets turn amber and red.
- **Ordering network**: guests can order only on the restaurant's Wi-Fi. One tap allows the current network.

### Reports and records
- Reports for the last 7, 30 or 90 days: sales and bills per day, average bill, sales per dish (from paid bills, before bill discounts), orders per hour.
- CSV downloads for any dates: orders, payments (with invoice number, discount and transaction ID) and reviews. They open in Excel with Bangla intact.
- **Closing report**: money by payment method, bills paid, discounts, items removed by staff, rejected orders, groups closed without payment, bills still open. Printable.
- **Activity log**: price changes, deleted dishes, items removed from bills, discounts, payments, bills closed without payment, rejected orders, changes to staff, passwords and charges, and branches added, closed or archived. Grouped by day with the time of each entry and a coloured label (green for payments, red for things taken away or refused, amber for discounts and price or charge changes). Pick Today, Last 7 days, Last 30 days or All time, or any From and To day; the page says how many entries the period has.
- In "All branches", the reports, closing report and activity log cover every branch: sales by branch, dishes counted across branches, and a branch column. Every CSV has a branch column.

### Owner and manager actions on a bill
- Give a discount, with a reason.
- Remove an item from a bill, with a recorded reason.
- Close a bill without payment (for example, guests who scanned and left).

---

## 7. Accounts and access (all staff)

- **Sign up** creates a business, its first branch and the owner account. It asks only what the account needs: the restaurant name, a phone number to log in with, an email for password resets and a password. The owner's name starts as "Owner" and is filled in later on My account.
- **The look of the account pages**: login, sign-up, forgot password and new password share one design. On a computer a red Bosho panel with a drawing (a QR stand on a table and a phone with an order sent), "Guests order from the table. Your staff focus on the food." and three short points sits beside the form; on a phone only the form shows, under the logo. Password boxes have a **Show** button.
- **Language**: login, sign-up, the password pages and the platform admin panel are in English, with a small language menu when the visitor's country has its own language (Bangla, Hindi or Arabic). The confirmation and password emails go out in the language the page was in.
- Staff log in with phone number and password. Five wrong passwords lock that number for 15 minutes.
- **Google** (owner), when Bosho has its Google keys set: "Sign up with Google" on the signup page and "Continue with Google" on the login and forgot-password pages. If the Google account's email is the owner's account email and that email is confirmed, they are logged in; if it isn't confirmed yet, they are asked to log in with their phone and confirm it on My account first. Otherwise they land on "Finish setting up" with their name and email filled in from Google, and add only the restaurant name and phone; no password is asked for. The email counts as confirmed. An owner without a password sees "Set a password" on My account (they must set one before changing their email). Staff log in with phone and password only.
- **My account**: log out on all devices. The owner also sets their own name (shown to staff and in the activity log) and changes their own password (the current one is asked) and email there. The owner's own password is changed only here, not on the Staff page.
- **Forgot password** (owner): an emailed link that works once, for 1 hour, and logs out every device. Staff ask their owner instead.
- **Email confirmation** (owner): off by default. When switched on, the owner can set up the restaurant, but guests can't order until the email is confirmed. It counts for every branch of the business.
- Staff of an archived branch can't log in.
- **Help from Bosho**: Bosho's phone and WhatsApp (+8801833885484), email (support@bosho.food) and Facebook page are on the home page (the phone number under the top buttons, Call and WhatsApp buttons in the phone menu and next to the questions, a card for each in "Contact us", and all four in the footer), under the login, sign-up and forgot-password forms, and on My account. The email address is also beside the "menu full" message and in the emails Bosho sends to owners; answering such an email reaches support.
- **Home page in four languages** (anyone): `/` in English, `/bn` in Bangla, `/hi` in Hindi and `/ar` in Arabic. A language dropdown at the top (a globe and the page's language) lists all four languages for every visitor, wherever they are; every version stays open to search engines and links to the others. The blog has the same dropdown. Each walks a visitor through Bosho: a phone showing the guest menu with the kitchen ticket, ready time and payment around it; what Bosho runs on; three before-and-after stories; How it works (one phone changing screen as the guest's four steps scroll past, or cards to swipe on a phone); Features, where visitors can try brand colours on a QR card; four setup steps; Refer & earn; Plans; a "Questions restaurant owners ask" section (cost, apps, devices, bKash and Nagad, VAT, branches, setup time, language); and Contact. The page moves gently as it is scrolled, keeps still for visitors whose device asks for less motion, and has a full-screen menu on phones.
- **Refer & earn** (anyone): the home page (after the setup steps, and linked from the top menu) offers ৳500 to anyone who emails Bosho a restaurant, paid once that restaurant's setup is complete (one reward per restaurant, to the first to refer it). The "Email a referral" button opens an email with the details to fill in: the restaurant's name and area, the owner's name and phone, and the referrer's phone. Bosho pays the reward by hand; the app does not track referrals.

### Platform admin
- A separate login at `/admin`: email, password, then a 6-digit code sent to that email (it expires in 10 minutes; 5 wrong codes mean starting again). Admin sessions last 12 hours. A restaurant login never opens it.
- The first admin is added on the server with `make create-admin EMAIL=you@example.com`.
- **Business list**: every business with its plan, owner, phone, email (confirmed or not), dishes used, branches in use and allowed, orders today and in all, signup date and last activity; search by name, owner, phone or email, and filter by plan: Free, Pro, Business, paid time over, or menu full. The top shows how many businesses are on each plan.
- **Business page**: the owner's details (phone, email, confirmed or not, Google-only login), signup date, last activity and last order; orders today, in 30 days and in all; paid sales today, in 30 days and in all; reviews and average rating; a table of branches with the same numbers per branch and a **Menu** link to each branch's menu (read only); everyone working there with role, branch, phone and email (never passwords); and the newest 50 entries of the business's activity log.
- **Plan**: Free, Pro or Business, an optional "paid until" day and a note for the log (for example the bKash transaction id). Changing the plan also sets the branch limit to the plan's; renewing the same plan keeps a limit raised by hand.
- **Per business also**: the number of branches allowed, or empty for no limit (a lower limit never closes a branch, it only stops new ones), and email confirmation (platform setting, always, or never). Every change is logged with the value before and after.
- **Outreach** (link in the admin header): the restaurants Bosho wants to reach on WhatsApp, kept online so the list is the same on the phone and the laptop.
  - **Add** a restaurant by hand (name, WhatsApp number, area, email, note), or **import** a CSV list; **Download CSV** gives the list back with each one's status.
  - Tabs: **To send**, **Follow-up due** (sent 2 days ago with no news), **Waiting**, **Replied**, **No WhatsApp number** and **All**, with search.
  - **Open chat** opens WhatsApp with the message already typed and the restaurant's name in it. **Copy picture** puts the saved picture on the clipboard to paste in the chat; on a phone, **Share picture** sends it through the share sheet. Then **Mark sent** (or **Mark followed up**); **More** sets replied, client or not interested, edits the details, or deletes.
  - **Messages**: the first message and the follow-up (write `{restaurant}` for the name), the picture, and the admin's own number for **Test message**.
  - A counter shows messages sent today and warns at 20, because many messages a day to new numbers can get a WhatsApp number banned. Nothing is sent by the app: the admin presses send in WhatsApp each time.

---

## 8. Workflows, start to end

### A. A new restaurant gets set up (owner)
1. Owner opens `/signup` and enters the restaurant name, phone, email and password, or taps **Sign up with Google** and adds just the restaurant name and phone (no password). This makes a business with one branch. The owner's name starts as "Owner" (with Google, the Google account's name); they can change it on **My account**.
2. The dashboard opens with a get-started checklist.
3. **Profile**: country (it sets the languages), logo, brand colour, tagline, address, phone, BIN, Google review link.
4. **Settings**: VAT %, service charge %, opening hours, accept rule, ticket colour timings, and optionally payment accounts and Wi-Fi-only ordering.
5. **Menu**: add categories, then dishes with photos, prices, tags and options. Each category has its own **+ Dish** button, and the search box finds a dish by any of its names. Each dish gets a name in English and in the country's language; a guest whose language has no name sees the English one.
6. **Tables**: add tables and print the QR cards; place one card on each table.
7. **Staff**: add manager, kitchen, waiter and cashier accounts and give them their passwords.
8. Open the Kitchen board on the kitchen tablet and turn on its sound.

### B. A guest dines (the main flow)
1. The guest scans the table QR. The menu opens in English; the country's language (Bangla, Hindi or Arabic) is in the language menu at the top.
2. They type their name. If the table already has a group, they choose to join it (the group taps Allow) or to start a separate order.
3. They browse, open dishes, choose options and add to the shared cart.
4. They check the cart and the estimated total, and place the order.
5. **Kitchen** hears the alert and taps **Accept** with a ready time, or **Reject** with a reason.
6. The guest sees "Cooking" and the estimated ready time.
7. **Kitchen** taps **Mark ready**. The guest's phone vibrates and beeps.
8. **Waiter** serves the food and taps **Mark served**.
9. The guest can order more rounds, which are added to the same bill.
10. The guest taps **Ask for the bill**. The counter hears an alert and the bill moves to the top. If the restaurant offers it, the guest can instead pay by bKash or Nagad and send the transaction ID, which does the same.
11. **Cashier** opens the bill (the owner or a manager adds a discount if needed, with a reason), prints the bill if the guest wants paper, and marks it paid with the method used. For a payment sent from the phone, they find it in the merchant account first, then confirm.
12. The guest's phone shows the receipt with the invoice number, then the review form.
13. A guest who gives 4 or 5 stars is offered the restaurant's Google review page.

### C. A guest who doesn't scan (waiter)
1. **Waiter** opens **Take order** and taps the table (a new group, or an existing one).
2. The waiter orders from the same menu. The order goes straight to the kitchen as accepted.
3. Cooking, serving and payment continue as in workflow B from step 6.

### D. A guest changes their mind
1. **Before the kitchen accepts:** the guest changes or cancels the item themselves.
2. **After the kitchen accepts:** the guest sends a change request. Kitchen or waiter approves or declines it, and the guest sees the answer.
3. **After serving:** only the owner or a manager can remove the item, with a recorded reason. It appears in the closing report and the activity log.

### E. Calling a waiter
1. The guest taps **Call waiter**, **Water** or **Tissue**.
2. The call appears on the board for waiters, with a sound alert.
3. The waiter taps **Done**, and the guest's button shows that staff answered.

### F. A dish runs out
1. **Kitchen** or **Waiter** opens **Sold out** and switches the dish off.
2. Guests see it greyed out at once and can't order it.
3. Switch it back on when it is available again.

### G. A table leaves without paying
1. **Owner** or **manager** opens the bill and taps **Close without payment**.
2. Unserved orders are cancelled.
3. It is recorded in the activity log and in that day's closing report.

### H. End of the day (cashier, manager or owner)
1. Check the Counter: any bills still open must be paid or closed.
2. Open **Closing report**: money by payment method, bills paid, discounts, items removed, rejected orders, unpaid closures.
3. Count the cash drawer against the cash line; check bKash, Nagad and card against their statements.
4. Print the report. The owner can also open it in "All branches" for a line per branch and the total.

### I. Weekly or monthly review (owner)
1. **Reports**: sales per day, average bill, best and worst dishes, busiest hours.
2. **Dashboard**: ratings and the latest reviews.
3. Download CSVs for the accountant.
4. **Activity log**: pick "Today" and check price changes, discounts and removed items.

### J. Staff changes (owner or manager)
1. **New staff**: Staff → add a name, phone, role and password, then tell them the password. A manager adds kitchen, waiter and cashier only.
2. **Forgotten staff password**: look it up on the Staff page, or set a new one.
3. **Someone leaves**: remove their account; they are logged out everywhere.
4. **Owner forgets their password**: "Forgot password?" on the login page sends a reset link by email. An owner without an email calls or WhatsApps Bosho (the number is under the form).
5. **Someone moves branch** (owner): Staff → Move to another branch. They are logged out and land in the new branch at their next login.

### K. Security incidents
1. **QR photo shared outside**: Tables → renew that table's QR, then print the new card.
2. **Fake orders from outside**: keep "staff must accept" on, and switch on Wi-Fi-only ordering.
3. **Lost phone or tablet**: My account → log out on all devices, or the owner changes that person's password.


### L. Opening a new branch (owner)
1. **Branches** → Add a branch: name (for example Gulshan), invoice code (GUL), address, phone.
2. Choose the branch to copy from and tick what to copy: menu, settings, logo and colour.
3. If the plan's branch limit is reached, or copying the menu would pass its dish limit, the page says so; untick the menu or ask Bosho for a bigger plan.
4. In the sidebar switcher pick the new branch, then add its **tables** and print their QR cards.
5. Add its **staff**, usually a **manager** first, who then adds the kitchen, waiter and cashier accounts.
6. Optionally set its own BIN, Google review link and, in Profile, its own logo or colour.
7. Give the first branch a name too on the Branches page, so guests and staff can tell them apart.

### M. Running several branches day to day (owner)
1. Log in: the dashboard shows today for every branch side by side.
2. Tap a branch (or use the switcher) to work in it: its kitchen, counter, menu and settings.
3. Switch back to "All branches" for the combined reports, closing report and activity log.
4. Close a branch for a day with **Close for now**; archive one that shuts for good.

### N. Raising a business's branch limit (platform admin)
1. Log in at `/admin` with email and password, then the 6-digit code from the email.
2. Find the business in the list and open it.
3. Set **Branches allowed** and save. The change is in that business's admin log.

### O. Moving a restaurant to Pro (owner and platform admin)
1. The owner's Menu page shows "100 of 100 dishes" and "Your menu is full"; they tap WhatsApp or call Bosho.
2. The owner pays by hand (for example bKash).
3. The admin logs in at `/admin`, filters **Menu full** or searches the business, and opens it.
4. Under **Plan** they choose **Pro** (or Business), set **Paid until** to the last paid day, write the transaction id in the note, and save. The change and the note are in the admin log.
5. The owner can add dishes at once. After the last paid day, the Free limits apply again until the admin renews the plan; the admin finds these with the **Paid time over** filter.

### P. Contacting new restaurants on WhatsApp (platform admin)
1. Open **Outreach** in the admin panel. The first time, upload the picture, check the messages and add your own number, then press **Test message** to see it on your phone.
2. Add restaurants one by one, or import a CSV list (restaurant, phone, area, email, note).
3. In **To send**, press **Open chat**: WhatsApp opens with the message typed. Press send. Then **Copy picture** (or **Share picture** on a phone), paste it in the chat and send.
4. Press **Mark sent**. Keep to about 20 a day; the counter at the top warns at 20.
5. Two days later, restaurants that haven't answered are in **Follow-up due**: **Open follow-up**, send, and **Mark followed up**.
6. When they answer, set **Replied**, and **Client** once they sign up, or **Not interested**. **Download CSV** now and then keeps a copy.

### Q. Publishing a blog article (Bosho team)
1. Write the article as an HTML file per language, with the same slug: `web/blog/en/<slug>.html`, and the same in `web/blog/bn/`, `web/blog/hi/` and `web/blog/ar/`. Use headings, paragraphs and lists, with no title at the top: the page shows the title itself.
2. Make the article's banner, 1200×630, in each language: `web/static/img/blog/<slug>-<lang>.jpg`. Make them in any image editor; the Hindi and Arabic ones are the English banner with its text replaced.
3. Add the article, once per language, at the top of the list in `internal/server/blog.go`, with its title, a short description for search results, a description of the banner (for screen readers), the date and the reading time.
4. Run the tests: they check that every listed article has its text, its banners and its details.
5. Deploy. The article appears on the blog of each language, in the sitemap and in `/llms.txt`, linked to its other versions. In Search Console, request indexing for the new address.

---

## 9. Built in behind the scenes

- **Money is exact**: amounts are stored in poisha, and prices, discounts, VAT and service charge are always worked out on the server. A dish's name and price are copied onto each order, so old bills never change.
- **The bill belongs to a group, not a table**, so two groups at one table get separate bills.
- **Live updates**: the kitchen board, the counter and the guests' cart, order status and bottom bar update within a moment of a change, without reloading the page. Each table hears only its own changes and its restaurant's staff actions; other restaurants never wake its screens. If the live connection fails, the screens check for changes every few seconds instead.
- **Safe on weak internet**: a "No internet, reconnecting" banner, buttons that can't send twice, and screens that catch up when the connection is back.
- **Fast on slow phones**: the app serves its own fonts, files are cached, and photos come in two sizes.
- **Safe writes**: money changes are saved all at once or not at all, a second tap changes nothing, and a cleanup job runs every 10 minutes.
- **Security**: guest phones are limited to 60 taps a minute, logins lock after 5 wrong passwords, posts from other websites are refused, and strict security headers are set.
- **Plan limits hold under pressure**: the dish and branch limits are checked again with the business locked, so two dishes added at the same moment can't both take the last place.
- **Found in search**: the home pages tell Google, Bing and AI search tools what Bosho is (title, description, structured data with the questions and answers, a sitemap and a plain summary at `/llms.txt`), and a shared link shows a picture with a short summary. Guest table links, staff, owner and admin pages, login and signup are kept out of search.
- **Blog for restaurant owners**: practical articles in English, Bangla, Hindi and Arabic at `/blog`, `/bn/blog`, `/hi/blog` and `/ar/blog`, linked from the home page's menu and footer, each linked to its versions in the other languages, with a banner picture at the top (also shown when the link is shared) and a "Try Bosho" box at the end. Every article is in the sitemap and `/llms.txt` so search engines and AI tools find it. Articles are added in the code; there is no editor in the admin panel.
- **Many restaurants on one installation**: each business and each of its branches is kept apart; an owner can't open another business's branch, and staff can't open another branch's bills.
- **Keeps working when parts fail**: the app runs on if photo storage or Redis is down.
- **Operations**: request logs, a time limit on every request, a database backup command with a restore check, a busy-evening load test, and automatic tests on every push.

---

## 10. Not built yet

Automatic online payment (bKash, Nagad or card through a payment gateway), currencies other than taka, split bill, tips, kitchen ticket printing, subscription billing, allergen information, dark mode, table tablet (kiosk) mode, one person working at several branches (until then they need a login per branch), one shared menu across branches (each branch's menu is separate after the copy), and the rest of the admin panel (other limits, feature switches, logging in as an owner to help).
