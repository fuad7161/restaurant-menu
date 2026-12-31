package server

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"bosho/internal/database"
	"bosho/internal/i18n"
	"bosho/internal/money"
)

// Paying to the restaurant's own bKash, Nagad or Bangla QR account. No money moves through Bosho
// and nothing is checked with the payment company: the guest pays in their own app and sends the
// transaction id (a claim), and staff confirm it after seeing the money in the merchant account.

// payMethods are the methods an owner can set up, in the order they are shown.
var payMethods = []string{"bkash", "nagad", "bangla_qr"}

// paidMethods are the methods a payment can be recorded with.
var paidMethods = set("cash", "bkash", "nagad", "bangla_qr", "card")

type payAccount struct {
	Method                   string
	Enabled, OnPhone, OnBill bool
	Number, QR               string
}

// Wallet reports whether the method has a number to pay to; Bangla QR has only the picture.
func (p payAccount) Wallet() bool { return p.Method != "bangla_qr" }

// payAccounts returns every method, set up or not.
func (a *App) payAccounts(rid int64) ([]payAccount, error) {
	rows, err := database.ListErr(a.db, `SELECT method,enabled,number,qr,on_phone,on_bill FROM payment_accounts WHERE restaurant_id=?`,
		func(r *sql.Rows, p *payAccount) error {
			return r.Scan(&p.Method, &p.Enabled, &p.Number, &p.QR, &p.OnPhone, &p.OnBill)
		}, rid)
	out := make([]payAccount, len(payMethods))
	for i, m := range payMethods {
		out[i] = payAccount{Method: m, OnPhone: m != "bangla_qr", OnBill: m == "bangla_qr"}
		for _, p := range rows {
			if p.Method == m {
				out[i] = p
			}
		}
	}
	return out, err
}

// phoneAccounts are the accounts a guest can pay to from their phone.
func (a *App) phoneAccounts(rid int64) []payAccount {
	all, _ := a.payAccounts(rid)
	var out []payAccount
	for _, p := range all {
		if p.Enabled && p.OnPhone && p.Number != "" {
			out = append(out, p)
		}
	}
	return out
}

// billAccounts are the accounts whose QR shows at the counter and on the printed bill.
func (a *App) billAccounts(rid int64) []payAccount {
	all, _ := a.payAccounts(rid)
	var out []payAccount
	for _, p := range all {
		if p.Enabled && p.OnBill && p.QR != "" {
			out = append(out, p)
		}
	}
	return out
}

type payClaim struct {
	ID                         int64
	Method, Trx, Guest, Status string
	Amount, At                 int64
}

// lastClaim is the group's newest claim; ID 0 when there is none.
func lastClaim(q database.Querier, sid int64) payClaim {
	var c payClaim
	q.QueryRow(`SELECT id,method,trx_id,guest_name,status,amount,created_at FROM payment_claims WHERE session_id=? ORDER BY id DESC LIMIT 1`, sid).
		Scan(&c.ID, &c.Method, &c.Trx, &c.Guest, &c.Status, &c.Amount, &c.At)
	return c
}

// ---------- guest ----------

func (a *App) gPay(w http.ResponseWriter, r *http.Request) {
	if c, ok := a.joined(w, r); ok {
		a.payPage(w, r, c, r.URL.Query().Get("m"), "", "")
	}
}

// payPage shows the amount, the merchant number and the transaction id form. There is nothing to
// pay on a settled or empty bill, or while a claim waits for staff: then it goes back to the orders.
func (a *App) payPage(w http.ResponseWriter, r *http.Request, c *gctx, method, trx, errKey string) {
	accounts, bill := a.phoneAccounts(c.R.ID), a.bill(c.S.ID, c.R)
	if c.S.Status == "paid" || len(accounts) == 0 || bill.Total <= 0 || lastClaim(a.db, c.S.ID).Status == "pending" {
		http.Redirect(w, r, c.url("/orders"), http.StatusSeeOther)
		return
	}
	pick := accounts[0]
	for _, p := range accounts {
		if p.Method == method {
			pick = p
		}
	}
	m := c.data()
	m["Accounts"], m["P"], m["Bill"], m["Trx"] = accounts, pick, bill, trx
	if errKey != "" {
		m["Err"] = i18n.T(c.Lang, errKey)
	}
	a.render(w, r, "guest_pay", m)
}

