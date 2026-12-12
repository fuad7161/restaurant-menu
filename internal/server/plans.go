package server

import (
	"database/sql"
	"fmt"
	"time"

	"bosho/internal/database"
)

// Plans. A business has one of three plans, set by the platform admin at /admin (there is no
// online payment yet: the owner pays Bosho, then an admin changes the plan). A plan can have a last
// paid day; after it, the business has the Free plan's limits again until an admin renews it.
//
// Limits only stop adding new things. Whatever a business already has keeps working: a Pro
// business with 250 dishes that falls back to Free keeps all 250 on its menu, but can't add more
// until it is under 100 again or renews.

type Plan struct {
	Key, Name string
	Dishes    int // dishes in use across the business's branches (archived ones not counted); 0 = no limit
	Branches  int // the branch limit an admin's plan change sets (an admin can still set another); 0 = no limit
}

var plans = []Plan{
	{Key: "free", Name: "Free", Dishes: 100, Branches: 1},
	{Key: "pro", Name: "Pro", Dishes: 0, Branches: 10},
	{Key: "business", Name: "Business", Dishes: 0, Branches: 0},
}

var freePlan = plans[0]

// dhaka is restaurant time, for templates that print a date (App.loc is the same zone).
var dhaka = func() *time.Location {
	if l, err := time.LoadLocation("Asia/Dhaka"); err == nil {
		return l
	}
	return time.FixedZone("BDT", 6*3600)
}()

// planByKey returns the plan with this key, and false for an unknown one.
func planByKey(key string) (Plan, bool) {
	for _, p := range plans {
		if p.Key == key {
			return p, true
		}
	}
	return Plan{}, false
}

// BizPlan is a business's plan as it applies right now, with what it uses.
type BizPlan struct {
	Chosen      Plan  // the plan the admin set
	Plan              // the plan in force: Chosen, or Free once the paid time is over
	Until       int64 // end of the last paid day (exclusive), Unix seconds; 0 = no end date
	Ended       bool  // Until has passed, so the Free limits apply
	Used        int   // dishes in use
	MaxBranches int   // branches allowed now (the admin's number, at most Free's once the plan ended); 0 = no limit
}

// Full reports whether no more dishes can be added.
func (p BizPlan) Full() bool { return p.Dishes > 0 && p.Used >= p.Dishes }

// Room is how many more dishes can be added; -1 means no limit.
func (p BizPlan) Room() int {
	if p.Dishes == 0 {
		return -1
	}
	return max(0, p.Dishes-p.Used)
}

// Fits reports whether n more dishes can be added.
func (p BizPlan) Fits(n int) bool { return p.Dishes == 0 || p.Used+n <= p.Dishes }

// Near reports whether the Free limit is close (90% used), to warn the owner in time.
func (p BizPlan) Near() bool { return p.Dishes > 0 && p.Used*10 >= p.Dishes*9 }

// Percent is how much of the dish limit is used, 0 to 100.
func (p BizPlan) Percent() int {
	if p.Dishes == 0 {
		return 0
	}
	return min(100, p.Used*100/p.Dishes)
}

// planEnded reports whether a plan's paid time is over at time t.
func planEnded(until, t int64) bool { return until > 0 && t >= until }

// liveDishesSQL counts a business's dishes in use: not deleted, in a branch that is not archived.
const liveDishesSQL = `SELECT COUNT(*) FROM menu_items m JOIN restaurants r ON r.id=m.restaurant_id
	WHERE r.business_id=? AND r.status!='archived' AND NOT m.deleted`

// bizPlan reads a business's plan and dish count. With lock, it locks the business's row until the
// transaction q ends, so two dishes or branches added at the same moment can't both pass the
// limit: use it inside inTx, check, then write.
func bizPlan(q database.Querier, bid int64, lock bool) (BizPlan, error) {
	var p BizPlan
	var key string
	query := `SELECT plan,plan_until,max_branches FROM businesses WHERE id=?`
	if lock {
		query += ` FOR UPDATE`
	}
	if err := q.QueryRow(query, bid).Scan(&key, &p.Until, &p.MaxBranches); err != nil {
		return p, err
	}
	if err := q.QueryRow(liveDishesSQL, bid).Scan(&p.Used); err != nil {
		return p, err
	}
	chosen, ok := planByKey(key)
	if !ok { // the database only allows known plans; this is a guard, not a path
		chosen = freePlan
	}
	p.Chosen, p.Plan = chosen, chosen
	if chosen.Key != freePlan.Key && planEnded(p.Until, now()) {
		p.Ended, p.Plan = true, freePlan
		if p.MaxBranches == 0 || p.MaxBranches > freePlan.Branches {
			p.MaxBranches = freePlan.Branches
		}
	}
	return p, nil
}

// plan is bizPlan without a lock, for showing on a page. On a database error it shows the Free
// plan with nothing used, and the next write checks again.
func (a *App) plan(bid int64) BizPlan {
	p, err := bizPlan(a.db, bid, false)
	if err != nil && err != sql.ErrNoRows {
		return BizPlan{Chosen: freePlan, Plan: freePlan, MaxBranches: freePlan.Branches}
	}
	return p
}

// dishLimitMsg is what an owner sees when a change would go past the dish limit.
func dishLimitMsg(p BizPlan, adding int) string {
	if adding <= 1 {
		return fmt.Sprintf("Your %s plan allows %d dishes and you have %d. Delete dishes you no longer sell, or ask Bosho to move you to Pro for unlimited dishes.",
			p.Name, p.Dishes, p.Used)
	}
	return fmt.Sprintf("That adds %d dishes, but your %s plan allows %d and you have %d. Ask Bosho to move you to Pro for unlimited dishes.",
		adding, p.Name, p.Dishes, p.Used)
}

// planDay formats the last paid day of a plan (until is the start of the day after it).
func (a *App) planDay(until int64) string {
	if until == 0 {
		return ""
	}
	return time.Unix(until-1, 0).In(a.loc).Format("2 Jan 2006")
}

// parsePlanDay turns a date from the admin's form (2006-01-02) into the end of that day in
// restaurant time: the start of the next day.
func (a *App) parsePlanDay(s string) (int64, error) {
	d, err := time.ParseInLocation("2006-01-02", s, a.loc)
	if err != nil {
		return 0, err
	}
	return d.AddDate(0, 0, 1).Unix(), nil
}
