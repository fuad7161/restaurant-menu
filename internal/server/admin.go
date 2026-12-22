package server

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"math/big"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"bosho/internal/database"
	"bosho/internal/i18n"
	bmail "bosho/internal/mail"
)

// The platform admin panel, first part (docs/plans/multi-branch.md, step 7): admins log in with
// email, password and a 6-digit code sent to that email, list the businesses, and set each
// business's branch limit and email verification. Admin logins are separate from restaurant
// logins: their own table, cookie and session, so a restaurant login never opens /admin.

const (
	adminSessionTTL = 12 * time.Hour
	adminCodeTTL    = 10 * time.Minute
	adminCodeTries  = 5
	maxBranchLimit  = 100
)

type Admin struct {
	ID    int64
	Email string
}

func (a *App) adminRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /admin/login", func(w http.ResponseWriter, r *http.Request) {
		if a.currentAdmin(r) != nil {
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
			return
		}
		a.render(w, r, "admin_login", M{})
	})
	mux.HandleFunc("POST /admin/login", a.adminLogin)
	mux.HandleFunc("GET /admin/code", func(w http.ResponseWriter, r *http.Request) { a.render(w, r, "admin_code", M{}) })
	mux.HandleFunc("POST /admin/code", a.adminCode)
	mux.HandleFunc("POST /admin/logout", a.adminLogout)
	mux.HandleFunc("GET /admin", a.admin(a.adminHome))
	mux.HandleFunc("GET /admin/businesses/{id}", a.admin(a.adminBusiness))
	mux.HandleFunc("POST /admin/businesses/{id}/branches", a.admin(a.adminSetBranches))
	mux.HandleFunc("POST /admin/businesses/{id}/verify", a.admin(a.adminSetVerify))
	mux.HandleFunc("POST /admin/businesses/{id}/plan", a.admin(a.adminSetPlan))
	mux.HandleFunc("GET /admin/businesses/{id}/menu/{rid}", a.admin(a.adminMenu))
	a.outreachRoutes(mux)
}

