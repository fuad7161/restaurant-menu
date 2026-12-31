package server

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"bosho/internal/database"
)

// audit records who did something that touches money or access: a price change, an item
// removed from a bill, a payment, a group closed without payment, staff changes. Owners read it
// on the Activity page. A failed write is logged by the database package and never blocks the action.
func (a *App) audit(rid int64, who, action, detail string) {
	a.db.Exec(`INSERT INTO audit_log(restaurant_id,business_id,staff_name,action,detail,created_at)
		VALUES(?,(SELECT business_id FROM restaurants WHERE id=?),?,?,?,?)`,
		rid, rid, who, action, clean(detail, 400), now())
}

type auditRow struct {
	Who, Action, Detail, At string
	Time, Tone              string // "3:04 pm"; the colour of the action's label (auditTone)
	Branch                  string
	day                     time.Time
}

// auditDay is one day's entries, newest first.
type auditDay struct {
	Label string
	Rows  []auditRow
}

// auditRange is a quick choice above the log: its days in the form's format, "" for all time.
type auditRange struct {
	Label, From, To string
	On              bool
}

// auditLimit is the most entries the page shows at once.
const auditLimit = 300

// auditTone sorts actions for the colour of their label: money in, money or dishes taken away,
// changes to prices and charges, and everything else (people, accounts, branches).
func auditTone(action string) string {
	switch action {
	case "bill paid":
		return "ok"
	case "closed without payment", "item removed from bill", "order rejected", "dish deleted", "payment not received":
		return "bad"
	case "discount", "discount removed", "price changed", "charges changed", "order step undone", "payment account changed":
		return "warn"
	}
	return "info"
}

// activity shows the audit log, newest first, grouped by day: the latest 300 entries, or those
// from one day to another (both included, in the restaurant's time zone; either may be left out).
func (a *App) activity(w http.ResponseWriter, r *http.Request, s *Staff) {
	loc := s.R.Loc()
	q := r.URL.Query()
	const day = "2006-01-02"
	from, errFrom := time.ParseInLocation(day, q.Get("from"), loc)
	to, errTo := time.ParseInLocation(day, q.Get("to"), loc)
	if errFrom == nil && errTo == nil && to.Before(from) {
		from, to = to, from
	}
	// One branch, or in "All branches" mode every branch of the business with a branch column.
	where, arg := scope(s, "l.restaurant_id")
	args := []any{arg}
	if errFrom == nil {
		where += ` AND l.created_at>=?`
		args = append(args, from.Unix())
	}
	if errTo == nil {
		where += ` AND l.created_at<?`
		args = append(args, to.AddDate(0, 0, 1).Unix())
	}
	var total int
	a.db.QueryRow(`SELECT COUNT(*) FROM audit_log l WHERE `+where, args...).Scan(&total)
	rows := database.List(a.db, `SELECT l.staff_name,l.action,l.detail,l.created_at,`+branchLabelSQL+`
		FROM audit_log l JOIN restaurants rb ON rb.id=l.restaurant_id WHERE `+where+` ORDER BY l.id DESC LIMIT `+strconv.Itoa(auditLimit),
		func(rs *sql.Rows, x *auditRow) error {
			var at int64
			err := rs.Scan(&x.Who, &x.Action, &x.Detail, &at, &x.Branch)
			t := time.Unix(at, 0).In(loc)
			x.At, x.Time, x.Tone = t.Format("2 Jan, 3:04 pm"), t.Format("3:04 pm"), auditTone(x.Action)
			x.day = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
			return err
		}, args...)

	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	var days []auditDay
	for i, x := range rows {
		if i == 0 || !x.day.Equal(rows[i-1].day) {
			days = append(days, auditDay{Label: dayLabel(x.day, today)})
		}
		days[len(days)-1].Rows = append(days[len(days)-1].Rows, x)
	}

	f, t := "", ""
	if errFrom == nil {
		f = from.Format(day)
	}
	if errTo == nil {
		t = to.Format(day)
	}
	ranges := []auditRange{
		{Label: "Today", From: today.Format(day), To: today.Format(day)},
		{Label: "Last 7 days", From: today.AddDate(0, 0, -6).Format(day), To: today.Format(day)},
		{Label: "Last 30 days", From: today.AddDate(0, 0, -29).Format(day), To: today.Format(day)},
		{Label: "All time"},
	}
	for i := range ranges {
		ranges[i].On = ranges[i].From == f && ranges[i].To == t
	}
	a.render(w, r, "owner_activity", M{"Staff": s, "Page": "activity", "Days": days, "Shown": len(rows), "Total": total,
		"Limit": auditLimit, "From": f, "To": t, "Today": today.Format(day), "Ranges": ranges, "Filtered": f != "" || t != ""})
}

// dayLabel names a day in the activity log: "Today", "Yesterday", or "Mon, 2 Dec" (with the year
// when it is not this year).
func dayLabel(d, today time.Time) string {
	switch {
	case d.Equal(today):
		return "Today"
	case d.Equal(today.AddDate(0, 0, -1)):
		return "Yesterday"
	case d.Year() != today.Year():
		return d.Format("Mon, 2 Jan 2006")
	}
	return d.Format("Monday, 2 January")
}
