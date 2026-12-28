package server

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"bosho/internal/database"
	"bosho/internal/i18n"
)

// Outreach, in the platform admin panel: the restaurants to contact on WhatsApp, where each one
// stands, and the message and picture to send. "Open chat" opens WhatsApp with the message
// already typed (a wa.me link); the admin presses send and then marks it sent. Nothing is sent
// automatically: sending many messages by machine gets a WhatsApp number banned.

const (
	followAfter   = 2 * 24 * time.Hour // a sent message with no answer is due a follow-up after this
	dailyOutreach = 20                 // more first messages and follow-ups than this a day risks the number
	maxLeadImport = 2000
)

const defaultFirstMsg = `আসসালামু আলাইকুম

আপনার রেস্টুরেন্ট কিংবা কফি শপে কাস্টমার টেবিলের QR স্ক্যান করে মোবাইল থেকেই অর্ডার দিতে পারবেন। মেনু চাওয়ার ঝামেলা নেই, ওয়েটারের অপেক্ষা নেই।

ঝামেলা ছাড়াই সেটআপ করুন QR মেনু, অথবা যোগাযোগ করুন আমাদের সাথে। সম্পূর্ণ ফ্রিতে সেটআপ করে দেব।

📞 01833-885484 (কল ও হোয়াটসঅ্যাপ)
🌐 https://bosho.food/bn`

const defaultFollowMsg = `আসসালামু আলাইকুম। আগের মেসেজটি দেখার সুযোগ হয়েছে কি? আপনার সুবিধামতো সময়ে ১৫ মিনিটের ডেমো দেখাতে পারি। ধন্যবাদ।`

// leadStatus names, in the order the admin picks them.
var leadStatus = []struct{ Key, Name string }{
	{"new", "Not contacted"}, {"sent", "Sent"}, {"follow", "Followed up"},
	{"replied", "Replied"}, {"client", "Client"}, {"no", "Not interested"},
}

func leadStatusName(k string) string {
	for _, s := range leadStatus {
		if s.Key == k {
			return s.Name
		}
	}
	return ""
}

// The tabs of the outreach page, with the condition each one shows (? is the follow-up cut-off).
var leadTabs = []struct{ Key, Name, Where string }{
	{"todo", "To send", `status='new' AND phone<>''`},
	{"due", "Follow-up due", `status='sent' AND sent_at<=?`},
	{"waiting", "Waiting", `((status='sent' AND sent_at>?) OR status='follow')`},
	{"replied", "Replied", `status IN ('replied','client')`},
	{"nophone", "No WhatsApp number", `phone=''`},
	{"all", "All", `true`},
}

type Lead struct {
	ID                                           int64
	Restaurant, Phone, Area, Email, Status, Note string
	SentAt, FollowedAt, CreatedAt                int64
	Chat                                         string // wa.me link with the message typed
}

// Due reports whether the first message went out at least followAfter ago with no news since.
func (l Lead) Due() bool {
	return l.Status == "sent" && l.SentAt > 0 && now()-l.SentAt >= int64(followAfter.Seconds())
}

// State is the status, with "due" for a sent message that needs a follow-up.
func (l Lead) State() string {
	if l.Due() {
		return "due"
	}
	return l.Status
}

func (l Lead) StatusName() string {
	if l.Due() {
		return "Follow-up due"
	}
	return leadStatusName(l.Status)
}

// FollowUp reports whether the next message to this restaurant is the follow-up.
func (l Lead) FollowUp() bool { return l.Status == "sent" }

func (l Lead) ShowPhone() string { return showPhone(l.Phone) }

// bdPhone turns a Bangladesh mobile number written any common way (01XXXXXXXXX, +880 1XXX-XXXXXX,
// Bangla digits) into 8801XXXXXXXXX, or "" when it is not one.
func bdPhone(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r >= '০' && r <= '৯':
			b.WriteRune('0' + (r - '০'))
		}
	}
	d := strings.TrimPrefix(b.String(), "00")
	switch {
	case len(d) == 11 && strings.HasPrefix(d, "01"):
		d = "88" + d
	case len(d) == 10 && strings.HasPrefix(d, "1"):
		d = "880" + d
	}
	if len(d) != 13 || !strings.HasPrefix(d, "8801") || d[4] < '3' {
		return ""
	}
	return d
}