// CreateAdmin adds a platform admin, or sets a new password for an existing one. It is run from
// the command line (bosho create-admin), never from the web.
func CreateAdmin(db *database.DB, email, password string) error {
	if validEmail(email) == "" {
		return errors.New("not an email address")
	}
	if len(password) < 12 {
		return errors.New("the password needs at least 12 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	res, err := db.Exec(`UPDATE admins SET password_hash=? WHERE lower(email)=lower(?)`, string(hash), email)
	if rows(res, err) == 1 {
		_, err = db.Exec(`DELETE FROM admin_sessions WHERE admin_id=(SELECT id FROM admins WHERE lower(email)=lower(?))`, email)
		return err
	}
	_, err = db.Exec(`INSERT INTO admins(email,password_hash,created_at) VALUES(?,?,?)`, email, string(hash), now())
	return err
}

func (a *App) currentAdmin(r *http.Request) *Admin {
	c, err := r.Cookie("bosho_admin")
	if err != nil {
		return nil
	}
	var ad Admin
	if a.db.QueryRow(`SELECT a.id,a.email FROM admin_sessions s JOIN admins a ON a.id=s.admin_id WHERE s.token=? AND s.expires_at>?`,
		tokenHash(c.Value), now()).Scan(&ad.ID, &ad.Email) != nil {
		return nil
	}
	return &ad
}

// admin wraps an admin page: without an admin login it goes to /admin/login.
func (a *App) admin(h func(http.ResponseWriter, *http.Request, *Admin)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ad := a.currentAdmin(r)
		if ad == nil {
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		h(w, r, ad)
	}
}

func (a *App) adminAudit(ad *Admin, bid int64, action, detail string) {
	if _, err := a.db.Exec(`INSERT INTO admin_audit(admin_id,business_id,action,detail,created_at) VALUES(?,?,?,?,?)`, ad.ID, bid, action, clean(detail, 400), now()); err != nil {
		slog.Error("admin audit not written", "action", action, "business", bid, "err", err)
	}
}

// adminLogin checks the email and password, then emails a 6-digit code. Wrong passwords count
// per email and per network, like the staff login.
func (a *App) adminLogin(w http.ResponseWriter, r *http.Request) {
	email := clean(r.FormValue("email"), 120)
	ip, _ := a.clientIP(r)
	emailKey, ipKey := "adminlogin:"+strings.ToLower(email), "adminloginip:"+ip.String()
	m := M{"Email": email}
	lang := a.pageLang(r)
	if a.limits.count(emailKey, loginLock) >= loginTries || a.limits.count(ipKey, loginLock) >= loginTries*2 {
		slog.Warn("admin login locked", "email", email, "ip", ip.String())
		w.WriteHeader(http.StatusTooManyRequests)
		m["Err"] = i18n.T(lang, "a_err_locked")
		a.render(w, r, "admin_login", m)
		return
	}
	var id int64
	var hash, to string
	err := a.db.QueryRow(`SELECT id,password_hash,email FROM admins WHERE lower(email)=lower(?)`, email).Scan(&id, &hash, &to)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(r.FormValue("password"))) != nil {
		a.limits.hit(emailKey, loginTries, loginLock)
		a.limits.hit(ipKey, loginTries*2, loginLock)
		slog.Warn("admin login failed", "email", email, "ip", ip.String())
		m["Err"] = i18n.T(lang, "a_err_wrong")
		a.render(w, r, "admin_login", m)
		return
	}
	a.limits.reset(emailKey)
	code := sixDigits()
	pending := randToken(24)
	err = a.inTx(func(q database.Querier) error {
		if err := exec(q, `DELETE FROM admin_codes WHERE admin_id=? OR expires_at<?`, id, now()); err != nil {
			return err
		}
		return exec(q, `INSERT INTO admin_codes(pending,admin_id,code_hash,expires_at) VALUES(?,?,?,?)`,
			tokenHash(pending), id, tokenHash(code), now()+int64(adminCodeTTL.Seconds()))
	})
	if err != nil {
		serverError(w, err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := a.mail.Send(ctx, adminCodeEmail(to, code)); err != nil {
		slog.Error("admin code not sent", "admin", id, "err", err)
		m["Err"] = i18n.T(lang, "a_err_mail")
		a.render(w, r, "admin_login", m)
		return
	}
	setCookie(w, r, &http.Cookie{Name: "bosho_admin_pending", Value: pending, MaxAge: int(adminCodeTTL.Seconds()), HttpOnly: true})
	http.Redirect(w, r, "/admin/code", http.StatusSeeOther)
}

// adminCode checks the emailed code. Five wrong codes end that try; the admin starts over.
func (a *App) adminCode(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("bosho_admin_pending")
	if err != nil {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}
	var id int64
	var codeHash string
	var tries int
	err = a.db.QueryRow(`SELECT admin_id,code_hash,tries FROM admin_codes WHERE pending=? AND expires_at>?`, tokenHash(c.Value), now()).Scan(&id, &codeHash, &tries)
	if err != nil || tries >= adminCodeTries {
		a.render(w, r, "admin_login", M{"Err": i18n.T(a.pageLang(r), "a_err_expired")})
		return
	}
	code := strings.TrimSpace(r.FormValue("code"))
	if subtle.ConstantTimeCompare([]byte(tokenHash(code)), []byte(codeHash)) != 1 {
		// The wrong guess must count: without the count the code could be guessed without limit.
		if _, err := a.db.Exec(`UPDATE admin_codes SET tries=tries+1 WHERE pending=?`, tokenHash(c.Value)); err != nil {
			slog.Error("admin code tries not counted", "err", err)
			http.Error(w, "try again", http.StatusServiceUnavailable)
			return
		}
		a.render(w, r, "admin_code", M{"Err": i18n.T(a.pageLang(r), "a_err_code")})
		return
	}
	tok := randToken(24)
	err = a.inTx(func(q database.Querier) error {
		if err := exec(q, `DELETE FROM admin_codes WHERE admin_id=?`, id); err != nil {
			return err
		}
		exec(q, `DELETE FROM admin_sessions WHERE expires_at<?`, now())
		return exec(q, `INSERT INTO admin_sessions(token,admin_id,expires_at) VALUES(?,?,?)`, tokenHash(tok), id, now()+int64(adminSessionTTL.Seconds()))
	})
	if err != nil {
		serverError(w, err)
		return
	}
	setCookie(w, r, &http.Cookie{Name: "bosho_admin_pending", MaxAge: -1, HttpOnly: true})
	setCookie(w, r, &http.Cookie{Name: "bosho_admin", Value: tok, MaxAge: int(adminSessionTTL.Seconds()), HttpOnly: true})
	slog.Info("admin logged in", "admin", id)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (a *App) adminLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("bosho_admin"); err == nil {
		a.db.Exec(`DELETE FROM admin_sessions WHERE token=?`, tokenHash(c.Value))
	}
	setCookie(w, r, &http.Cookie{Name: "bosho_admin", MaxAge: -1, HttpOnly: true})
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

func sixDigits() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%06d", n.Int64())
}

func adminCodeEmail(to, code string) bmail.Message {
	text := fmt.Sprintf("Your Bosho admin login code is %s\n\nIt works once and expires in 10 minutes. If you did not just log in, change your admin password.\n", code)
	body := fmt.Sprintf(`<div style="font-family:system-ui,sans-serif;max-width:480px;margin:auto;padding:24px;color:#1d1d1f">
<p style="font-size:20px;font-weight:700;margin:0 0 16px">Bosho admin</p>
<p>Your login code:</p><p style="font-size:32px;font-weight:700;letter-spacing:6px">%s</p>
<p style="color:#666;font-size:14px">It works once and expires in 10 minutes. If you did not just log in, change your admin password.</p></div>`, html.EscapeString(code))
	return bmail.Message{To: to, Subject: "Bosho admin login code", HTML: body, Text: text}
}

type adminBizRow struct {
	ID                        int64
	Name, Owner, Phone, Email string
	Verified                  bool
	Branches, Max             int
	Created                   int64
	OrdersToday, Orders       int
	Verify                    string // global | required | off, or "mixed" when its branches differ
	PlanKey                   string // free | pro | business, as the admin set it
	PlanUntil                 int64  // end of the last paid day; 0 = no end date
	Dishes                    int    // dishes in use (branches not archived)
	LastActive                int64  // the newest order or activity log entry; 0 = none
	GoogleOnly                bool   // the owner signed up with Google and has set no password
}

// Plan is the plan the admin set (shown even when its paid time is over; see PlanEnded).
func (x adminBizRow) Plan() Plan {
	if p, ok := planByKey(x.PlanKey); ok {
		return p
	}
	return freePlan
}

// PlanEnded reports whether a paid plan's last paid day has passed, so Free limits apply.
func (x adminBizRow) PlanEnded() bool {
	return x.PlanKey != freePlan.Key && planEnded(x.PlanUntil, now())
}

// DishLimit is the dish limit in force now; 0 = no limit.
func (x adminBizRow) DishLimit() int {
	if x.PlanEnded() {
		return freePlan.Dishes
	}
	return x.Plan().Dishes
}

// adminBizSQL lists businesses with their owner and counts; add a WHERE on b and the arguments.
const adminBizSQL = `SELECT b.id,b.name,COALESCE(o.name,''),COALESCE(o.phone,''),COALESCE(o.email,''),COALESCE(o.email_verified_at>0,false),
	(SELECT COUNT(*) FROM restaurants r WHERE r.business_id=b.id AND r.status!='archived'),b.max_branches,b.created_at,
	(SELECT COUNT(*) FROM orders x JOIN restaurants r ON r.id=x.restaurant_id WHERE r.business_id=b.id AND x.placed_at>=?),
	(SELECT COUNT(*) FROM orders x JOIN restaurants r ON r.id=x.restaurant_id WHERE r.business_id=b.id),
	(SELECT CASE WHEN COUNT(DISTINCT r.verify_email)=1 THEN MIN(r.verify_email) ELSE 'mixed' END FROM restaurants r WHERE r.business_id=b.id),
	b.plan,b.plan_until,
	(SELECT COUNT(*) FROM menu_items m JOIN restaurants r ON r.id=m.restaurant_id WHERE r.business_id=b.id AND r.status!='archived' AND NOT m.deleted),
	GREATEST((SELECT COALESCE(MAX(x.placed_at),0) FROM orders x JOIN restaurants r ON r.id=x.restaurant_id WHERE r.business_id=b.id),
		(SELECT COALESCE(MAX(l.created_at),0) FROM audit_log l JOIN restaurants r ON r.id=l.restaurant_id WHERE r.business_id=b.id)),
	COALESCE(NOT o.password_set,false)
	FROM businesses b LEFT JOIN LATERAL (SELECT u.name,u.phone,u.email,u.email_verified_at,u.password_set FROM staff_users u JOIN restaurants r ON r.id=u.restaurant_id
		WHERE r.business_id=b.id AND u.role='owner' ORDER BY u.id LIMIT 1) o ON true`

func scanAdminBiz(rs *sql.Rows, x *adminBizRow) error {
	return rs.Scan(&x.ID, &x.Name, &x.Owner, &x.Phone, &x.Email, &x.Verified, &x.Branches, &x.Max, &x.Created, &x.OrdersToday, &x.Orders, &x.Verify,
		&x.PlanKey, &x.PlanUntil, &x.Dishes, &x.LastActive, &x.GoogleOnly)
}

// adminHome lists every business, newest first, optionally searched by name, owner, phone or
// email, and filtered by plan: free, pro, business, ended (a paid plan past its last paid day) or
// full (at the dish limit now).
func (a *App) adminHome(w http.ResponseWriter, r *http.Request, ad *Admin) {
	q := clean(r.URL.Query().Get("q"), 60)
	plan := r.URL.Query().Get("plan")
	var conds []string
	args := []any{a.dayStart()}
	if q != "" {
		conds = append(conds, `(b.name ILIKE ? OR o.name ILIKE ? OR o.phone LIKE ? OR o.email ILIKE ?)`)
		like := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(q) + "%"
		args = append(args, like, like, like, like)
	}
	switch plan {
	case "free", "pro", "business":
		conds = append(conds, `b.plan=?`)
		args = append(args, plan)
	case "ended":
		conds = append(conds, `b.plan!='free' AND b.plan_until>0 AND b.plan_until<=?`)
		args = append(args, now())
	case "full":
		conds = append(conds, `(b.plan='free' OR (b.plan_until>0 AND b.plan_until<=?)) AND (`+strings.ReplaceAll(liveDishesSQL, "r.business_id=?", "r.business_id=b.id")+`)>=?`)
		args = append(args, now(), freePlan.Dishes)
	default:
		plan = ""
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	rows := database.List(a.db, adminBizSQL+where+` ORDER BY b.id DESC LIMIT 500`, scanAdminBiz, args...)
	var businesses, branches, pro, biz, ended int
	a.db.QueryRow(`SELECT (SELECT COUNT(*) FROM businesses),(SELECT COUNT(*) FROM restaurants WHERE status!='archived'),
		(SELECT COUNT(*) FROM businesses WHERE plan='pro'),(SELECT COUNT(*) FROM businesses WHERE plan='business'),
		(SELECT COUNT(*) FROM businesses WHERE plan!='free' AND plan_until>0 AND plan_until<=?)`, now()).Scan(&businesses, &branches, &pro, &biz, &ended)
	a.render(w, r, "admin_home", M{"Admin": ad, "Rows": rows, "Q": q, "PlanFilter": plan, "Businesses": businesses, "BranchCount": branches,
		"Pro": pro, "BusinessPlan": biz, "Ended": ended, "Free": businesses - pro - biz, "EmailVerify": a.cfg.EmailVerify})
}

// adminSetBranches sets how many branches (not archived) the business may have; an empty field
// means no limit (stored as 0). A lower limit never closes branches that are already in use; it
// only stops new ones.
func (a *App) adminSetBranches(w http.ResponseWriter, r *http.Request, ad *Admin) {
	id := pathID(r, "id")
	page := fmt.Sprintf("/admin/businesses/%d", id)
	var n int
	if v := strings.TrimSpace(r.FormValue("max_branches")); v != "" {
		if _, err := fmt.Sscan(v, &n); err != nil || n < 1 || n > maxBranchLimit {
			http.Redirect(w, r, page+"?err="+urlQuery(fmt.Sprintf(i18n.T(a.pageLang(r), "a_err_limit"), maxBranchLimit)), http.StatusSeeOther)
			return
		}
	}
	var old int
	if a.db.QueryRow(`SELECT max_branches FROM businesses WHERE id=?`, id).Scan(&old) != nil {
		http.NotFound(w, r)
		return
	}
	if old != n {
		if err := exec(a.db, `UPDATE businesses SET max_branches=? WHERE id=?`, n, id); err != nil {
			serverError(w, err)
			return
		}
		a.adminAudit(ad, id, "branch limit", limitText(old)+" → "+limitText(n))
	}
	http.Redirect(w, r, page+"?saved=1", http.StatusSeeOther)
}

// limitText is a stored branch limit for the admin log: the number, or "no limit" for 0.
func limitText(n int) string {
	if n == 0 {
		return "no limit"
	}
	return fmt.Sprint(n)
}

// adminSetVerify sets email verification for every branch of the business: global (follow
// EMAIL_VERIFY), required or off.
func (a *App) adminSetVerify(w http.ResponseWriter, r *http.Request, ad *Admin) {
	id, v := pathID(r, "id"), r.FormValue("verify")
	if v != "global" && v != "required" && v != "off" {
		http.Error(w, "unknown setting", http.StatusBadRequest)
		return
	}
	var old string
	if a.db.QueryRow(`SELECT CASE WHEN COUNT(DISTINCT verify_email)=1 THEN MIN(verify_email) ELSE 'mixed' END FROM restaurants WHERE business_id=? HAVING COUNT(*)>0`, id).Scan(&old) != nil {
		http.NotFound(w, r)
		return
	}
	if old != v {
		if err := exec(a.db, `UPDATE restaurants SET verify_email=? WHERE business_id=?`, v, id); err != nil {
			serverError(w, err)
			return
		}
		a.adminAudit(ad, id, "email verification", old+" → "+v)
	}
	http.Redirect(w, r, fmt.Sprintf("/admin/businesses/%d?saved=1", id), http.StatusSeeOther)
}
