# Counter and bills

Open bills, discounts, payment and printing. [All features](README.md)

## How a bill is added up

1. **Subtotal**: all items that were not cancelled or removed.
2. **Discount** comes off the subtotal.
3. **Service charge** and **VAT** are each worked out on what is left. VAT is not charged on the service charge.
4. **Total** = subtotal − discount + service charge + VAT.

Example with 10% service charge and 5% VAT: subtotal ৳1,000, discount ৳100, so ৳900 + ৳90 + ৳45 = **৳1,035**.

### K-08 The counter

Sidebar → **Counter**. Every open bill is a card. Bills marked **Wants the bill** come first, with a sound. Tap a card to see each order, item and total.

**Remove an item** (owner or manager): tap **Remove** and write why. It is listed in the closing report and the activity log.

**Who:** cashier, manager and owner see the counter. A waiter can view and print a bill but can't take payment.

### K-15 Discount

Owner or manager only.

1. Open the bill.
2. Choose **Percent** or **Taka**, enter the amount and write the reason.
3. Tap **Apply discount**.

**Rules:** the reason is required. The discount can be changed or removed until the bill is paid. A discount can't be larger than the subtotal. Every change is logged with the person's name.

### K-09 Take payment

1. Open the bill and choose cash, bKash, Nagad, Bangla QR or card.
2. Check the total on the button and tap it.

**Rules**
- Bosho *records* the method. No money moves through it, so check the bKash, Nagad or card payment yourself first.
- If the bill changed after you opened it, nothing is recorded. The page shows the new total; check it and tap again.
- Tapping twice records one payment.
- A paid or closed bill can never change.

**Close without payment** (owner or manager) is for guests who left. Unserved orders are cancelled, and it shows in the closing report and activity log.

### K-17 Check a guest's payment

When a guest pays from their phone ([G-23](guest-ordering.md#g-23-pay-from-the-phone)), the bill moves to the top with a sound and shows **Check bKash payment** with the transaction ID.

1. Open the bill.
2. Find the same transaction ID **and** amount in the merchant app or SMS.
3. Tap **Money received, mark as paid**, or **Not received**. The guest's phone shows the result.

**Rules**
- Never confirm from the guest's screen alone: a picture of a payment can be fake.
- If the bill changed after the guest paid, both amounts show and there is no confirm button. Settle the difference, then use **Take payment**.
- A transaction ID works once per restaurant. One marked **Not received** can be sent again.
- Refunds are made in the merchant app, not in Bosho.

### K-16 Print the bill

**Print bill** opens a page sized for a receipt printer or A4.

- Before payment: the table's bill, marked "Not paid yet", with the restaurant's payment QR if the owner added one.
- After payment: the receipt, with an invoice number.
- Each branch counts its own invoices (1, 2, 3 …), with its code in front if it has one: "GUL-0042".
- The BIN shows when it is set in [Profile](restaurant-setup.md#o-10-profile-and-branding).
