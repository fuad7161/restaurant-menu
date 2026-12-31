package server

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// payForm is the owner's Payment accounts form with bKash shown on the guest's phone.
func payForm(number string) url.Values {
	return url.Values{"enabled_bkash": {"1"}, "number_bkash": {number}, "phone_bkash": {"1"}}
}

func claimStatus(a *App, sid int64) string { return lastClaim(a.db, sid).Status }

func TestGuestPaysToTheRestaurantsAccount(t *testing.T) {
	a, g, staff, _, sid := paidSetup(t)
	pay, bill := "/t/demo-table-2/pay", fmt.Sprintf("/staff/sessions/%d", sid)
	total := fmt.Sprint(a.bill(sid, Restaurant{Service: 10, VAT: 5}).Total)
	claim := func(trx, total string) string {
		_, b := g.do("POST", pay, url.Values{"method": {"bkash"}, "trx": {trx}, "total": {total}})
		return b
	}

	// Nothing set up: no pay button, and a claim is refused.
	if strings.Contains(g.get("/t/demo-table-2/orders"), "/pay?m=") {
		t.Error("a pay button without a payment account")
	}
	claim("9KX2AB12CD", total)
	if s := claimStatus(a, sid); s != "" {
		t.Fatalf("claim accepted without an account: %s", s)
	}

	// A wrong number is refused; one written another way is saved in one form.
	if _, b := staff.do("POST", "/owner/payments", payForm("12345")); !strings.Contains(b, "11-digit number") {
		t.Error("no message for a wrong number")
	}
	if len(a.phoneAccounts(1)) != 0 {
		t.Fatal("a wrong number was saved")
	}
	staff.do("POST", "/owner/payments", payForm("+880 1712-345678"))
	if !strings.Contains(g.get("/t/demo-table-2/orders"), "/pay?m=bkash") {
		t.Fatal("no pay button on the guest's bill")
	}
	if b := g.get(pay); !strings.Contains(b, `data-copy="01712345678"`) || strings.Contains(b, "/uploads/") {
		t.Error("the pay page must offer the number to copy, and no QR")
	}

	// Bad ids and an old total are refused.
	if !strings.Contains(claim("12", total), "does not look like a transaction ID") {
		t.Error("a bad transaction id was not refused")
	}
	if !strings.Contains(claim("9KX2AB12CD", "100"), "The bill changed") {
		t.Error("an old total was not refused")
	}
	// A good claim asks for the bill but does not pay it, and stops further orders.
	if !strings.Contains(claim(" 9kx2 ab12cd ", total), "Staff are checking it") {
		t.Fatal("the guest does not see that staff are checking")
	}
	g.post("/t/demo-table-2/bill/cancel", url.Values{})
	var st string
	var n int
	a.db.QueryRow(`SELECT status,(SELECT COUNT(*) FROM payments WHERE session_id=?) FROM table_sessions WHERE id=?`, sid, sid).Scan(&st, &n)
	if st != "bill_requested" || n != 0 {
		t.Fatalf("after a claim: status %s, %d payments; want bill_requested, 0", st, n)
	}
	if !strings.Contains(staff.get("/staff/counter"), "9KX2AB12CD") {
		t.Error("the counter does not show the claim")
	}

	// Not received: the guest is told and may send the same id again.
	c := lastClaim(a.db, sid)
	staff.do("POST", fmt.Sprintf("%s/claims/%d/decline", bill, c.ID), url.Values{})
	if !strings.Contains(g.get("/t/demo-table-2/orders"), "could not find the payment") {
		t.Error("the guest is not told the payment was not found")
	}
	claim("9KX2AB12CD", total)
	second := lastClaim(a.db, sid)
	if second.ID == c.ID || second.Status != "pending" {
		t.Fatal("a declined id could not be sent again")
	}

	// The declined claim can't be confirmed, and neither can one for another total.
	staff.do("POST", bill+"/paid", url.Values{"claim": {fmt.Sprint(c.ID)}, "total": {total}})
	a.db.Exec(`UPDATE table_sessions SET discount_amount=1000 WHERE id=?`, sid)
	if b := staff.get(bill); !strings.Contains(b, "settle the difference") || strings.Contains(b, `name="claim"`) {
		t.Error("a bill that changed after the claim must warn and not offer Confirm")
	}
	staff.do("POST", bill+"/paid", url.Values{"claim": {fmt.Sprint(second.ID)}, "total": {fmt.Sprint(a.bill(sid, Restaurant{Service: 10, VAT: 5}).Total)}})
	a.db.QueryRow(`SELECT COUNT(*) FROM payments WHERE session_id=?`, sid).Scan(&n)
	if n != 0 {
		t.Fatal("a claim was confirmed that should not be")
	}
	a.db.Exec(`UPDATE table_sessions SET discount_amount=0 WHERE id=?`, sid)

	// Confirmed: paid once, by the claim's method, with its id.
	for range 2 {
		staff.do("POST", bill+"/paid", url.Values{"claim": {fmt.Sprint(second.ID)}, "total": {total}})
	}
	var method, trx string
	a.db.QueryRow(`SELECT COUNT(*),MAX(method),MAX(trx_id) FROM payments WHERE session_id=?`, sid).Scan(&n, &method, &trx)
	if n != 1 || method != "bkash" || trx != "9KX2AB12CD" || claimStatus(a, sid) != "confirmed" {
		t.Fatalf("payments %d by %s with %s, claim %s", n, method, trx, claimStatus(a, sid))
	}
	if !strings.Contains(g.get("/t/demo-table-2/receipt"), "TrxID 9KX2AB12CD") {
		t.Error("the receipt lacks the transaction id")
	}
	if !strings.Contains(staff.get("/owner/export/payments.csv"), "9KX2AB12CD") {
		t.Error("the payments file lacks the transaction id")
	}

	// The id can't pay a second bill.
	var tableID, sid2 int64
	a.db.QueryRow(`SELECT table_id FROM table_sessions WHERE id=?`, sid).Scan(&tableID)
	g.do("POST", "/t/demo-table-2/leave", url.Values{})
	g.do("POST", "/t/demo-table-2/enter", url.Values{"name": {"Nadia"}, "choice": {"new"}})
	g.post("/t/demo-table-2/cart/add", url.Values{"item_id": {itemID(t, a, "Borhani")}, "from": {"card"}, "qty": {"2"}})
	g.do("POST", "/t/demo-table-2/order", url.Values{})
	a.db.QueryRow(`SELECT id FROM table_sessions WHERE table_id=? ORDER BY id DESC LIMIT 1`, tableID).Scan(&sid2)
	if b := claim("9KX2AB12CD", fmt.Sprint(a.bill(sid2, Restaurant{Service: 10, VAT: 5}).Total)); sid2 == sid || !strings.Contains(b, "already used") {
		t.Error("a transaction id was accepted twice")
	}
}

