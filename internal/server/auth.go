package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"bosho/internal/database"
	"bosho/internal/i18n"

	"golang.org/x/crypto/bcrypt"
)

type Staff struct {
	ID                int64
	Name, Phone, Role string
	Email             string // owners only, for now
	EmailVerified     bool
	HasPassword       bool // false for an owner who signed up with Google and never set a password
	R                 Restaurant
	Lang              string // service screens: "en", "bn", "hi" or "ar" (see i18n.StaffLang)
	// Owners work across every branch of their business (docs/plans/multi-branch.md).
	Branches    []Branch // owner only: the business's branches that are not archived, for the switcher
	AllBranches bool     // owner in "All branches" mode; R is then just a branch for the page layout
}

// MultiBranch reports whether this owner has more than one branch to switch between.
func (s *Staff) MultiBranch() bool { return len(s.Branches) > 1 }

func (a *App) staffRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		if a.goInside(w, r) {
			return
		}
		a.render(w, r, "login", M{"Next": safeNext(r.URL.Query().Get("next")), "Done": r.URL.Query().Get("done"), "Google": a.googleOn()})
	})
	mux.HandleFunc("POST /login", a.login)
	mux.HandleFunc("GET /signup", a.signupForm)
	mux.HandleFunc("POST /signup", a.signup)
	mux.HandleFunc("POST /logout", a.logout)
	mux.HandleFunc("GET /staff/lang", a.need(PermAccount, a.staffLang))
	mux.HandleFunc("GET /staff/account", a.need(PermAccount, a.account))
	mux.HandleFunc("POST /staff/account/password", a.need(PermOwnPassword, a.accountPassword))
	mux.HandleFunc("POST /staff/account/logout-all", a.need(PermAccount, a.logoutAll))
	mux.HandleFunc("POST /staff/account/name", a.need(PermOwnName, a.accountName))

	mux.HandleFunc("GET /staff/kitchen", a.need(PermKitchenView, a.kitchen))
	mux.HandleFunc("GET /staff/kitchen/board", a.poll(a.need(PermKitchenView, a.kitchenBoard)))
	// orderAct and itemAct check the permission of each action themselves (orderActPerm, itemActPerm).
	mux.HandleFunc("POST /staff/orders/{id}/{act}", a.auth(a.orderAct))
	mux.HandleFunc("POST /staff/items/{id}/{act}", a.auth(a.itemAct))
	mux.HandleFunc("POST /staff/calls/{id}/done", a.need(PermCallDone, a.callDone))
	mux.HandleFunc("GET /staff/stock", a.need(PermStock, a.stock))
	mux.HandleFunc("POST /staff/stock/{id}/toggle", a.need(PermStock, a.stockToggle))
	mux.HandleFunc("GET /staff/counter", a.need(PermCounterView, a.counter))
	mux.HandleFunc("GET /staff/counter/list", a.poll(a.need(PermCounterView, a.counterList)))
	mux.HandleFunc("GET /staff/sessions/{id}", a.need(PermBillView, a.sessionDetail))
	mux.HandleFunc("POST /staff/sessions/{id}/paid", a.need(PermBillPaid, a.sessionPaid))
	mux.HandleFunc("POST /staff/sessions/{id}/claims/{claim}/decline", a.need(PermBillPaid, a.claimDecline))
	mux.HandleFunc("POST /staff/sessions/{id}/close", a.need(PermBillClose, a.sessionClose))
	mux.HandleFunc("POST /staff/sessions/{id}/discount", a.need(PermBillDiscount, a.sessionDiscount))
	mux.HandleFunc("GET /staff/sessions/{id}/print", a.need(PermBillView, a.sessionPrint))
	mux.HandleFunc("GET /staff/tables", a.need(PermTablesOrder, a.staffTables))
	mux.HandleFunc("POST /staff/tables/{id}/open", a.need(PermTablesOrder, a.staffOpenTable))
}

