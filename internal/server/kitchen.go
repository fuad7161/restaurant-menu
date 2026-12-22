package server

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"bosho/internal/database"
	"bosho/internal/i18n"
	"bosho/internal/money"
)

type callRow struct {
	ID                   int64
	Table, Group, Reason string
	At                   int64
}

type changeRow struct {
	ID                   int64
	Table, Group, NameEn string
	Names                Names
	Qty, ReqQty          int
}

// ageClass colours a kitchen ticket by how long it has waited: amber after the restaurant's warn
// limit, red after its late limit (Settings).
func ageClass(r Restaurant, since int64) string {
	mins := int((now() - since) / 60)
	switch {
	case r.LateMinutes > 0 && mins >= r.LateMinutes:
		return "late"
	case r.WarnMinutes > 0 && mins >= r.WarnMinutes:
		return "warn"
	}
	return "ok"
}

func (a *App) boardData(s *Staff) M {
	orders, err := a.loadOrdersErr(`o.restaurant_id=? AND o.status IN ('placed','cooking','ready')`, s.R.ID)
	var waiting []int64
	for _, o := range orders {
		if o.Status == "placed" {
			waiting = append(waiting, o.ID)
		}
	}
	est := a.estimateAll(s.R.ID, waiting)
	var fresh, cooking, ready []OView
	for _, o := range orders {
		switch o.Status {
		case "placed":
			if o.Minutes = est[o.ID]; o.Minutes == 0 {
				o.Minutes = 15
			}
			o.Age = ageClass(s.R, o.PlacedAt)
			o.ETA = fmt.Sprintf(i18n.T(s.Lang, "s_waiting"), (now()-o.PlacedAt)/60)
			fresh = append(fresh, o)
		case "cooking":
			if rem := (o.Est - now()) / 60; rem >= 0 {
				o.ETA = fmt.Sprintf(i18n.T(s.Lang, "s_due_in"), rem)
			} else {
				o.ETA = fmt.Sprintf(i18n.T(s.Lang, "s_late_by"), -rem)
			}
			o.Age = ageClass(s.R, o.PlacedAt)
			cooking = append(cooking, o)
		case "ready": // waiting to be carried to the table
			o.Age = ageClass(s.R, o.ReadyAt)
			o.ETA = fmt.Sprintf(i18n.T(s.Lang, "s_waiting"), (now()-o.ReadyAt)/60)
			ready = append(ready, o)
		}
	}
	calls := database.List(a.db, `SELECT c.id,t.label,s.group_label,c.reason,c.created_at FROM waiter_calls c
		JOIN table_sessions s ON s.id=c.session_id JOIN tables t ON t.id=s.table_id
		WHERE c.restaurant_id=? AND c.status='pending' ORDER BY c.id`,
		func(r *sql.Rows, c *callRow) error { return r.Scan(&c.ID, &c.Table, &c.Group, &c.Reason, &c.At) }, s.R.ID)
	changes := database.List(a.db, `SELECT i.id,t.label,s.group_label,i.names,i.name_en,i.quantity,i.req_qty
		FROM order_items i JOIN orders o ON o.id=i.order_id JOIN table_sessions s ON s.id=o.session_id JOIN tables t ON t.id=s.table_id
		WHERE o.restaurant_id=? AND i.status='cancel_requested' ORDER BY i.id`,
		func(r *sql.Rows, c *changeRow) error {
			return r.Scan(&c.ID, &c.Table, &c.Group, &c.Names, &c.NameEn, &c.Qty, &c.ReqQty)
		}, s.R.ID)
	return M{"Staff": s, "New": fresh, "Cooking": cooking, "Ready": ready, "Calls": calls, "Changes": changes,
		"Alert": len(fresh) + len(calls) + len(changes), "Page": "kitchen", dbFailed: err != nil}
}