// showPhone writes 8801XXXXXXXXX as 01XXX-XXXXXX.
func showPhone(p string) string {
	if len(p) != 13 {
		return p
	}
	return "0" + p[3:7] + "-" + p[7:]
}

// waLink opens a WhatsApp chat with the number and the text typed in (phone app, desktop app or web).
func waLink(phone, text string) string {
	return "https://wa.me/" + phone + "?text=" + strings.ReplaceAll(url.QueryEscape(text), "+", "%20")
}

type outreachSettings struct{ First, Follow, Picture, TestPhone string }

func (a *App) outreachSettings() outreachSettings {
	var s outreachSettings
	a.db.QueryRow(`SELECT first_msg,follow_msg,picture,test_phone FROM outreach_settings WHERE id=1`).Scan(&s.First, &s.Follow, &s.Picture, &s.TestPhone)
	if strings.TrimSpace(s.First) == "" {
		s.First = defaultFirstMsg
	}
	if strings.TrimSpace(s.Follow) == "" {
		s.Follow = defaultFollowMsg
	}
	return s
}

// message is the text for one restaurant: {restaurant} becomes its name.
func message(tmpl, restaurant string) string {
	return strings.ReplaceAll(tmpl, "{restaurant}", restaurant)
}

func (a *App) outreachRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /admin/outreach", a.admin(a.outreachPage))
	mux.HandleFunc("POST /admin/outreach/leads", a.admin(a.leadAdd))
	mux.HandleFunc("POST /admin/outreach/leads/{id}", a.admin(a.leadUpdate))
	mux.HandleFunc("POST /admin/outreach/import", a.admin(a.leadImport))
	mux.HandleFunc("GET /admin/outreach/export", a.admin(a.leadExport))
	mux.HandleFunc("POST /admin/outreach/messages", a.admin(a.outreachMessages))
	mux.HandleFunc("POST /admin/outreach/picture", a.admin(a.outreachPicture))
}

const leadCols = `id,restaurant,phone,area,email,status,note,sent_at,followed_at,created_at`

func scanLead(rs interface{ Scan(...any) error }, l *Lead) error {
	return rs.Scan(&l.ID, &l.Restaurant, &l.Phone, &l.Area, &l.Email, &l.Status, &l.Note, &l.SentAt, &l.FollowedAt, &l.CreatedAt)
}

// outreachBack is where a form on the outreach page returns to: the tab and search it came from.
func outreachBack(r *http.Request) string {
	v := url.Values{}
	if t := r.FormValue("tab"); t != "" {
		v.Set("tab", t)
	}
	if q := r.FormValue("q"); q != "" {
		v.Set("q", q)
	}
	if len(v) == 0 {
		return "/admin/outreach"
	}
	return "/admin/outreach?" + v.Encode()
}

func outreachMsg(to, key, text string) string {
	sep := "?"
	if strings.Contains(to, "?") {
		sep = "&"
	}
	return to + sep + key + "=" + url.QueryEscape(text)
}