func (a *App) currentStaff(r *http.Request) *Staff {
	c, err := r.Cookie("bosho_staff")
	if err != nil {
		return nil
	}
	var s Staff
	var homeID, branchID int64
	err = a.db.QueryRow(`SELECT u.id,u.name,u.phone,u.role,COALESCE(u.email,''),u.email_verified_at>0,u.password_set,u.restaurant_id,ss.branch_id
		FROM staff_sessions ss JOIN staff_users u ON u.id=ss.staff_id WHERE ss.token=? AND ss.expires_at>?`, c.Value, now()).
		Scan(&s.ID, &s.Name, &s.Phone, &s.Role, &s.Email, &s.EmailVerified, &s.HasPassword, &homeID, &branchID)
	if err != nil {
		return nil
	}
	// Staff work in their own branch. The owner works in the branch chosen on this login, which
	// must be one of their business's branches; with none chosen and several to choose from,
	// they are in "All branches" mode.
	rid := homeID
	if s.Role == "owner" {
		s.Branches = a.branchesOf(homeID)
		rid = 0
		for _, b := range s.Branches {
			if b.ID == branchID {
				rid = b.ID
			}
		}
		if rid == 0 && len(s.Branches) > 0 {
			rid, s.AllBranches = s.Branches[0].ID, len(s.Branches) > 1
		}
		if rid == 0 {
			rid = homeID
		}
	}
	if err := a.db.QueryRow(`SELECT `+restCols+` FROM restaurants r WHERE r.id=?`, rid).Scan(s.R.dest()...); err != nil {
		return nil
	}
	if s.R.Status == "archived" && s.Role != "owner" {
		return nil // an archived branch's staff can't work
	}
	if !a.cfg.EmailVerify {
		// Email verification is switched off (EMAIL_VERIFY is not 1): treat every email as confirmed,
		// so no banner, no "Send it again" and no waiting. Nothing is written to the database.
		s.EmailVerified = true
	}
	s.Lang = i18n.FromRequest(r, true, s.R.Langs()) // the languages of the restaurant's country
	noteStaffLive(r, &s)                            // a write here concerns this branch's screens (see live.go)
	return &s
}

// auth only checks that someone is logged in. Routes use need, which also checks the permission;
// auth alone is for routes that check a permission per action inside the handler.
func (a *App) auth(h func(http.ResponseWriter, *http.Request, *Staff)) http.HandlerFunc {
	return a.authFor("", h)
}

// authFor is auth for a route that needs perm. An owner in "All branches" mode is asked to pick a
// branch first, unless perm works across branches (allBranchPerms), so no page ever acts on a
// branch the owner did not choose.
func (a *App) authFor(perm string, h func(http.ResponseWriter, *http.Request, *Staff)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := a.currentStaff(r)
		if s == nil {
			// Send them to log in, and back to this page afterwards. A refreshing fragment or a
			// form post comes back to the page it was on.
			if r.Header.Get("HX-Request") != "" {
				w.Header().Set("HX-Redirect", loginURL(pageOf(r.Header.Get("HX-Current-URL"))))
				return
			}
			next := r.URL.RequestURI()
			if r.Method != http.MethodGet {
				next = pageOf(r.Referer())
			}
			http.Redirect(w, r, loginURL(next), http.StatusSeeOther)
			return
		}
		if s.AllBranches && !allBranchPerms[perm] {
			a.pickBranch(w, r, s)
			return
		}
		h(w, r, s)
	}
}

func (a *App) startStaffSession(w http.ResponseWriter, r *http.Request, staffID int64) {
	tok := randToken(24)
	a.db.Exec(`DELETE FROM staff_sessions WHERE expires_at<?`, now())
	a.db.Exec(`INSERT INTO staff_sessions(token,staff_id,expires_at) VALUES(?,?,?)`, tok, staffID, now()+30*86400)
	setCookie(w, r, &http.Cookie{Name: "bosho_staff", Value: tok, MaxAge: 30 * 86400, HttpOnly: true})
}