func (a *App) kitchen(w http.ResponseWriter, r *http.Request, s *Staff) {
	a.render(w, r, "kitchen", a.boardData(s))
}

func (a *App) kitchenBoard(w http.ResponseWriter, r *http.Request, s *Staff) {
	a.renderPoll(w, r, "k_board", a.boardData(s))
}

// undoWindow is how many seconds staff have to undo "Mark ready" or "Mark served".
const undoWindow = 60

// staffReason is the text typed into a reason dialog: the form field "reason", or the HX-Prompt
// header that htmx's own prompt sends.
// voidReason is the reason staff typed for removing an item from a bill.
func voidReason(r *http.Request) string {
	if v := staffReason(r); v != "" {
		return v
	}
	return "no reason given"
}

func staffReason(r *http.Request) string {
	if v := clean(r.FormValue("reason"), 120); v != "" {
		return v
	}
	return clean(r.Header.Get("HX-Prompt"), 120)
}

// orderActPerm is the permission each order action needs. "undo" is checked inside orderAct:
// a role can step back its own kind of tap (kitchen: ready, waiter: served) within undoWindow,
// and order.undo allows both.
var orderActPerm = map[string]string{
	"accept": PermOrderAccept, "reject": PermOrderAccept,
	"ready": PermOrderReady, "served": PermOrderServe,
}

func (a *App) orderAct(w http.ResponseWriter, r *http.Request, s *Staff) {
	id, rid := pathID(r, "id"), s.R.ID
	act := r.PathValue("act")
	canUndoServed := s.Can(PermOrderUndo) || s.Can(PermOrderServe)
	canUndoReady := s.Can(PermOrderUndo) || s.Can(PermOrderReady)
	if perm, ok := orderActPerm[act]; ok {
		if !s.Can(perm) {
			refuse(w, r, s, perm)
			return
		}
	} else if act != "undo" {
		http.NotFound(w, r)
		return
	} else if !canUndoServed && !canUndoReady {
		refuse(w, r, s, PermOrderUndo)
		return
	}
	toast, undo := "", false
	var err error
	switch act {
	case "accept":
		mins, _ := strconv.Atoi(r.FormValue("minutes"))
		if mins < 1 || mins > 240 {
			mins = estimateMinutes(a.db, rid, id)
		}
		err = exec(a.db, `UPDATE orders SET status='cooking', estimated_ready_at=? WHERE id=? AND restaurant_id=? AND status='placed'`, now()+int64(mins)*60, id, rid)
	case "reject":
		reason := staffReason(r)
		if reason == "" {
			reason = "The kitchen could not take this order."
		}
		var n int64
		billDone := false
		err = a.inTx(func(q database.Querier) error {
			if !lockOpenBill(q, id) {
				billDone = true // paid or closed: the money is settled, the order stays on it
				return nil
			}
			res, err := q.Exec(`UPDATE orders SET status='rejected', reject_reason=? WHERE id=? AND restaurant_id=? AND status IN ('placed','cooking')`, reason, id, rid)
			n = rows(res, err)
			return err
		})
		if billDone {
			toast = i18n.T(s.Lang, "s_bill_done")
		}
		if n == 1 {
			a.audit(rid, s.Name, "order rejected", fmt.Sprintf("table %s, order #%d: %s", a.orderTable(id), id, reason))
		}
	case "ready":
		var res sql.Result
		res, err = a.db.Exec(`UPDATE orders SET status='ready', ready_at=? WHERE id=? AND restaurant_id=? AND status='cooking'`, now(), id, rid)
		if rows(res, err) == 1 {
			toast, undo = fmt.Sprintf(i18n.T(s.Lang, "s_marked_ready"), a.orderTable(id)), true
		}
	case "served":
		var n int64
		err = a.inTx(func(q database.Querier) error {
			res, err := q.Exec(`UPDATE orders SET status='served', served_at=? WHERE id=? AND restaurant_id=? AND status='ready'`, now(), id, rid)
			if n = rows(res, err); err != nil || n == 0 {
				return err
			}
			// A change request that nobody answered lapses once the food is on the table.
			return exec(q, `UPDATE order_items SET status='active', last_change='declined' WHERE order_id=? AND status='cancel_requested'`, id)
		})
		if err == nil && n == 1 {
			toast, undo = fmt.Sprintf(i18n.T(s.Lang, "s_marked_served"), a.orderTable(id)), true
		}
	case "undo":
		// Step back one status, only shortly after the tap: served -> ready, ready -> cooking.
		toast = i18n.T(s.Lang, "s_undo_late")
		var n int64
		if canUndoServed {
			res, e := a.db.Exec(`UPDATE orders SET status='ready', served_at=0 WHERE id=? AND restaurant_id=? AND status='served' AND served_at>?`, id, rid, now()-undoWindow)
			n, err = rows(res, e), e
		}
		if n == 0 && err == nil && canUndoReady {
			res, e := a.db.Exec(`UPDATE orders SET status='cooking', ready_at=0 WHERE id=? AND restaurant_id=? AND status='ready' AND ready_at>?`, id, rid, now()-undoWindow)
			n, err = rows(res, e), e
		}
		if n == 1 {
			toast = i18n.T(s.Lang, "s_undone")
			a.audit(rid, s.Name, "order step undone", fmt.Sprintf("table %s, order #%d", a.orderTable(id), id))
		}
	}
	if err != nil {
		serverError(w, err)
		return
	}
	a.render(w, r, "k_board", a.boardData(s))
	if toast != "" {
		undoURL := ""
		if undo {
			undoURL = fmt.Sprintf("/staff/orders/%d/undo", id)
		}
		a.renderToast(w, s.Lang, toast, undoURL, "#board")
	}
}