func (a *App) outreachPage(w http.ResponseWriter, r *http.Request, ad *Admin) {
	tab := r.URL.Query().Get("tab")
	where := ""
	for _, t := range leadTabs {
		if t.Key == tab {
			where = t.Where
		}
	}
	if where == "" {
		tab, where = leadTabs[0].Key, leadTabs[0].Where
	}
	cut := now() - int64(followAfter.Seconds())
	var args []any
	if strings.Contains(where, "?") {
		args = append(args, cut)
	}
	q := clean(r.URL.Query().Get("q"), 60)
	if q != "" {
		like := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(q) + "%"
		cond := `(restaurant ILIKE ? OR area ILIKE ? OR email ILIKE ? OR note ILIKE ?`
		args = append(args, like, like, like, like)
		if p := bdPhone(q); p != "" {
			cond += ` OR phone=?`
			args = append(args, p)
		}
		where += " AND " + cond + ")"
	}
	order := `created_at DESC, id DESC`
	if tab == "due" || tab == "waiting" {
		order = `GREATEST(sent_at,followed_at), id`
	}
	set := a.outreachSettings()
	leads := database.List(a.db, `SELECT `+leadCols+` FROM leads WHERE `+where+` ORDER BY `+order+` LIMIT 500`,
		func(rs *sql.Rows, l *Lead) error { return scanLead(rs, l) }, args...)
	for i := range leads {
		l := &leads[i]
		if l.Phone != "" {
			t := set.First
			if l.FollowUp() {
				t = set.Follow
			}
			l.Chat = waLink(l.Phone, message(t, l.Restaurant))
		}
	}

	// how many in each tab, and how many messages went out today
	counts := map[string]int{}
	for _, t := range leadTabs {
		var n int
		var cargs []any
		if strings.Contains(t.Where, "?") {
			cargs = append(cargs, cut)
		}
		a.db.QueryRow(`SELECT COUNT(*) FROM leads WHERE `+t.Where, cargs...).Scan(&n)
		counts[t.Key] = n
	}
	var today int
	day := a.dayStart()
	a.db.QueryRow(`SELECT (SELECT COUNT(*) FROM leads WHERE sent_at>=?)+(SELECT COUNT(*) FROM leads WHERE followed_at>=?)`, day, day).Scan(&today)

	picture := ""
	if set.Picture != "" {
		picture = "/uploads/" + set.Picture
	}
	a.render(w, r, "admin_outreach", M{
		"Admin": ad, "Leads": leads, "Tab": tab, "Tabs": leadTabs, "Counts": counts, "Q": q,
		"Today": today, "Daily": dailyOutreach, "Statuses": leadStatus, "Set": set, "Picture": picture,
		"TestFirst": testChat(set.TestPhone, set.First), "TestFollow": testChat(set.TestPhone, set.Follow),
		"Msg": r.URL.Query().Get("msg"), "Err": r.URL.Query().Get("err"),
	})
}

// leadAdd adds one restaurant by hand. A WhatsApp number or an email is needed, and a number
// already in the list is refused.
func (a *App) leadAdd(w http.ResponseWriter, r *http.Request, ad *Admin) {
	lang := a.pageLang(r)
	back := "/admin/outreach?tab=todo"
	name := clean(r.FormValue("restaurant"), 120)
	raw := strings.TrimSpace(r.FormValue("phone"))
	phone := bdPhone(raw)
	email := clean(r.FormValue("email"), 120)
	if email != "" && validEmail(email) == "" {
		http.Redirect(w, r, outreachMsg(back, "err", i18n.T(lang, "a_err_email")), http.StatusSeeOther)
		return
	}
	switch {
	case name == "":
		http.Redirect(w, r, outreachMsg(back, "err", i18n.T(lang, "a_err_name")), http.StatusSeeOther)
		return
	case raw != "" && phone == "":
		http.Redirect(w, r, outreachMsg(back, "err", i18n.T(lang, "a_err_bdphone")), http.StatusSeeOther)
		return
	case phone == "" && email == "":
		http.Redirect(w, r, outreachMsg(back, "err", i18n.T(lang, "a_err_need_contact")), http.StatusSeeOther)
		return
	}
	if phone != "" {
		var other string
		if a.db.QueryRow(`SELECT restaurant FROM leads WHERE phone=?`, phone).Scan(&other) == nil {
			http.Redirect(w, r, outreachMsg(back, "err", fmt.Sprintf(i18n.T(lang, "a_err_dup_as"), showPhone(phone), other)), http.StatusSeeOther)
			return
		}
	}
	if !a.leadEmailFree(email, 0) {
		http.Redirect(w, r, outreachMsg(back, "err", fmt.Sprintf(i18n.T(lang, "a_err_dup"), email)), http.StatusSeeOther)
		return
	}
	err := exec(a.db, `INSERT INTO leads(restaurant,phone,area,email,note,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`,
		name, phone, clean(r.FormValue("area"), 60), email, clean(r.FormValue("note"), 300), now(), now())
	if err != nil {
		serverError(w, err)
		return
	}
	if phone == "" {
		back = "/admin/outreach?tab=nophone"
	}
	http.Redirect(w, r, outreachMsg(back, "msg", fmt.Sprintf(i18n.T(lang, "a_added"), name)), http.StatusSeeOther)
}