// Paying another way settles the waiting claim; its id is not put on the payment.
func TestClaimReplacedByCash(t *testing.T) {
	a, g, staff, _, sid := paidSetup(t)
	staff.do("POST", "/owner/payments", payForm("01712345678"))
	total := fmt.Sprint(a.bill(sid, Restaurant{Service: 10, VAT: 5}).Total)
	g.do("POST", "/t/demo-table-2/pay", url.Values{"method": {"bkash"}, "trx": {"AAAA1111"}, "total": {total}})
	staff.do("POST", fmt.Sprintf("/staff/sessions/%d/paid", sid), url.Values{"method": {"cash"}, "total": {total}})
	var method, trx string
	a.db.QueryRow(`SELECT method,trx_id FROM payments WHERE session_id=?`, sid).Scan(&method, &trx)
	if method != "cash" || trx != "" || claimStatus(a, sid) != "replaced" {
		t.Fatalf("method %s, trx %q, claim %s", method, trx, claimStatus(a, sid))
	}
}

// The restaurant's QR is for the counter and the printed bill, only while switched on, and gone
// from the receipt once paid.
func TestPaymentQROnTheBill(t *testing.T) {
	a, _, staff, _, sid := paidSetup(t)
	if _, b := staff.do("POST", "/owner/payments", url.Values{"enabled_bangla_qr": {"1"}}); !strings.Contains(b, "add the QR picture") {
		t.Error("Bangla QR was switched on without a picture")
	}
	page, slip := fmt.Sprintf("/staff/sessions/%d", sid), fmt.Sprintf("/staff/sessions/%d/print", sid)
	a.db.Exec(`INSERT INTO payment_accounts(restaurant_id,method,enabled,qr,on_bill) VALUES((SELECT restaurant_id FROM table_sessions WHERE id=?),'bangla_qr',TRUE,'pay.png',TRUE)`, sid)
	for _, p := range []string{page, slip} {
		if code, b := staff.do("GET", p, nil); code != http.StatusOK || !strings.Contains(b, "/uploads/pay.png") {
			t.Errorf("%s: status %d, or no payment QR", p, code)
		}
	}
	staff.do("POST", page+"/paid", url.Values{"method": {"bangla_qr"}})
	if b := staff.get(slip); strings.Contains(b, "/uploads/pay.png") || !strings.Contains(b, "Bangla QR") {
		t.Error("the receipt must name Bangla QR and not show the code")
	}
	a.db.Exec(`UPDATE payment_accounts SET enabled=FALSE`)
	if len(a.billAccounts(1)) != 0 {
		t.Error("a switched-off account still shows")
	}
}
