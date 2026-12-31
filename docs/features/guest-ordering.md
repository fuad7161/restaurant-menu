# Guest: scan, order, pay

Everything a guest does on their own phone, from the QR code to the review. [All features](README.md)

## Getting in

### G-01 Scan the table QR

The guest points the phone camera at the card on the table. The restaurant's menu opens in the browser and already knows the table.

**How to use**
1. Scan the QR code and open the link.
2. Type a name and tap **Start ordering**.

**Rules**
- No app, no account, no phone number.
- A group that never orders is closed after 2 hours without activity.

**If it doesn't work:** the "no longer in use" page means the code was renewed or the table switched off. See [O-06](restaurant-setup.md#o-06-tables) and [O-08](restaurant-setup.md#o-08-print-or-renew-qr-cards).

### G-02 The restaurant's own look

Every guest screen carries the restaurant's logo, colour, tagline, address and phone. With several branches the header reads "Kacchi Ghar · Gulshan". Without a logo, the first letter of the name is shown. The owner sets this in [O-10](restaurant-setup.md#o-10-profile-and-branding).

### G-03 Languages

The guest picks a language from the menu at the top, at any time.

| Restaurant's country | Languages |
| --- | --- |
| Bangladesh | English, Bangla |
| India | English, Hindi |
| The 19 Arab countries | English, Arabic (right to left) |
| Anywhere else | English only, no language menu |

- English is the default. The choice is remembered on that phone.
- A dish with no name in the guest's language shows its English name.

### G-15 Wi-Fi only ordering

When the owner limits ordering to the restaurant's Wi-Fi, a guest elsewhere sees "Connect to the restaurant Wi-Fi" and a **Try again** button.

**If it doesn't work:** a blocked guest who *is* on the Wi-Fi sees their address on the screen. Add it in [O-12](restaurant-setup.md#o-12-ordering-network-wi-fi-only).

### G-19 Opening hours and last orders

Hours show on the welcome and menu screens. In the 30 minutes before the last order time, guests see "The kitchen takes last orders at …". Hours are only information unless the owner also turns on **Take guest orders only in these hours** ([O-11](restaurant-setup.md#o-11-settings)).

### G-21 Privacy note

The welcome screen says what is kept: only the name the guest types, to show who added what.

### G-22 Closed branches and old codes

| Situation | What the guest sees |
| --- | --- |
| Branch closed for now | "Temporarily closed", no ordering |
| Archived branch, switched-off table, renewed code | "This QR code is no longer in use", in their language, and to ask the staff |

## Sharing a table

### G-08 Join a group or order separately

The first guest at a table starts Group A. A newcomer chooses:

- **Join the order of …**: someone already in the group must tap **Allow**. They then share one cart and one bill.
- **Start a separate order**: a new group (Group B) with its own bill.

**Good to know:** the bill belongs to the group, so strangers at one table never pay for each other.

### G-05 One shared cart

Everyone in the group adds to the same cart from their own phone. Each line shows who added it, and changes appear on every phone within a moment.

### G-06 Duplicate dish warning

If someone in the group already added the same dish, the phone asks: "Rafi already added 1 × biryani. Add another?" The guest taps **Yes, add** or **No**.

## Choosing food

### G-04 The menu

Dishes are listed by category with photo, short description, price in taka and tags.

- Tags: Popular, Chef's pick, New, Vegetarian, and Mild, Spicy or Very spicy.
- **Popular** is added by itself to the three best sellers of the last 30 days.
- **Recommended** at the top shows the dishes the owner featured.
- A line says which charges (VAT, service charge) come on top of the prices.
- Sold-out dishes are grey and can't be added.

### G-16 Dish details and options

Tapping a dish opens a large photo, the full description, options, a note, the quantity and an **Add** button with the live total. Options can have rules, for example "Size: required, choose 1" or "up to 3".

The server checks the choices and the price again, so a changed page can't change a price.

### G-17 Search and category bar

The search box finds a dish by its name in any of the menu's languages. The category bar jumps to a section and highlights the one on screen.

### G-18 "Goes well with"

Suggestions under the cart: first dishes often ordered together with what is in it (last 60 days), then best sellers, then featured dishes. Nothing to set up; it gets better as orders come in.

## Ordering

### G-07 Notes, quantity and undo

In the cart the guest can add a note per dish ("less spicy, no onion"), change the quantity, or remove a line. **Undo** brings a removed line back. **Change name** changes the name they order under.

### G-09 Place the order

**How to use**
1. Open **Cart** and check the estimated total, with VAT and service charge.
2. Tap **Place order**, then **Send**.
3. "Order #… is sent to the kitchen" appears.

**Rules**
- Later orders are marked "add-on" and go on the same bill.
- The same group must wait 10 seconds between two orders.
- If a dish sold out meanwhile, the order is not sent and the page says which one to remove.

### G-10 Live order status

**Received → Cooking → Ready → Served**, with an estimated ready time and a progress bar. When food is ready the phone shows "Ready" in the tab title, and vibrates and beeps if the phone allows it.

**How the time is estimated:** the longest preparation time in the order, plus 3 minutes for every other order already cooking (at most 30 extra). The kitchen can type a different time when it accepts.

### G-11 Change or cancel an item

| Order status | What the guest can do |
| --- | --- |
| Received | **−1** or **Cancel** works at once |
| Cooking or Ready | **Ask −1** or **Ask to cancel**; staff approve or decline ([K-03](kitchen-and-floor.md#k-03-guest-change-requests)) |
| Served | Ask the staff; only the owner or a manager can remove it |

### G-12 Call a waiter

Buttons for **Call waiter**, **Water** and **Tissue**. The button shows when the call was made and when staff answered. After an answer, the same button pauses for one minute.

## Bill and review

### G-13 Ask for the bill

**Request bill** shows every item, any discount, service charge, VAT and the total, and alerts the counter. **Order more instead** withdraws the request.

Guests pay the waiter or at the counter, or from their phone ([G-23](#g-23-pay-from-the-phone)) if the restaurant offers it.

### G-23 Pay from the phone

Shown under the bill when the owner switched it on in [Payment accounts](restaurant-setup.md#o-19-payment-accounts).

1. Tap **bKash** or **Nagad** under the bill.
2. Copy the merchant number and the amount.
3. Pay in your own app with the merchant payment option, not Send Money.
4. Come back, enter the transaction ID (TrxID) and tap **I have paid**.

**Rules**
- The money goes straight to the restaurant. Bosho can't see it, so the bill is paid only when staff confirm.
- While staff check, the group can't order more.
- If staff can't find the payment, the bill says so and you can send the ID again.
- If the bill changed after you opened the page, the ID is not accepted. If you already paid, tell a member of staff.

### G-20 Receipt

After payment, **Download receipt** opens a receipt to print or save as a PDF: invoice number, items, discount, service charge, VAT, total, payment method, time, and the restaurant's BIN when set. It stays available on that phone for 3 hours after paying, so save it if you need it.

### G-14 Review

After paying, the group can give 1 to 5 stars and a comment, and optionally stars for each dish.

- One review per group.
- Guests who give 4 or 5 stars are also shown the restaurant's Google review page, if the owner added its link.
- Reviews appear on the owner's dashboard ([O-03](reports-and-branches.md#o-03-best-sellers-and-reviews)).