func (a *App) leadEmailFree(email string, except int64) bool {
	if email == "" {
		return true
	}
	var n int
	a.db.QueryRow(`SELECT COUNT(*) FROM leads WHERE lower(email)=lower(?) AND id<>?`, email, except).Scan(&n)
	return n == 0
}

// leadUpdate changes one restaurant: do=sent, follow, status (with status=...), edit (number,
// area, email and note) or delete.
func (a *App) leadUpdate(w http.ResponseWriter, r *http.Request, ad *Admin) {
	lang := a.pageLang(r)
	id := pathID(r, "id")
	back := outreachBack(r)
	var l Lead
	if scanLead(a.db.QueryRow(`SELECT `+leadCols+` FROM leads WHERE id=?`, id), &l) != nil {
		http.NotFound(w, r)
		return
	}
	var err error
	msg := ""
	switch r.FormValue("do") {
	case "sent":
		err = exec(a.db, `UPDATE leads SET status='sent',sent_at=?,updated_at=? WHERE id=?`, now(), now(), id)
		msg = fmt.Sprintf(i18n.T(lang, "a_msg_sent"), l.Restaurant)
	case "follow":
		err = exec(a.db, `UPDATE leads SET status='follow',followed_at=?,updated_at=? WHERE id=?`, now(), now(), id)
		msg = fmt.Sprintf(i18n.T(lang, "a_msg_followed"), l.Restaurant)
	case "status":
		s := r.FormValue("status")
		if leadStatusName(s) == "" {
			http.Error(w, "unknown status", http.StatusBadRequest)
			return
		}
		sent := l.SentAt
		if s != "new" && sent == 0 {
			sent = now()
		}
		if s == "new" {
			sent = 0
		}
		err = exec(a.db, `UPDATE leads SET status=?,sent_at=?,updated_at=? WHERE id=?`, s, sent, now(), id)
		msg = fmt.Sprintf(i18n.T(lang, "a_msg_status"), l.Restaurant, i18n.T(lang, "a_st_"+s))
	case "edit":
		raw := strings.TrimSpace(r.FormValue("phone"))
		phone := bdPhone(raw)
		email := clean(r.FormValue("email"), 120)
		switch {
		case raw != "" && phone == "":
			http.Redirect(w, r, outreachMsg(back, "err", i18n.T(lang, "a_err_bdphone")), http.StatusSeeOther)
			return
		case email != "" && validEmail(email) == "":
			http.Redirect(w, r, outreachMsg(back, "err", i18n.T(lang, "a_err_email")), http.StatusSeeOther)
			return
		case !a.leadEmailFree(email, id):
			http.Redirect(w, r, outreachMsg(back, "err", fmt.Sprintf(i18n.T(lang, "a_err_dup"), email)), http.StatusSeeOther)
			return
		}
		if phone != "" {
			var n int
			a.db.QueryRow(`SELECT COUNT(*) FROM leads WHERE phone=? AND id<>?`, phone, id).Scan(&n)
			if n > 0 {
				http.Redirect(w, r, outreachMsg(back, "err", fmt.Sprintf(i18n.T(lang, "a_err_dup"), showPhone(phone))), http.StatusSeeOther)
				return
			}
		}
		name := clean(r.FormValue("restaurant"), 120)
		if name == "" {
			name = l.Restaurant
		}
		err = exec(a.db, `UPDATE leads SET restaurant=?,phone=?,area=?,email=?,note=?,updated_at=? WHERE id=?`,
			name, phone, clean(r.FormValue("area"), 60), email, clean(r.FormValue("note"), 300), now(), id)
		msg = fmt.Sprintf(i18n.T(lang, "a_msg_saved"), name)
	case "delete":
		err = exec(a.db, `DELETE FROM leads WHERE id=?`, id)
		msg = fmt.Sprintf(i18n.T(lang, "a_msg_deleted"), l.Restaurant)
	default:
		http.Error(w, "unknown action", http.StatusBadRequest)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, outreachMsg(back, "msg", msg), http.StatusSeeOther)
}

