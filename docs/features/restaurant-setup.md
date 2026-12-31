# Set up the restaurant

For the owner and manager: menu, tables, staff, profile and settings. [All features](README.md)

### O-04 Get-started checklist

A new restaurant's dashboard lists what to do first: logo and colour, menu, tables, VAT and service charge, and the kitchen screen. Tap a step to open its page.

### O-05 Menu editor

Sidebar → **Menu**.

**Add a dish**
1. **Add a category** first, such as Biryani or Drinks.
2. Tap **+ Dish** in that category.
3. Enter the names, price, time to prepare and photo, then **Add dish**.
4. Open the dish to add descriptions, tags and options.

**Options**
- *Group with a rule*: required (choose exactly 1), up to a number, or any number. Example: Size, Toppings.
- *Free extra*: no group; guests may tick any of them.
- Each option can add to the price.

**Rules**
- Photos: JPEG, PNG or WebP, up to 5 MB. They are resized for phones.
- A name in one language is enough. Guests without a name in their language see the English one.
- **Time to prepare** sets the ready time guests see. The default is 15 minutes.
- Only an empty category can be deleted.
- Changing a price never changes bills that already exist.
- The Free plan holds up to 100 dishes ([A-11](accounts-and-plans.md#a-11-plans)).

**Tip:** for a dish that ran out today, use [Sold out](kitchen-and-floor.md#k-06-sold-out). Delete it only when you stop selling it.

### O-06 Tables

Sidebar → **Tables & QR**. Type a number or name under **New table** and tap **Add table**. **Switch off this table** hides it and stops its QR code; switch it on again at any time.

### O-07 Branded QR codes

Each table gets its own QR code with round dots and the restaurant's logo, or first letter, in the middle. They are made automatically. Print them large enough and test one with a phone before printing all of them.

### O-08 Print or renew QR cards

- **Print all QR cards**, or **Print QR card** for one table. Cut along the borders and place each card on its own table.
- Cards say "Scan to order" in the country's language with English under it.
- **Make a new QR** stops the old card, and any photo of it, at once. Print the new card straight away; guests seated now must scan it.

### O-09 Staff accounts

Sidebar → **Staff** → **Add a staff member**: name, phone number (their login), role and a password of 8 or more characters.

| Role | Can do |
| --- | --- |
| Manager | Runs the branch, except VAT, service charge, branding, other branches and managers |
| Kitchen | Accepts and rejects orders, marks ready, sold-out list |
| Waiter | Takes orders, marks served, answers calls, sold-out list |
| Cashier | Counter, payments, closing report |

- **Show password** looks a password up. **Reset password** sets a new one and logs that person out everywhere.
- **Remove** ends their access.
- **Move to another branch** (owner only) logs them out; they start in the new branch at their next login.
- A manager handles kitchen, waiter and cashier only.
- Each person works in one branch. There is one owner per business.

### O-10 Profile and branding

Sidebar → **Profile**.

| Field | Where it shows |
| --- | --- |
| Country | Sets the languages and the time zone for hours, "today", reports and receipts |
| Logo | Guest screens, staff screens, QR codes, browser tab. Square works best |
| Brand colour | Buttons and highlights. 12 ready colours, or your own if it is dark enough to read |
| Tagline, address, phone | Guest menu |
| BIN | Bills and receipts |
| Google review link | Offered to guests who give 4 or 5 stars. Must start with `https://` |

With several branches, **Business profile** holds the shared name, logo, colour and tagline, and each branch can use those or its own. A manager edits only the branch's address, phone, BIN and review link.

### O-11 Settings

Sidebar → **Settings**. Each branch has its own. Tap **Save settings** at the end.

| Setting | What it does | Default |
| --- | --- | --- |
| Open for orders | Off pauses all guest orders | On |
| Staff accept each order first | The kitchen cooks only accepted orders | On (recommended) |
| VAT, service charge | Added to every bill. Owner only | 0% |
| Opens, closes, last order | Shown to guests | Empty |
| Take guest orders only in these hours | From opening to the last order time, or closing time if that is empty | Off |
| Amber after, red after | Kitchen ticket colours, 1 to 240 minutes | 10 and 20 |

### O-19 Payment accounts

Settings → **Payment accounts** → **Change**. Owner only. Each branch has its own.

| Setting | What it does |
| --- | --- |
| Take bKash, Nagad or Bangla QR payments | Switches the method on or off |
| Merchant number | The number guests pay to. Use a merchant number, not a personal one |
| Show on the guest's phone | Guests copy the number and send the transaction ID. bKash and Nagad only |
| Show the QR on the bill | On the counter's bill page and the printed bill |
| QR picture | JPEG, PNG or WebP, up to 5 MB. Scan it once to test it |

**Rules**
- Money goes straight to your account. Your payment company's normal merchant fee applies; Bosho adds none.
- Bosho can't see your account: staff [confirm each payment](counter-and-bills.md#k-17-check-a-guests-payment).
- Every change is in the activity log.
- A new branch starts without payment accounts, even when its settings are copied.

### O-12 Ordering network (Wi-Fi only)

Stops orders from outside, for example from a photo of a QR card.

1. Connect your phone to the restaurant's Wi-Fi.
2. Settings → **Ordering network** → **Change** → **Allow only this network**.
3. Test it: turn Wi-Fi off and open a table QR. It should ask for the restaurant Wi-Fi.

**Rules:** logged-in staff can always order. Up to 20 addresses or ranges.

**If guests on your Wi-Fi are suddenly blocked:** the internet provider probably changed your address. Press the button again. **Allow from anywhere** switches the limit off.