// rows is the number of rows an Exec changed, 0 on error.
func rows(res sql.Result, err error) int64 {
	if err != nil {
		return 0
	}
	n, _ := res.RowsAffected()
	return n
}

// orderTable is the table label of an order, for staff messages.
func (a *App) orderTable(orderID int64) string {
	var label string
	a.db.QueryRow(`SELECT t.label FROM orders o JOIN table_sessions s ON s.id=o.session_id JOIN tables t ON t.id=s.table_id WHERE o.id=?`, orderID).Scan(&label)
	return label
}

// itemActPerm is the permission each order-line action needs.
var itemActPerm = map[string]string{"approve": PermChangeRequest, "decline": PermChangeRequest, "void": PermBillVoid}

// itemAct handles guest change requests (approve, decline) and staff voids on order lines.
func (a *App) itemAct(w http.ResponseWriter, r *http.Request, s *Staff) {
	perm, ok := itemActPerm[r.PathValue("act")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !s.Can(perm) {
		refuse(w, r, s, perm)
		return
	}
	id := pathID(r, "id")
	var oid int64
	var status, name string
	var req, qty int
	var unit int64
	err := a.db.QueryRow(`SELECT o.id,i.status,i.req_qty,i.quantity,i.unit_price,`+orderNameSQL+`
		FROM order_items i JOIN orders o ON o.id=i.order_id WHERE i.id=? AND o.restaurant_id=?`, id, s.R.ID).
		Scan(&oid, &status, &req, &qty, &unit, &name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	act := r.PathValue("act")
	// Approving a change or removing an item changes the bill: once it is paid or closed, that is
	// refused. The group's row lock (also taken by sessionPaid) keeps the two from crossing.
	if act != "decline" {
		reason := voidReason(r)
		var open bool
		e := a.inTx(func(q database.Querier) error {
			open = lockOpenBill(q, oid)
			if !open {
				return nil
			}
			return a.itemChange(q, s, act, status, reason, id, oid, req)
		})
		if e != nil {
			serverError(w, e)
			return
		}
		if !open && act == "void" { // from the bill page: reload it, and it shows the bill is paid
			w.Header().Set("HX-Refresh", "true")
			return
		}
		if !open {
			a.render(w, r, "k_board", a.boardData(s))
			a.renderToast(w, s.Lang, i18n.T(s.Lang, "s_bill_done"), "", "#board")
			return
		}
		if act == "void" && status != "cancelled" {
			a.audit(s.R.ID, s.Name, "item removed from bill", fmt.Sprintf("table %s: %d × %s (%s): %s", a.orderTable(oid), qty, name, money.Format(int64(qty)*unit), reason))
			w.Header().Set("HX-Refresh", "true")
			return
		}
		a.render(w, r, "k_board", a.boardData(s))
		return
	}
	if status == "cancel_requested" {
		if err := exec(a.db, `UPDATE order_items SET status='active', last_change='declined' WHERE id=? AND status='cancel_requested'`, id); err != nil {
			serverError(w, err)
			return
		}
	}
	a.render(w, r, "k_board", a.boardData(s))
}

// itemChange approves a guest's change request or voids a line, inside the transaction that holds
// the group's row lock (see itemAct).
func (a *App) itemChange(q database.Querier, s *Staff, act, status, reason string, id, oid int64, req int) error {
	switch {
	case act == "approve" && status == "cancel_requested" && req > 0:
		return exec(q, `UPDATE order_items SET quantity=?, status='active', last_change='approved' WHERE id=? AND status='cancel_requested'`, req, id)
	case act == "approve" && status == "cancel_requested":
		if err := exec(q, `UPDATE order_items SET status='cancelled', last_change='approved', cancelled_by=?, cancel_reason='guest request' WHERE id=? AND status='cancel_requested'`, s.Name, id); err != nil {
			return err
		}
		return closeEmptyOrder(q, oid)
	case act == "void" && status != "cancelled":
		// Every removal from a bill records who did it and why.
		if err := exec(q, `UPDATE order_items SET status='cancelled', cancelled_by=?, cancel_reason=? WHERE id=? AND status!='cancelled'`, s.Name, reason, id); err != nil {
			return err
		}
		return closeEmptyOrder(q, oid)
	}
	return nil
}

// lockOpenBill locks the group (table_sessions row) an order belongs to, and says whether its bill
// is still open. Everything that changes what a bill adds up to takes this lock first, as paying
// does, so an order can't be rejected or an item voided between adding up a bill and charging it.
func lockOpenBill(q database.Querier, orderID int64) bool {
	var sid int64
	return q.QueryRow(`SELECT ts.id FROM table_sessions ts JOIN orders o ON o.session_id=ts.id
		WHERE o.id=? AND ts.status IN ('open','bill_requested') FOR UPDATE OF ts`, orderID).Scan(&sid) == nil
}

func (a *App) callDone(w http.ResponseWriter, r *http.Request, s *Staff) {
	if err := exec(a.db, `UPDATE waiter_calls SET status='done', done_at=? WHERE id=? AND restaurant_id=? AND status='pending'`, now(), pathID(r, "id"), s.R.ID); err != nil {
		serverError(w, err)
		return
	}
	a.render(w, r, "k_board", a.boardData(s))
}

func (a *App) stock(w http.ResponseWriter, r *http.Request, s *Staff) {
	a.render(w, r, "stock", M{"Staff": s, "Cats": a.menu(s.R.ID), "Page": "stock"})
}

func (a *App) stockToggle(w http.ResponseWriter, r *http.Request, s *Staff) {
	id := pathID(r, "id")
	if err := exec(a.db, `UPDATE menu_items SET is_available=NOT is_available WHERE id=? AND restaurant_id=?`, id, s.R.ID); err != nil {
		serverError(w, err)
		return
	}
	if it, ok := a.item(s.R.ID, id); ok {
		a.render(w, r, "stock_row", M{"It": it, "L": s.Lang})
	}
}