// leadImport reads a CSV with a header row: restaurant (or name), phone (or whatsapp), area,
// email, note and status, in any order; other columns are ignored. A row whose number or email
// is already in the list fills in that row's empty fields; other rows are added.
func (a *App) leadImport(w http.ResponseWriter, r *http.Request, ad *Admin) {
	lang := a.pageLang(r)
	back := "/admin/outreach?tab=all"
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	f, _, err := r.FormFile("csv")
	if err != nil {
		http.Redirect(w, r, outreachMsg(back, "err", i18n.T(lang, "a_err_csv")), http.StatusSeeOther)
		return
	}
	defer f.Close()
	cr := csv.NewReader(f)
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	head, err := cr.Read()
	if err != nil {
		http.Redirect(w, r, outreachMsg(back, "err", i18n.T(lang, "a_err_csv_empty")), http.StatusSeeOther)
		return
	}
	col := map[string]int{}
	for i, h := range head {
		h = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))
		switch h {
		case "name":
			h = "restaurant"
		case "whatsapp", "mobile":
			h = "phone"
		}
		if _, ok := col[h]; !ok {
			col[h] = i
		}
	}
	if _, ok := col["restaurant"]; !ok {
		http.Redirect(w, r, outreachMsg(back, "err", i18n.T(lang, "a_err_csv_head")), http.StatusSeeOther)
		return
	}
	get := func(rec []string, k string) string {
		if i, ok := col[k]; ok && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	var added, updated, skipped int
	for n := 0; n < maxLeadImport; n++ {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			skipped++
			continue
		}
		name := clean(get(rec, "restaurant"), 120)
		phone := bdPhone(get(rec, "phone"))
		email := clean(get(rec, "email"), 120)
		if email != "" && validEmail(email) == "" {
			email = ""
		}
		if name == "" || (phone == "" && email == "") {
			skipped++
			continue
		}
		area, note := clean(get(rec, "area"), 60), clean(get(rec, "note"), 300)
		status := get(rec, "status")
		if leadStatusName(status) == "" {
			status = "new"
		}
		var id int64
		if phone != "" {
			a.db.QueryRow(`SELECT id FROM leads WHERE phone=?`, phone).Scan(&id)
		}
		if id == 0 && email != "" {
			a.db.QueryRow(`SELECT id FROM leads WHERE lower(email)=lower(?) ORDER BY id LIMIT 1`, email).Scan(&id)
		}
		if id != 0 {
			// fill in what is missing; a number already used by another row is left out
			err = exec(a.db, `UPDATE leads SET
				phone=CASE WHEN phone='' AND ?<>'' AND NOT EXISTS(SELECT 1 FROM leads o WHERE o.phone=?) THEN ? ELSE phone END,
				email=CASE WHEN email='' THEN ? ELSE email END,
				area=CASE WHEN area='' THEN ? ELSE area END,
				note=CASE WHEN note='' THEN ? ELSE note END,
				updated_at=? WHERE id=?`, phone, phone, phone, email, area, note, now(), id)
			updated++
		} else {
			var sent int64
			if status != "new" {
				sent = now()
			}
			err = exec(a.db, `INSERT INTO leads(restaurant,phone,area,email,note,status,sent_at,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)`,
				name, phone, area, email, note, status, sent, now(), now())
			added++
		}
		if err != nil {
			slog.Error("lead import", "restaurant", name, "err", err)
			skipped++
		}
	}
	msg := fmt.Sprintf(i18n.T(lang, "a_imported"), added, updated)
	if skipped > 0 {
		msg = fmt.Sprintf(i18n.T(lang, "a_imported_skipped"), added, updated, skipped)
	}
	http.Redirect(w, r, outreachMsg(back, "msg", msg), http.StatusSeeOther)
}

