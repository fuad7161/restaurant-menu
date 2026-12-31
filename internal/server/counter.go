package server

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bosho/internal/database"
	"bosho/internal/money"
)

type billRow struct {
	ID                           int64
	Table, Group, Status, Guests string
	OpenedAt, Total              int64
	DiscPercent                  float64
	DiscAmount                   int64
	Claim                        payClaim // a payment the guest says they made; ID 0 when none is waiting
}

func (a *App) counterData(s *Staff) M {
	rows, err := database.ListErr(a.db, `SELECT s.id,t.label,s.group_label,s.status,s.opened_at,s.discount_percent,s.discount_amount,
		COALESCE((SELECT STRING_AGG(display_name, ', ' ORDER BY g.id) FROM session_guests g WHERE g.session_id=s.id AND g.status='joined'),''),
		COALESCE(p.id,0),COALESCE(p.method,''),COALESCE(p.trx_id,'')
		FROM table_sessions s JOIN tables t ON t.id=s.table_id
		LEFT JOIN payment_claims p ON p.session_id=s.id AND p.status='pending'
		WHERE s.restaurant_id=? AND s.status IN ('open','bill_requested')
		ORDER BY (p.id IS NOT NULL) DESC, (s.status='bill_requested') DESC, t.label, s.group_label`,
		func(r *sql.Rows, b *billRow) error {
			return r.Scan(&b.ID, &b.Table, &b.Group, &b.Status, &b.OpenedAt, &b.DiscPercent, &b.DiscAmount, &b.Guests,
				&b.Claim.ID, &b.Claim.Method, &b.Claim.Trx)
		}, s.R.ID)
	// Every open bill's subtotal in one query, worked out exactly as bill() does.
	type sub struct {
		Session int64
		Amount  int64
	}
	subs := map[int64]int64{}
	sums, err2 := database.ListErr(a.db, `SELECT o.session_id,SUM(i.quantity*i.unit_price)::BIGINT FROM order_items i JOIN orders o ON o.id=i.order_id
		JOIN table_sessions s ON s.id=o.session_id
		WHERE s.restaurant_id=? AND s.status IN ('open','bill_requested') AND o.status NOT IN ('rejected','cancelled') AND i.status!='cancelled'
		GROUP BY o.session_id`,
		func(r *sql.Rows, x *sub) error { return r.Scan(&x.Session, &x.Amount) }, s.R.ID)
	for _, x := range sums {
		subs[x.Session] = x.Amount
	}
	asking := 0
	for i := range rows {
		_, _, _, rows[i].Total = billTotals(subs[rows[i].ID], rows[i].DiscPercent, rows[i].DiscAmount, s.R)
		if rows[i].Status == "bill_requested" {
			asking++
		}
		if rows[i].Claim.ID != 0 { // counted on its own, so the sound plays for a bill that was already asked for
			asking++
		}
	}
	return M{"Staff": s, "Bills": rows, "Alert": asking, "Page": "counter", dbFailed: err != nil || err2 != nil}
}

func (a *App) counter(w http.ResponseWriter, r *http.Request, s *Staff) {
	a.render(w, r, "counter", a.counterData(s))
}

func (a *App) counterList(w http.ResponseWriter, r *http.Request, s *Staff) {
	a.renderPoll(w, r, "c_list", a.counterData(s))
}

func (a *App) sessionRow(s *Staff, id int64) (billRow, bool) {
	var b billRow
	err := a.db.QueryRow(`SELECT s.id,t.label,s.group_label,s.status,s.opened_at FROM table_sessions s JOIN tables t ON t.id=s.table_id
		WHERE s.id=? AND s.restaurant_id=?`, id, s.R.ID).Scan(&b.ID, &b.Table, &b.Group, &b.Status, &b.OpenedAt)
	return b, err == nil
}

func (a *App) sessionDetail(w http.ResponseWriter, r *http.Request, s *Staff) {
	b, ok := a.sessionRow(s, pathID(r, "id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.render(w, r, "session", M{"Staff": s, "B": b, "Orders": a.loadOrders(`o.session_id=?`, b.ID), "Bill": a.bill(b.ID, s.R), "Page": "counter",
		"Err": r.URL.Query().Get("err"), "Claim": lastClaim(a.db, b.ID), "PayQR": a.billAccounts(s.R.ID)})
}

