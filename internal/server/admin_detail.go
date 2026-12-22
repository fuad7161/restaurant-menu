package server

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"bosho/internal/database"
)

// The platform admin's view of one business: its plan (set here by hand until there is online
// payment), owner, branches with their numbers, staff, owner activity and each branch's menu.
// Nothing here shows a password, a password hash or a guest's details.

type adminBranchRow struct {
	ID                                  int64
	Label, Code, Status, Address, Phone string
	Created                             int64
	Dishes, Cats, Tables, Staff         int
	OrdersToday, Orders30, Orders       int
	SalesToday, Sales30, Sales          int64 // poisha, paid bills only
	LastOrder                           int64
	Reviews                             int
	Rating                              float64 // average overall rating, 0 when there are none
}

type adminStaffRow struct {
	Name, Role, Phone, Email, Branch string
	Verified, PasswordSet            bool
}

type adminActRow struct {
	At                          int64
	Branch, Who, Action, Detail string
}

type adminAuditRow struct {
	Who, Action, Detail string
	At                  int64
}

func (a *App) adminBusiness(w http.ResponseWriter, r *http.Request, ad *Admin) {
	id := pathID(r, "id")
	biz := database.List(a.db, adminBizSQL+` WHERE b.id=?`, scanAdminBiz, a.dayStart(), id)
	if len(biz) == 0 {
		http.NotFound(w, r)
		return
	}
	var tagline, color, logo string
	a.db.QueryRow(`SELECT tagline,brand_color,logo FROM businesses WHERE id=?`, id).Scan(&tagline, &color, &logo)
	today, month := a.dayStart(), a.dayStart()-29*86400
	branches := database.List(a.db, `SELECT r.id,CASE WHEN r.branch_name!='' THEN r.branch_name ELSE r.name END,r.branch_code,r.status,r.address,r.phone,r.created_at,
		(SELECT COUNT(*) FROM menu_items m WHERE m.restaurant_id=r.id AND NOT m.deleted),
		(SELECT COUNT(*) FROM menu_categories c WHERE c.restaurant_id=r.id),
		(SELECT COUNT(*) FROM tables t WHERE t.restaurant_id=r.id AND t.is_active),
		(SELECT COUNT(*) FROM staff_users u WHERE u.restaurant_id=r.id AND u.role!='owner'),
		(SELECT COUNT(*) FROM orders x WHERE x.restaurant_id=r.id AND x.placed_at>=?),
		(SELECT COUNT(*) FROM orders x WHERE x.restaurant_id=r.id AND x.placed_at>=?),
		(SELECT COUNT(*) FROM orders x WHERE x.restaurant_id=r.id),
		(SELECT COALESCE(SUM(p.amount),0)::BIGINT FROM payments p WHERE p.restaurant_id=r.id AND p.created_at>=?),
		(SELECT COALESCE(SUM(p.amount),0)::BIGINT FROM payments p WHERE p.restaurant_id=r.id AND p.created_at>=?),
		(SELECT COALESCE(SUM(p.amount),0)::BIGINT FROM payments p WHERE p.restaurant_id=r.id),
		(SELECT COALESCE(MAX(x.placed_at),0) FROM orders x WHERE x.restaurant_id=r.id),
		(SELECT COUNT(*) FROM reviews v WHERE v.restaurant_id=r.id AND v.menu_item_id IS NULL),
		(SELECT COALESCE(AVG(v.rating),0)::FLOAT8 FROM reviews v WHERE v.restaurant_id=r.id AND v.menu_item_id IS NULL)
		FROM restaurants r WHERE r.business_id=? ORDER BY r.status='archived',r.sort_order,r.id`,
		func(rs *sql.Rows, b *adminBranchRow) error {
			return rs.Scan(&b.ID, &b.Label, &b.Code, &b.Status, &b.Address, &b.Phone, &b.Created, &b.Dishes, &b.Cats, &b.Tables, &b.Staff,
				&b.OrdersToday, &b.Orders30, &b.Orders, &b.SalesToday, &b.Sales30, &b.Sales, &b.LastOrder, &b.Reviews, &b.Rating)
		}, today, month, today, month, id)
	var total adminBranchRow
	var ratingSum float64
	for _, b := range branches {
		total.Dishes += b.Dishes
		total.Cats += b.Cats
		total.Tables += b.Tables
		total.Staff += b.Staff
		total.OrdersToday += b.OrdersToday
		total.Orders30 += b.Orders30
		total.Orders += b.Orders
		total.SalesToday += b.SalesToday
		total.Sales30 += b.Sales30
		total.Sales += b.Sales
		total.LastOrder = max(total.LastOrder, b.LastOrder)
		total.Reviews += b.Reviews
		ratingSum += b.Rating * float64(b.Reviews)
	}
	if total.Reviews > 0 {
		total.Rating = ratingSum / float64(total.Reviews)
	}
	staff := database.List(a.db, `SELECT u.name,u.role,u.phone,COALESCE(u.email,''),u.email_verified_at>0,u.password_set,
		CASE WHEN r.branch_name!='' THEN r.branch_name ELSE r.name END
		FROM staff_users u JOIN restaurants r ON r.id=u.restaurant_id WHERE r.business_id=?
		ORDER BY u.role!='owner',r.sort_order,r.id,u.role,u.name`,
		func(rs *sql.Rows, x *adminStaffRow) error {
			return rs.Scan(&x.Name, &x.Role, &x.Phone, &x.Email, &x.Verified, &x.PasswordSet, &x.Branch)
		}, id)
	activity := database.List(a.db, `SELECT l.created_at,CASE WHEN r.branch_name!='' THEN r.branch_name ELSE r.name END,l.staff_name,l.action,l.detail
		FROM audit_log l JOIN restaurants r ON r.id=l.restaurant_id WHERE r.business_id=? ORDER BY l.id DESC LIMIT 50`,
		func(rs *sql.Rows, x *adminActRow) error {
			return rs.Scan(&x.At, &x.Branch, &x.Who, &x.Action, &x.Detail)
		}, id)
	log := database.List(a.db, `SELECT a.email,l.action,l.detail,l.created_at FROM admin_audit l JOIN admins a ON a.id=l.admin_id
		WHERE l.business_id=? ORDER BY l.id DESC LIMIT 50`,
		func(rs *sql.Rows, x *adminAuditRow) error { return rs.Scan(&x.Who, &x.Action, &x.Detail, &x.At) }, id)
	b := biz[0]
	untilField := ""
	if b.PlanUntil > 0 {
		untilField = time.Unix(b.PlanUntil-1, 0).In(a.loc).Format("2006-01-02")
	}
	q := r.URL.Query()
	a.render(w, r, "admin_business", M{"Admin": ad, "B": b, "Tagline": tagline, "Color": color, "Logo": logo,
		"Branches": branches, "Total": total, "Staff": staff, "Activity": activity, "Log": log,
		"Plans": plans, "FreePlan": freePlan, "PlanEnd": a.planDay(b.PlanUntil), "UntilField": untilField,
		"MinDay":      time.Now().In(a.loc).Format("2006-01-02"),
		"EmailVerify": a.cfg.EmailVerify, "Saved": q.Get("saved") != "", "Err": q.Get("err")})
}

