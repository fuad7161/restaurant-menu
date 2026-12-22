package server

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"bosho/internal/i18n"
)

// Every country a restaurant can pick has a time zone; "Other" keeps Bangladesh time.
func TestRestaurantTimeZones(t *testing.T) {
	for _, c := range i18n.Countries {
		r := Restaurant{Country: c.Code}
		if c.Code == "XX" {
			if r.Zone() != "Asia/Dhaka" {
				t.Errorf("Other: zone %s, want Asia/Dhaka", r.Zone())
			}
			continue
		}
		if _, ok := zoneLocs[c.Code]; !ok {
			t.Errorf("%s (%s) has no time zone", c.Name, c.Code)
		}
	}
	riyadh := Restaurant{Country: "SA"}
	_, off := time.Date(2026, 12, 22, 21, 0, 0, 0, riyadh.Loc()).Zone()
	if riyadh.Zone() != "Asia/Riyadh" || off != 3*3600 {
		t.Fatalf("Saudi restaurant: zone %s offset %d", riyadh.Zone(), off)
	}
	// Open 12:00 to 23:00: 21:00 in Riyadh is within the hours (it is already midnight in Dhaka).
	riyadh.OpenTime, riyadh.CloseTime = "12:00", "23:00"
	nine := time.Date(2026, 12, 22, 21, 0, 0, 0, riyadh.Loc())
	if !withinHours(riyadh, nine.In(riyadh.Loc())) {
		t.Error("a Riyadh restaurant open till 23:00 refuses orders at 21:00 local time")
	}
	if withinHours(riyadh, nine.In(dhaka)) { // what Bangladesh time used to give: 00:00
		t.Error("the test does not tell the zones apart")
	}
}

// The dish table in Reports counts paid bills only, and staff see the same order numbers as guests.
func TestDishSalesAndOrderNumbers(t *testing.T) {
	a, srv := testApp(t)
	order := func(table, dish string, qty int) int64 {
		g := newTClient(t, srv)
		g.get("/t/" + table)
		g.do("POST", "/t/"+table+"/enter", url.Values{"name": {"Rafi"}, "choice": {"new"}})
		g.post("/t/"+table+"/cart/add", url.Values{"item_id": {itemID(t, a, dish)}, "from": {"card"}, "qty": {fmt.Sprint(qty)}})
		g.do("POST", "/t/"+table+"/order", url.Values{})
		var sid int64
		a.db.QueryRow(`SELECT session_id FROM orders ORDER BY id DESC LIMIT 1`).Scan(&sid)
		return sid
	}
	paid := order("demo-table-1", "Borhani", 2)
	walkout := order("demo-table-2", "Borhani", 5)
	owner := newTClient(t, srv)
	owner.do("POST", "/login", url.Values{"phone": {"01700000000"}, "password": {"demo1234"}})
	owner.do("POST", fmt.Sprintf("/staff/sessions/%d/paid", paid), url.Values{"method": {"cash"}})
	owner.do("POST", fmt.Sprintf("/staff/sessions/%d/close", walkout), url.Values{})

	page := owner.get("/owner/reports")
	if !strings.Contains(page, "From paid bills, before bill discounts.") {
		t.Error("the dish table does not say what it counts")
	}
	if strings.Contains(page, "7 sold") || !strings.Contains(page, "2 sold") {
		t.Error("the dish table counts the group that left without paying")
	}

	// The first order of a group is #1 for the guest, on the kitchen board and on the bill page.
	sid := order("demo-table-3", "Borhani", 1)
	var oid int64
	a.db.QueryRow(`SELECT id FROM orders WHERE session_id=?`, sid).Scan(&oid)
	if oid <= 1 {
		t.Fatalf("order id %d: the test needs ids above 1", oid)
	}
	if b := owner.get("/staff/kitchen"); !strings.Contains(b, `<span dir="ltr">#1</span>`) || strings.Contains(b, fmt.Sprintf(`<span dir="ltr">#%d</span>`, oid)) {
		t.Error("the kitchen ticket does not show the group's order number")
	}
	if b := owner.get(fmt.Sprintf("/staff/sessions/%d", sid)); !strings.Contains(b, "Order #1") {
		t.Error("the bill page does not show the group's order number")
	}
}