// goInside sends an already logged-in staff member from the login, signup or home page to the
// page they asked for (?next=) or their role's start page. It reports whether it redirected.
func (a *App) goInside(w http.ResponseWriter, r *http.Request) bool {
	s := a.currentStaff(r)
	if s == nil {
		return false
	}
	to := safeNext(r.URL.Query().Get("next"))
	if to == "" {
		to = staffHome(s.Role)
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
	return true
}

func loginURL(next string) string {
	if next = safeNext(next); next == "" {
		return "/login"
	}
	return "/login?next=" + url.QueryEscape(next)
}

// pageOf turns a full URL from a header (Referer, HX-Current-URL) into a path on this site.
func pageOf(full string) string {
	u, err := url.Parse(full)
	if err != nil {
		return ""
	}
	return u.RequestURI()
}

// safeNext accepts only a path on this site, so ?next= cannot send someone to another website
// after logging in ("//evil.com" and "/\\evil.com" are other sites to a browser).
func safeNext(next string) string {
	// Browsers drop tabs and newlines in a Location and read "\" as "/", so "/\t/evil.com" or
	// "/\\evil.com" would leave the site: any control character or backslash is refused, and the
	// rest must parse as a path on this site (no scheme, no host).
	if strings.ContainsFunc(next, func(c rune) bool { return c < 0x20 || c == 0x7f || c == '\\' }) {
		return ""
	}
	if u, err := url.Parse(next); err != nil || u.Scheme != "" || u.Host != "" || u.User != nil {
		return ""
	}
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || next == "/" || strings.HasPrefix(next, "/login") ||
		strings.HasPrefix(next, "/signup") || strings.HasPrefix(next, "/logout") {
		return ""
	}
	return next
}

// Wrong passwords: after loginTries for one phone number, or loginTriesNet from one network,
// logging in is refused for loginLock.
const (
	loginTries    = 5
	loginTriesNet = 30
	loginLock     = 15 * time.Minute
)

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	phone := clean(r.FormValue("phone"), 20)
	ip, _ := a.clientIP(r)
	phoneKey, ipKey := "login:"+phone, "loginip:"+ip.String()
	m := M{"Phone": phone, "Next": safeNext(r.FormValue("next")), "Google": a.googleOn()}
	if a.limits.count(phoneKey, loginLock) >= loginTries || a.limits.count(ipKey, loginLock) >= loginTriesNet {
		slog.Warn("login locked", "phone", phone, "ip", ip.String())
		w.WriteHeader(http.StatusTooManyRequests)
		m["Err"] = i18n.T(a.pageLang(r), "u_err_locked")
		a.render(w, r, "login", m)
		return
	}
	var id int64
	var hash, role, status string
	err := a.db.QueryRow(`SELECT u.id,u.password_hash,u.role,r.status FROM staff_users u JOIN restaurants r ON r.id=u.restaurant_id WHERE u.phone=?`, phone).Scan(&id, &hash, &role, &status)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(r.FormValue("password"))) != nil {
		a.limits.hit(phoneKey, loginTries, loginLock)
		a.limits.hit(ipKey, loginTriesNet, loginLock)
		m["Err"] = i18n.T(a.pageLang(r), "u_err_wrong")
		a.render(w, r, "login", m)
		return
	}
	a.limits.reset(phoneKey)
	if status == "archived" && role != "owner" {
		m["Err"] = i18n.T(a.pageLang(r), "u_err_archived")
		a.render(w, r, "login", m)
		return
	}
	a.startStaffSession(w, r, id)
	to := safeNext(r.FormValue("next"))
	if to == "" {
		to = staffHome(role)
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// signupForm shows the signup page. After "Sign up with Google" it comes with the name and the
// confirmed email filled in; ?google=off starts again without Google.
func (a *App) signupForm(w http.ResponseWriter, r *http.Request) {
	if a.goInside(w, r) {
		return
	}
	m := M{"Google": a.googleOn()}
	if r.URL.Query().Get("google") == "off" {
		clearGoogleSignup(w, r)
	} else if g, ok := a.googleSignupOf(r); ok && a.googleOn() {
		m["GoogleEmail"], m["Name"] = g.Email, g.Name
	}
	a.render(w, r, "signup", m)
}

func (a *App) signup(w http.ResponseWriter, r *http.Request) {
	rest, name, phone, pass := clean(r.FormValue("restaurant"), 60), clean(r.FormValue("name"), 40), clean(r.FormValue("phone"), 20), r.FormValue("password")
	email := validEmail(r.FormValue("email"))
	m := M{"Restaurant": rest, "Name": name, "Phone": phone, "Email": r.FormValue("email"), "Google": a.googleOn()}
	lang := a.pageLang(r)
	// Signing up with Google: the email is the one Google confirmed, and no password is asked for
	// (Google is their way in; My account lets them set one later).
	g, viaGoogle := a.googleSignupOf(r)
	viaGoogle = viaGoogle && a.googleOn()
	if viaGoogle {
		email, pass = g.Email, ""
		m["GoogleEmail"] = g.Email
	}
	// The sign-up page asks only for what the account needs (restaurant, phone, email, password).
	// The owner's name comes from Google, or starts as "Owner" in their language; they change it on
	// My account.
	if name == "" && viaGoogle {
		name = clean(g.Name, 40)
	}
	if name == "" {
		name = i18n.T(lang, "u_owner_name")
	}
	if rest == "" || len(phone) < 6 || (!viaGoogle && len(pass) < 8) {
		m["Err"] = i18n.T(lang, "u_err_fill")
		if viaGoogle {
			m["Err"] = i18n.T(lang, "u_err_fill_google")
		}
		a.render(w, r, "signup", m)
		return
	}
	if email == "" {
		m["Err"] = i18n.T(lang, "u_err_email")
		a.render(w, r, "signup", m)
		return
	}
	var taken bool
	a.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM staff_users WHERE lower(email)=lower(?))`, email).Scan(&taken)
	if taken {
		m["Err"] = i18n.T(lang, "u_err_email_taken")
		a.render(w, r, "signup", m)
		return
	}
	passwordSet := pass != ""
	if !passwordSet {
		pass = randToken(32) // nobody knows it; Google is their way in until they set one
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	var verifiedAt int64
	if viaGoogle {
		verifiedAt = now()
	}
	tx, err := a.db.Begin()
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	defer tx.Rollback()
	// A new owner starts a business with its first branch (docs/plans/multi-branch.md), on the
	// Free plan with its branch limit (internal/server/plans.go).
	bid, err := database.InsertID(tx, `INSERT INTO businesses(name,plan,max_branches,created_at) VALUES(?,?,?,?)`, rest, freePlan.Key, freePlan.Branches, now())
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	rid, err := database.InsertID(tx, `INSERT INTO restaurants(business_id,name,slug,created_at) VALUES(?,?,?,?)`, bid, rest, randToken(6), now())
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	sid, err := database.InsertID(tx, `INSERT INTO staff_users(restaurant_id,name,phone,email,password_hash,password_set,email_verified_at,role) VALUES(?,?,?,?,?,?,?,'owner')`,
		rid, name, phone, email, string(hash), passwordSet, verifiedAt)
	if err != nil {
		m["Err"] = i18n.T(lang, "u_err_phone_taken")
		a.render(w, r, "signup", m)
		return
	}
	if tx.Commit() != nil {
		http.Error(w, "database error", 500)
		return
	}
	clearGoogleSignup(w, r)
	if a.cfg.EmailVerify && !viaGoogle {
		a.limits.hit(fmt.Sprintf("verifymail:%d", sid), 1, time.Minute)
		a.limits.hit(fmt.Sprintf("verifymailday:%d", sid), 5, 24*time.Hour)
		_ = a.sendLink(r, lang, sid, name, email, "verify") // logged inside; My account offers "send again"
	}
	a.startStaffSession(w, r, sid)
	http.Redirect(w, r, "/owner", http.StatusSeeOther)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("bosho_staff"); err == nil {
		a.db.Exec(`DELETE FROM staff_sessions WHERE token=?`, c.Value)
	}
	setCookie(w, r, &http.Cookie{Name: "bosho_staff", MaxAge: -1, HttpOnly: true})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// staffLang sets the language of the service screens (English when the link names none Bosho
// has) and returns to the page.
func (a *App) staffLang(w http.ResponseWriter, r *http.Request, s *Staff) {
	setLang(w, r, r.URL.Query().Get("l"))
	to := safeNext(r.URL.Query().Get("next"))
	if to == "" {
		to = safeNext(pageOf(r.Referer())) // back to the page the switch was pressed on
	}
	if to == "" || strings.HasPrefix(to, "/staff/lang") {
		to = staffHome(s.Role)
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// account lets any staff member change their own password and log out on every device.
func (a *App) account(w http.ResponseWriter, r *http.Request, s *Staff) {
	q := r.URL.Query()
	a.render(w, r, "staff_account", M{"Staff": s, "Page": "account", "Err": q.Get("err"), "Done": q.Get("done"), "Google": a.googleOn()})
}

// accountName: the owner's own name. Sign-up does not ask for it (it starts as "Owner" or the
// Google account's name), so this is where they put it in.
func (a *App) accountName(w http.ResponseWriter, r *http.Request, s *Staff) {
	name := clean(r.FormValue("name"), 40)
	if name == "" {
		back(w, r, "/staff/account?err=name")
		return
	}
	if name != s.Name {
		a.db.Exec(`UPDATE staff_users SET name=? WHERE id=?`, name, s.ID)
		a.audit(s.R.ID, name, "name changed", s.Name+" → "+name)
	}
	back(w, r, "/staff/account?done=name")
}

func (a *App) accountPassword(w http.ResponseWriter, r *http.Request, s *Staff) {
	// An owner who signed up with Google has no password to type: they set their first one here.
	var hash string
	a.db.QueryRow(`SELECT password_hash FROM staff_users WHERE id=?`, s.ID).Scan(&hash)
	if s.HasPassword && bcrypt.CompareHashAndPassword([]byte(hash), []byte(r.FormValue("current"))) != nil {
		back(w, r, "/staff/account?err=current")
		return
	}
	pass := r.FormValue("password")
	if len(pass) < 8 {
		back(w, r, "/staff/account?err=short")
		return
	}
	newHash, _ := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	// The new password ends every other login; this browser stays logged in.
	cur, _ := r.Cookie("bosho_staff")
	err := a.inTx(func(q database.Querier) error {
		if err := exec(q, `UPDATE staff_users SET password_hash=?, password_set=TRUE WHERE id=?`, string(newHash), s.ID); err != nil {
			return err
		}
		return exec(q, `DELETE FROM staff_sessions WHERE staff_id=? AND token!=?`, s.ID, cur.Value)
	})
	if err != nil {
		serverError(w, err)
		return
	}
	a.audit(s.R.ID, s.Name, "password changed", s.Name)
	back(w, r, "/staff/account?done=password")
}

// logoutAll ends every login of this staff member, on every phone and tablet, including this one.
func (a *App) logoutAll(w http.ResponseWriter, r *http.Request, s *Staff) {
	if err := exec(a.db, `DELETE FROM staff_sessions WHERE staff_id=?`, s.ID); err != nil {
		serverError(w, err)
		return
	}
	setCookie(w, r, &http.Cookie{Name: "bosho_staff", MaxAge: -1, HttpOnly: true})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