var trxPattern = regexp.MustCompile(`^[A-Z0-9]{6,20}$`)

// gPayClaim records "I have paid" with the transaction id and asks for the bill, so no more orders
// change the total while staff check.
func (a *App) gPayClaim(w http.ResponseWriter, r *http.Request) {
	c, ok := a.joined(w, r)
	if !ok {
		return
	}
	method := r.FormValue("method")
	typed := clean(r.FormValue("trx"), 40)
	trx := strings.ToUpper(strings.Join(strings.Fields(typed), ""))
	offered := false
	for _, p := range a.phoneAccounts(c.R.ID) {
		offered = offered || p.Method == method
	}
	if !offered {
		http.Redirect(w, r, c.url("/orders"), http.StatusSeeOther)
		return
	}
	if !trxPattern.MatchString(trx) {
		a.payPage(w, r, c, method, typed, "p_err_trx")
		return
	}
	shown, _ := strconv.ParseInt(r.FormValue("total"), 10, 64)
	errKey := ""
	err := a.inTx(func(q database.Querier) error {
		// The same lock as placing an order and taking the payment, so the total can't move.
		var locked int64
		if q.QueryRow(`SELECT id FROM table_sessions WHERE id=? AND status IN ('open','bill_requested') FOR UPDATE`, c.S.ID).Scan(&locked) != nil {
			return nil // paid or closed meanwhile
		}
		if lastClaim(q, c.S.ID).Status == "pending" {
			return nil // a second tap, or a friend was faster
		}
		total := billIn(q, c.S.ID, c.R).Total
		if total <= 0 || total != shown {
			errKey = "p_err_changed"
			return nil
		}
		res, err := q.Exec(`INSERT INTO payment_claims(restaurant_id,session_id,method,trx_id,amount,guest_name,created_at) VALUES(?,?,?,?,?,?,?)
			ON CONFLICT DO NOTHING`, c.R.ID, c.S.ID, method, trx, total, c.G.Name, now())
		if err != nil {
			return err
		}
		if rows(res, err) != 1 {
			errKey = "p_err_used"
			return nil
		}
		return exec(q, `UPDATE table_sessions SET status='bill_requested' WHERE id=?`, c.S.ID)
	})
	if err != nil {
		serverError(w, err)
		return
	}
	if errKey != "" {
		a.payPage(w, r, c, method, trx, errKey)
		return
	}
	http.Redirect(w, r, c.url("/orders"), http.StatusSeeOther)
}

// ---------- counter ----------