// adminSetPlan sets a business's plan and its last paid day (empty: no end date; ignored for
// Free). Changing the plan also sets the branch limit to the new plan's; renewing the same plan
// keeps the limit, so a limit the admin raised by hand stays. A note (for example the payment's
// transaction id) goes into the admin log with the change.
func (a *App) adminSetPlan(w http.ResponseWriter, r *http.Request, ad *Admin) {
	id := pathID(r, "id")
	page := fmt.Sprintf("/admin/businesses/%d", id)
	fail := func(msg string) { http.Redirect(w, r, page+"?err="+urlQuery(msg)+"#plan", http.StatusSeeOther) }
	p, ok := planByKey(r.FormValue("plan"))
	if !ok {
		fail("Choose a plan.")
		return
	}
	var until int64
	if d := strings.TrimSpace(r.FormValue("until")); d != "" && p.Key != freePlan.Key {
		u, err := a.parsePlanDay(d)
		switch {
		case err != nil:
			fail("The paid-until day is not a date.")
			return
		case u <= now():
			fail("That day has passed. Choose a later day, or leave it empty for no end date.")
			return
		case u > now()+5*366*86400:
			fail("The paid-until day can be at most 5 years ahead.")
			return
		}
		until = u
	}
	note := clean(r.FormValue("note"), 200)
	var oldKey string
	var oldUntil int64
	var oldMax, newMax int
	changed := false
	err := a.inTx(func(q database.Querier) error {
		if err := q.QueryRow(`SELECT plan,plan_until,max_branches FROM businesses WHERE id=? FOR UPDATE`, id).Scan(&oldKey, &oldUntil, &oldMax); err != nil {
			return err
		}
		newMax = oldMax
		if oldKey != p.Key {
			newMax = p.Branches
		}
		if oldKey == p.Key && oldUntil == until {
			return nil
		}
		changed = true
		return exec(q, `UPDATE businesses SET plan=?,plan_until=?,max_branches=? WHERE id=?`, p.Key, until, newMax, id)
	})
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	if !changed && note == "" {
		http.Redirect(w, r, page+"?saved=1#plan", http.StatusSeeOther)
		return
	}
	old, _ := planByKey(oldKey)
	detail := planLabel(old.Name, a.planDay(oldUntil)) + " → " + planLabel(p.Name, a.planDay(until))
	if !changed {
		detail = "no change: " + planLabel(p.Name, a.planDay(until))
	}
	if newMax != oldMax {
		detail += "; branch limit " + limitText(oldMax) + " → " + limitText(newMax)
	}
	if note != "" {
		detail += "; note: " + note
	}
	a.adminAudit(ad, id, "plan", detail)
	http.Redirect(w, r, page+"?saved=1#plan", http.StatusSeeOther)
}

func planLabel(name, until string) string {
	if until == "" {
		return name
	}
	return name + " until " + until
}

// adminMenu shows one branch's menu as the owner sees it, read only.
func (a *App) adminMenu(w http.ResponseWriter, r *http.Request, ad *Admin) {
	id, rid := pathID(r, "id"), pathID(r, "rid")
	var biz, label, status string
	if err := a.db.QueryRow(`SELECT b.name,CASE WHEN r.branch_name!='' THEN r.branch_name ELSE r.name END,r.status
		FROM restaurants r JOIN businesses b ON b.id=r.business_id WHERE r.id=? AND r.business_id=?`, rid, id).Scan(&biz, &label, &status); err != nil {
		http.NotFound(w, r)
		return
	}
	cats := a.menu(rid)
	n := 0
	for _, c := range cats {
		n += len(c.Items)
	}
	a.render(w, r, "admin_menu", M{"Admin": ad, "BizID": id, "Business": biz, "Branch": label, "Status": status, "Cats": cats, "Dishes": n})
}