// leadExport downloads the whole list as CSV. The email and restaurant columns are what the
// email sender (~/Bosho/files/outreach/send.py) reads.
func (a *App) leadExport(w http.ResponseWriter, r *http.Request, ad *Admin) {
	leads := database.List(a.db, `SELECT `+leadCols+` FROM leads ORDER BY id`, func(rs *sql.Rows, l *Lead) error { return scanLead(rs, l) })
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="bosho-outreach-%s.csv"`, time.Now().In(a.loc).Format("2006-01-02")))
	day := func(ts int64) string {
		if ts == 0 {
			return ""
		}
		return time.Unix(ts, 0).In(a.loc).Format("2006-01-02")
	}
	cw := csv.NewWriter(w)
	cw.Write([]string{"email", "restaurant", "phone", "area", "status", "sent_on", "followed_on", "note"})
	for _, l := range leads {
		cw.Write([]string{l.Email, csvText(l.Restaurant), showPhone(l.Phone), csvText(l.Area), l.Status, day(l.SentAt), day(l.FollowedAt), csvText(l.Note)})
	}
	cw.Flush()
}

// testChat opens the admin's own test number with a message, "Demo Restaurant" as the name.
func testChat(phone, tmpl string) string {
	if phone == "" {
		return ""
	}
	return waLink(phone, message(tmpl, "Demo Restaurant"))
}

// outreachMessages saves the first message, the follow-up and the admin's test number. Line
// breaks are kept; an empty box goes back to the built-in text.
func (a *App) outreachMessages(w http.ResponseWriter, r *http.Request, ad *Admin) {
	lang := a.pageLang(r)
	keep := func(s string) string {
		s = strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
		if r := []rune(s); len(r) > 2000 {
			s = string(r[:2000])
		}
		return s
	}
	raw := strings.TrimSpace(r.FormValue("test_phone"))
	test := bdPhone(raw)
	if raw != "" && test == "" {
		http.Redirect(w, r, outreachMsg(outreachBack(r), "err", i18n.T(lang, "a_err_testphone")), http.StatusSeeOther)
		return
	}
	err := exec(a.db, `INSERT INTO outreach_settings(id,first_msg,follow_msg,test_phone) VALUES(1,?,?,?)
		ON CONFLICT (id) DO UPDATE SET first_msg=EXCLUDED.first_msg, follow_msg=EXCLUDED.follow_msg, test_phone=EXCLUDED.test_phone`,
		keep(r.FormValue("first")), keep(r.FormValue("follow")), test)
	if err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, outreachMsg(outreachBack(r), "msg", i18n.T(lang, "a_msgs_saved")), http.StatusSeeOther)
}

// outreachPicture saves the picture sent with the first message (kept as uploaded, like a logo).
func (a *App) outreachPicture(w http.ResponseWriter, r *http.Request, ad *Admin) {
	lang := a.pageLang(r)
	back := outreachBack(r)
	if a.photos == nil {
		http.Redirect(w, r, outreachMsg(back, "err", i18n.T(lang, "a_err_nostore")), http.StatusSeeOther)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	r.ParseMultipartForm(6 << 20)
	f, _, err := r.FormFile("picture")
	if err != nil {
		http.Redirect(w, r, outreachMsg(back, "err", i18n.T(lang, "a_err_pic")), http.StatusSeeOther)
		return
	}
	defer f.Close()
	name, err := a.photos.Save(r.Context(), f)
	if err != nil {
		slog.Error("outreach picture", "err", err)
		http.Redirect(w, r, outreachMsg(back, "err", i18n.T(lang, "a_err_pic_save")), http.StatusSeeOther)
		return
	}
	if err := exec(a.db, `INSERT INTO outreach_settings(id,picture) VALUES(1,?) ON CONFLICT (id) DO UPDATE SET picture=EXCLUDED.picture`, name); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, outreachMsg(back, "msg", i18n.T(lang, "a_pic_saved")), http.StatusSeeOther)
}