// claimDecline is "Not received": the bill stays open and the guest is told to check the id.
func (a *App) claimDecline(w http.ResponseWriter, r *http.Request, s *Staff) {
	b, ok := a.sessionRow(s, pathID(r, "id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	var method, trx string
	var amount int64
	err := a.db.QueryRow(`UPDATE payment_claims SET status='declined',decided_at=?,decided_by=?
		WHERE id=? AND session_id=? AND restaurant_id=? AND status='pending' RETURNING method,trx_id,amount`,
		now(), s.Name, pathID(r, "claim"), b.ID, s.R.ID).Scan(&method, &trx, &amount)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		serverError(w, err)
		return
	}
	if err == nil {
		a.audit(s.R.ID, s.Name, "payment not received", fmt.Sprintf("table %s group %s: %s by %s, TrxID %s", b.Table, b.Group, money.Format(amount), method, trx))
	}
	http.Redirect(w, r, fmt.Sprintf("/staff/sessions/%d", b.ID), http.StatusSeeOther)
}

// settleClaim closes the waiting claim of a bill that is being paid with method, and returns its
// transaction id when the claim is what paid it.
func settleClaim(q database.Querier, sid int64, method, by string) (string, error) {
	c := lastClaim(q, sid)
	if c.Status != "pending" {
		return "", nil
	}
	status, trx := "replaced", ""
	if c.Method == method {
		status, trx = "confirmed", c.Trx
	}
	res, err := q.Exec(`UPDATE payment_claims SET status=?,decided_at=?,decided_by=? WHERE id=? AND status='pending'`, status, now(), by, c.ID)
	if rows(res, err) != 1 { // declined on another screen at this very moment
		return "", err
	}
	return trx, nil
}

// paidBy is how a payment is printed: "bKash · TrxID 9KX2AB12CD".
func paidBy(lang, method, trx string) string {
	s := i18n.T(lang, "m_"+method)
	if trx != "" {
		s += " · TrxID " + trx
	}
	return s
}

// ---------- owner ----------

func (a *App) payments(w http.ResponseWriter, r *http.Request, s *Staff) {
	accounts, err := a.payAccounts(s.R.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	a.render(w, r, "owner_payments", M{"Staff": s, "Page": "settings", "Accounts": accounts, "Saved": r.URL.Query().Get("saved") != ""})
}

var bdMobile = regexp.MustCompile(`^01[0-9]{9}$`)

// merchantNumber reads a Bangladeshi number written any common way ("+880 1712-345678") as 01712345678.
func merchantNumber(s string) string {
	s = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(s))
	return strings.TrimPrefix(strings.TrimPrefix(s, "+"), "88")
}

func (a *App) paymentsSave(w http.ResponseWriter, r *http.Request, s *Staff) {
	old, err := a.payAccounts(s.R.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	next := append([]payAccount(nil), old...)
	fail := func(key string, args ...any) {
		a.render(w, r, "owner_payments", M{"Staff": s, "Page": "settings", "Accounts": next, "Err": fmt.Sprintf(i18n.T(s.Lang, key), args...)})
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<20) // three pictures of up to 5 MB
	if err := r.ParseMultipartForm(6 << 20); err != nil && !errors.Is(err, http.ErrNotMultipart) {
		fail("p_err_qr_save")
		return
	}
	// Read everything typed first, so an error shows the form as the owner left it.
	for i := range next {
		p := &next[i]
		p.Enabled = r.FormValue("enabled_"+p.Method) == "1"
		if p.Wallet() {
			p.Number = merchantNumber(r.FormValue("number_" + p.Method))
			p.OnPhone = r.FormValue("phone_"+p.Method) == "1"
			p.OnBill = r.FormValue("bill_"+p.Method) == "1"
		}
		if r.FormValue("remove_"+p.Method) == "1" {
			p.QR = ""
		}
	}
	for i := range next {
		p := &next[i]
		name := i18n.T(s.Lang, "m_"+p.Method)
		if p.Number != "" && !bdMobile.MatchString(p.Number) {
			fail("p_err_number", name)
			return
		}
		if _, _, err := r.FormFile("qr_" + p.Method); err == nil {
			if p.QR = a.savePhoto(r, "qr_"+p.Method); p.QR == "" {
				p.QR = old[i].QR
				fail("p_err_qr_save")
				return
			}
		}
		if !p.Enabled {
			continue
		}
		switch {
		case !p.OnPhone && !p.OnBill:
			fail("p_err_nowhere", name)
			return
		case p.OnPhone && p.Number == "":
			fail("p_err_number", name)
			return
		case p.OnBill && p.QR == "":
			fail("p_err_qr", name)
			return
		}
	}
	err = a.inTx(func(q database.Querier) error {
		for _, p := range next {
			if err := exec(q, `INSERT INTO payment_accounts(restaurant_id,method,enabled,number,qr,on_phone,on_bill) VALUES(?,?,?,?,?,?,?)
				ON CONFLICT (restaurant_id,method) DO UPDATE SET enabled=EXCLUDED.enabled,number=EXCLUDED.number,qr=EXCLUDED.qr,
				on_phone=EXCLUDED.on_phone,on_bill=EXCLUDED.on_bill`, s.R.ID, p.Method, p.Enabled, p.Number, p.QR, p.OnPhone, p.OnBill); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		serverError(w, err)
		return
	}
	// Where guests' money goes is worth a line in the log.
	for i, p := range next {
		if p == old[i] {
			continue
		}
		state := "off"
		if p.Enabled {
			state = "on"
		}
		detail := p.Method + " " + state
		if p.Number != old[i].Number {
			detail += fmt.Sprintf(", number %q → %q", old[i].Number, p.Number)
		}
		if p.QR != old[i].QR {
			detail += ", QR changed"
		}
		a.audit(s.R.ID, s.Name, "payment account changed", detail)
	}
	back(w, r, "/owner/payments?saved=1")
}