func (a *App) sessionPaid(w http.ResponseWriter, r *http.Request, s *Staff) {
	b, ok := a.sessionRow(s, pathID(r, "id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	method := r.FormValue("method")
	if !paidMethods[method] {
		method = "cash"
	}
	if b.Status == "open" || b.Status == "bill_requested" {
		// The total the cashier saw on the button. If the bill changed since (a new order, a void, a
		// discount), nothing is charged and the page shows the new total.
		shown, hasShown := int64(0), r.FormValue("total") != ""
		if hasShown {
			shown, _ = strconv.ParseInt(r.FormValue("total"), 10, 64)
		}
		var bl Bill
		var total int64
		paid, changed := false, false
		// "Confirm payment" on a guest's claim names it: it counts only while that claim is waiting
		// and was for exactly this total.
		claimID, _ := strconv.ParseInt(r.FormValue("claim"), 10, 64)
		trx := ""
		var invoice int64
		// One transaction: the group is paid and the payment recorded together, or neither.
		// The group's row is locked first, so no order, void or discount can land between adding
		// up the bill and recording the payment (placing an order takes the same lock). The status
		// check makes a second tap (or a second cashier) do nothing.
		err := a.inTx(func(q database.Querier) error {
			var locked int64
			if q.QueryRow(`SELECT id FROM table_sessions WHERE id=? AND status IN ('open','bill_requested') FOR UPDATE`, b.ID).Scan(&locked) != nil {
				return nil // paid or closed meanwhile
			}
			bl = billIn(q, b.ID, s.R)
			total = bl.Total
			if hasShown && shown != total {
				changed = true
				return nil
			}
			if claimID != 0 {
				c := lastClaim(q, b.ID)
				if c.ID != claimID || c.Status != "pending" || c.Amount != total {
					changed = true
					return nil
				}
				method = c.Method
			}
			res, err := q.Exec(`UPDATE table_sessions SET status='paid', closed_at=? WHERE id=? AND status IN ('open','bill_requested')`, now(), b.ID)
			if rows(res, err) != 1 {
				return err
			}
			paid = true
			// The next invoice number of this restaurant. The row lock keeps two cashiers from
			// getting the same number.
			if err := q.QueryRow(`UPDATE restaurants SET invoice_seq=invoice_seq+1 WHERE id=? RETURNING invoice_seq`, s.R.ID).Scan(&invoice); err != nil {
				return err
			}
			if err := exec(q, `UPDATE table_sessions SET invoice_no=? WHERE id=?`, invoice, b.ID); err != nil {
				return err
			}
			if trx, err = settleClaim(q, b.ID, method, s.Name); err != nil {
				return err
			}
			if err := exec(q, `INSERT INTO payments(restaurant_id,session_id,amount,method,marked_by,created_at,discount,trx_id) VALUES(?,?,?,?,?,?,?,?)`,
				s.R.ID, b.ID, total, method, s.Name, now(), bl.Discount, trx); err != nil {
				return err
			}
			if err := exec(q, `DELETE FROM cart_items WHERE session_id=?`, b.ID); err != nil {
				return err
			}
			return exec(q, `UPDATE waiter_calls SET status='done', done_at=? WHERE session_id=? AND status='pending'`, now(), b.ID)
		})
		if err != nil {
			serverError(w, err)
			return
		}
		if changed {
			http.Redirect(w, r, fmt.Sprintf("/staff/sessions/%d?err=changed", b.ID), http.StatusSeeOther)
			return
		}
		if paid {
			detail := fmt.Sprintf("invoice %d, table %s group %s: %s by %s", invoice, b.Table, b.Group, money.Format(total), method)
			if trx != "" {
				detail += ", TrxID " + trx
			}
			if bl.Discount > 0 {
				detail += fmt.Sprintf(" (discount %s: %s)", money.Format(bl.Discount), bl.DiscountReason)
			}
			a.audit(s.R.ID, s.Name, "bill paid", detail)
		}
	}
	http.Redirect(w, r, "/staff/counter", http.StatusSeeOther)
}

// sessionClose closes a group without payment, for example guests who scanned and left.
func (a *App) sessionClose(w http.ResponseWriter, r *http.Request, s *Staff) {
	if b, ok := a.sessionRow(s, pathID(r, "id")); ok && (b.Status == "open" || b.Status == "bill_requested") {
		total := a.bill(b.ID, s.R).Total
		err := a.inTx(func(q database.Querier) error {
			res, err := q.Exec(`UPDATE table_sessions SET status='closed', closed_at=? WHERE id=? AND status IN ('open','bill_requested')`, now(), b.ID)
			if rows(res, err) != 1 {
				return err
			}
			if err := exec(q, `UPDATE orders SET status='cancelled', reject_reason=? WHERE session_id=? AND status IN ('placed','cooking','ready')`, "closed by "+s.Name, b.ID); err != nil {
				return err
			}
			if _, err := settleClaim(q, b.ID, "", s.Name); err != nil {
				return err
			}
			if err := exec(q, `DELETE FROM cart_items WHERE session_id=?`, b.ID); err != nil {
				return err
			}
			return exec(q, `UPDATE waiter_calls SET status='done', done_at=? WHERE session_id=? AND status='pending'`, now(), b.ID)
		})
		if err != nil {
			serverError(w, err)
			return
		}
		a.audit(s.R.ID, s.Name, "closed without payment", fmt.Sprintf("table %s group %s, bill was %s", b.Table, b.Group, money.Format(total)))
	}
	http.Redirect(w, r, "/staff/counter", http.StatusSeeOther)
}

// sessionDiscount sets, changes or removes the discount on an open bill. A reason is required and
// every change goes into the activity log; the closing report lists the discounts of the day.
func (a *App) sessionDiscount(w http.ResponseWriter, r *http.Request, s *Staff) {
	b, ok := a.sessionRow(s, pathID(r, "id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	back := fmt.Sprintf("/staff/sessions/%d", b.ID)
	if b.Status != "open" && b.Status != "bill_requested" {
		http.Redirect(w, r, back, http.StatusSeeOther)
		return
	}
	var percent float64
	var amount int64
	reason := clean(r.FormValue("reason"), 120)
	value := strings.TrimSpace(r.FormValue("value"))
	if r.FormValue("remove") == "" && value != "" && value != "0" {
		if r.FormValue("kind") == "percent" {
			p, err := strconv.ParseFloat(value, 64)
			if err != nil || p <= 0 || p > 100 {
				http.Redirect(w, r, back+"?err=discount", http.StatusSeeOther)
				return
			}
			percent = p
		} else if amount = money.Parse(value); amount <= 0 {
			http.Redirect(w, r, back+"?err=discount", http.StatusSeeOther)
			return
		}
		if reason == "" {
			http.Redirect(w, r, back+"?err=reason", http.StatusSeeOther)
			return
		}
	} else {
		reason = ""
	}
	who := ""
	if percent > 0 || amount > 0 {
		who = s.Name
	}
	res, err := a.db.Exec(`UPDATE table_sessions SET discount_percent=?,discount_amount=?,discount_reason=?,discount_by=?
		WHERE id=? AND restaurant_id=? AND status IN ('open','bill_requested')`, percent, amount, reason, who, b.ID, s.R.ID)
	if rows(res, err) != 1 {
		if err != nil {
			serverError(w, err)
			return
		}
		http.Redirect(w, r, back, http.StatusSeeOther)
		return
	}
	switch {
	case percent > 0:
		a.audit(s.R.ID, s.Name, "discount", fmt.Sprintf("table %s group %s: %s%% off (%s)", b.Table, b.Group, pct(percent), reason))
	case amount > 0:
		a.audit(s.R.ID, s.Name, "discount", fmt.Sprintf("table %s group %s: %s off (%s)", b.Table, b.Group, money.Format(amount), reason))
	default:
		a.audit(s.R.ID, s.Name, "discount removed", fmt.Sprintf("table %s group %s", b.Table, b.Group))
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}

// sessionPrint is the bill on paper for the counter: before payment the guest check, after
// payment the receipt with its invoice number. Sized for an 80 mm receipt printer or A4.
func (a *App) sessionPrint(w http.ResponseWriter, r *http.Request, s *Staff) {
	b, ok := a.sessionRow(s, pathID(r, "id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	m := M{"Staff": s, "B": b, "Bill": a.bill(b.ID, s.R), "Page": "bill"}
	var method, trx string
	var at int64
	a.db.QueryRow(`SELECT method,trx_id,created_at FROM payments WHERE session_id=? ORDER BY id DESC LIMIT 1`, b.ID).Scan(&method, &trx, &at)
	if at == 0 {
		at = now()
		if b.Status == "open" || b.Status == "bill_requested" {
			m["PayQR"] = a.billAccounts(s.R.ID)
		}
	} else {
		m["Method"] = paidBy(s.Lang, method, trx)
	}
	m["At"] = time.Unix(at, 0).In(s.R.Loc()).Format("2 Jan 2006, 3:04 pm")
	a.render(w, r, "staff_bill", m)
}
