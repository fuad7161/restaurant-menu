package server

import (
	"net/url"
	"strings"
	"testing"
)

// A table code that no longer works shows a page in the visitor's language, not a bare 404.
func TestOldTableCodePage(t *testing.T) {
	_, srv := testApp(t)
	g := newTClient(t, srv)
	code, body := g.do("GET", "/t/no-such-code", nil)
	if code != 404 || !strings.Contains(body, "This QR code is no longer in use") {
		t.Fatalf("old code: status %d, page %.300q", code, body)
	}
	// a tap from a page already open stays a short 404 (app.js shows its error toast)
	code, body = g.do("POST", "/t/no-such-code/cart/add", url.Values{}, "HX-Request", "true")
	if code != 404 || strings.Contains(body, "<html") {
		t.Fatalf("old code, tap: status %d, body %.100q", code, body)
	}
}

// QR stands are printed in the restaurant's language with English under it.
func TestStandsInTheRestaurantsLanguage(t *testing.T) {
	a, srv := testApp(t)
	owner := newTClient(t, srv)
	owner.do("POST", "/login", url.Values{"phone": {"01700000000"}, "password": {"demo1234"}})
	page := owner.get("/owner/tables/print")
	if !strings.Contains(page, "স্ক্যান করে অর্ডার করুন") || !strings.Contains(page, "Scan to order") {
		t.Fatalf("Bangladesh stand lacks Bangla + English: %.400q", page)
	}
	if _, err := a.db.Exec(`UPDATE businesses SET country='SA'`); err != nil {
		t.Fatal(err)
	}
	page = owner.get("/owner/tables/print")
	if !strings.Contains(page, "امسح الرمز للطلب") || strings.Contains(page, "স্ক্যান") || !strings.Contains(page, `dir="rtl"`) {
		t.Fatalf("Saudi stand should be Arabic + English: %.400q", page)
	}
	if _, err := a.db.Exec(`UPDATE businesses SET country='US'`); err != nil {
		t.Fatal(err)
	}
	page = owner.get("/owner/tables/print")
	if !strings.Contains(page, "Scan to order") || strings.Contains(page, "স্ক্যান") {
		t.Fatalf("US stand should be English only: %.400q", page)
	}
}
