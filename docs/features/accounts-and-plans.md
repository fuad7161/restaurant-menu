# Accounts, plans and Bosho's own admin

Sign-up, login, passwords, plans and the platform admin panel. [All features](README.md)

## Owners and staff

### A-01 Sign up

`/signup` asks for the restaurant name, phone number, email and a password of at least 8 characters. It creates the business, its first branch and the owner account, on the Free plan.

### A-10 Google sign-in (owners)

**Sign up with Google** asks only for the restaurant name and phone. **Continue with Google** logs in an owner whose Bosho email is the same and is confirmed.

- "The email isn't confirmed yet": log in with the phone number and confirm the email in My account first.
- An owner who signed up with Google can add a password in My account.
- Staff can't use Google. The buttons show only when Bosho's Google keys are set.

### A-02 Log in

`/login` with phone number and password. A login lasts 30 days. Five wrong passwords lock that number for 15 minutes.

### A-03 What each role may do

The server checks the role on every action, not only on the screen.

| Task | Kitchen | Waiter | Cashier | Manager | Owner |
| --- | :-: | :-: | :-: | :-: | :-: |
| Accept or reject orders, mark ready | ✓ | | | ✓ | ✓ |
| Mark served, answer calls, take orders | | ✓ | | ✓ | ✓ |
| Answer change requests, sold-out list | ✓ | ✓ | | ✓ | ✓ |
| View and print a bill | | ✓ | ✓ | ✓ | ✓ |
| Take payment, closing report | | | ✓ | ✓ | ✓ |
| Discount, remove item, close unpaid | | | | ✓ | ✓ |
| Menu, tables, staff, settings, reports, activity log | | | | ✓ | ✓ |
| VAT, service charge, branding, branches, managers | | | | | ✓ |

### A-06 Manager

Runs one branch like the owner. A manager can't change VAT or service charge, the branding, other branches, or the accounts of managers and the owner.

### K-14 My account

- Everyone: **Log out on all devices**, for example after losing a phone.
- Owner: change their name, password and email. Changing the password logs out their other devices.
- Staff can't change their password; the owner or manager sets it on the Staff page.

### A-04 Forgot password

Owners: **Forgot password?** on the login page sends a link by email. It works once, for 1 hour, and logs out every device. Staff ask their owner. An owner without an email contacts Bosho ([A-08](#a-08-contact-bosho)).

**No email?** Check spam. For privacy, the page never says whether the account exists.

### A-05 Email confirmation

Off by default. When the platform switches it on, a new owner can set up the restaurant, but guests see "Not taking orders yet" until the owner opens the emailed link. The link works for 24 hours. **Send the link again** is allowed once a minute, 5 times a day.

## Plans

### A-11 Plans

| | Free | Pro | Business |
| --- | --- | --- | --- |
| Dishes | 100 | Unlimited | Unlimited |
| Branches | 1 | 10 | Unlimited |
| Features | All | All | All |

- Dishes are counted across all branches that are not archived.
- A limit only stops *adding*. Nothing on the menu is ever removed.
- To move up, the owner pays Bosho directly and Bosho changes the plan. There is no online payment, and no prices are shown in the app.
- After the last paid day the Free limits apply until the plan is renewed.

### A-08 Contact Bosho

Phone and WhatsApp +8801833885484, support@bosho.food, facebook.com/bosho.food. Shown on the home page, under the login forms and in My account. The email address is also beside the "menu full" message and in the confirm-email and reset-password emails; an answer to those emails goes to support@bosho.food.

### A-09 Refer and earn

Anyone who emails Bosho a restaurant gets ৳500 when that restaurant's setup is complete. One reward per restaurant, to the first person who referred it. Bosho pays by hand; the app does not track referrals.

## Platform admin (Bosho team only)

### A-07 Admin panel

`/admin` has its own login: email, password, then a 6-digit code by email (valid 10 minutes, 5 tries). A session lasts 12 hours.

- **Business list**: search, and filter by plan, paid time over or menu full.
- **Business page**: owner, numbers per branch, read-only menus, staff (never passwords) and the newest 50 log entries.
- **Change**: the plan and its last paid day, the number of branches, and email confirmation. Every change is logged.
- Add an admin on the server: `make create-admin EMAIL=you@example.com`.

### A-12 Outreach

Admin header → **Outreach**: restaurants to contact on WhatsApp.

1. Add restaurants by hand or import a CSV file.
2. In **To send**, tap **Open chat**. WhatsApp opens with the message typed; press send there.
3. **Copy picture** (or **Share picture** on a phone) and send it too.
4. Tap **Mark sent**. After 2 days without news it moves to **Follow-up due**.

The app sends nothing by itself. The counter warns at 20 messages a day, because sending many to new numbers can get a WhatsApp number banned.
