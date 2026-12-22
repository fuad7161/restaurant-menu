package server

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

// paidSetup: a guest at demo-table-2 orders two Borhani, and the owner is logged in.
func paidSetup(t *testing.T) (*App, *tclient, *tclient, int64, int64) {
	a, srv := testApp(t)
	g := newTClient(t, srv)
	g.get("/t/demo-table-2")
	g.do("POST", "/t/demo-table-2/enter", url.Values{"name": {"Rafi"}, "choice": {"new"}})
	g.post("/t/demo-table-2/cart/add", url.Values{"item_id": {itemID(t, a, "Borhani")}, "from": {"card"}, "qty": {"2"}})
	g.do("POST", "/t/demo-table-2/order", url.Values{})
	var oid, sid int64
	a.db.QueryRow(`SELECT id,session_id FROM orders ORDER BY id DESC LIMIT 1`).Scan(&oid, &sid)
	if oid == 0 {
		t.Fatal("no order placed")
	}
	staff := newTClient(t, srv)
	staff.do("POST", "/login", url.Values{"phone": {"01700000000"}, "password": {"demo1234"}})
	return a, g, staff, oid, sid
}

// The cashier is charged what the button showed: if the bill changed since the page was opened,
// nothing is recorded and the page says so.
func TestPaidRefusesAChangedTotal(t *testing.T) {
	a, g, staff, _, sid := paidSetup(t)
	path := fmt.Sprintf("/staff/sessions/%d", sid)
	shown := a.bill(sid, Restaurant{Service: 10, VAT: 5}).Total
	if !strings.Contains(staff.get(path), fmt.Sprintf(`name="total" value="%d"`, shown)) {
		t.Fatal("the payment form does not carry the total it shows")
	}
	// Another order arrives while the cashier's page is open.
	g.post("/t/demo-table-2/cart/add", url.Values{"item_id": {itemID(t, a, "Borhani")}, "from": {"card"}})
	a.db.Exec(`UPDATE orders SET placed_at=placed_at-600 WHERE session_id=?`, sid) // past the gap between orders
	g.do("POST", "/t/demo-table-2/order", url.Values{})

	_, body := staff.do("POST", path+"/paid", url.Values{"method": {"cash"}, "total": {fmt.Sprint(shown)}})
	var n int
	a.db.QueryRow(`SELECT COUNT(*) FROM payments WHERE session_id=?`, sid).Scan(&n)
	if n != 0 {
		t.Fatal("paid with a total the cashier never saw")
	}
	if !strings.Contains(body, "The bill changed since you opened this page") {
		t.Error("no message that the bill changed")
	}
	now := a.bill(sid, Restaurant{Service: 10, VAT: 5}).Total
	if now == shown {
		t.Fatal("the second order did not change the bill; the test proves nothing")
	}
	staff.do("POST", path+"/paid", url.Values{"method": {"cash"}, "total": {fmt.Sprint(now)}})
	var amount int64
	a.db.QueryRow(`SELECT COUNT(*),COALESCE(SUM(amount),0) FROM payments WHERE session_id=?`, sid).Scan(&n, &amount)
	if n != 1 || amount != now {
		t.Fatalf("payments: %d totalling %d, want 1 of %d", n, amount, now)
	}
}

// Once a bill is paid, the kitchen can't reject its order and nobody can void its items or approve
// a change: the money is settled.
func TestPaidBillCannotChange(t *testing.T) {
	a, _, staff, oid, sid := paidSetup(t)
	var item int64
	a.db.QueryRow(`SELECT id FROM order_items WHERE order_id=?`, oid).Scan(&item)
	// A change request made before payment.
	a.db.Exec(`UPDATE order_items SET status='cancel_requested', req_qty=1 WHERE id=?`, item)
	staff.do("POST", fmt.Sprintf("/staff/sessions/%d/paid", sid), url.Values{"method": {"cash"}})
	var paid int64
	a.db.QueryRow(`SELECT amount FROM payments WHERE session_id=?`, sid).Scan(&paid)
	if paid == 0 {
		t.Fatal("not paid")
	}

	_, body := staff.do("POST", fmt.Sprintf("/staff/orders/%d/reject", oid), url.Values{"reason": {"out of milk"}}, "HX-Request", "true")
	var st string
	a.db.QueryRow(`SELECT status FROM orders WHERE id=?`, oid).Scan(&st)
	if st == "rejected" {
		t.Fatal("an order on a paid bill was rejected")
	}
	if !strings.Contains(body, "already paid or closed") {
		t.Error("no message that the bill is paid")
	}
	staff.do("POST", fmt.Sprintf("/staff/items/%d/approve", item), url.Values{}, "HX-Request", "true")
	staff.do("POST", fmt.Sprintf("/staff/items/%d/void", item), url.Values{"reason": {"x"}}, "HX-Request", "true")
	var qty int
	a.db.QueryRow(`SELECT status,quantity FROM order_items WHERE id=?`, item).Scan(&st, &qty)
	if st == "cancelled" || qty != 2 {
		t.Fatalf("item on a paid bill changed: status %s quantity %d", st, qty)
	}
	if b := a.bill(sid, Restaurant{Service: 10, VAT: 5}); b.Total != paid {
		t.Fatalf("paid bill now totals %d, paid %d", b.Total, paid)
	}
}
