package server

import (
	"net/url"
	"strings"
	"testing"

	"bosho/internal/i18n"
)

// A name falls back to English, and a dish named only in another language still has a name.
func TestNamesFallBackToEnglish(t *testing.T) {
	n := Names{"bn": "কাচ্চি", "ar": "كاتشي"}
	for _, c := range []struct{ lang, en, want, alt string }{
		{"bn", "Kacchi", "কাচ্চি", "Kacchi"},
		{"ar", "Kacchi", "كاتشي", "Kacchi"},
		{"hi", "Kacchi", "Kacchi", ""}, // no Hindi name: English, and nothing under it
		{"en", "Kacchi", "Kacchi", "কাচ্চি"},
		{"en", "", "কাচ্চি", "كاتشي"}, // no English name: the first other language
	} {
		if got := n.In(c.lang, c.en); got != c.want {
			t.Errorf("In(%s, %q) = %q, want %q", c.lang, c.en, got, c.want)
		}
		if got := n.Alt(c.lang, c.en); got != c.alt {
			t.Errorf("Alt(%s, %q) = %q, want %q", c.lang, c.en, got, c.alt)
		}
	}
	var s Names
	if err := s.Scan([]byte(`{"hi":"बिरयानी"}`)); err != nil || s["hi"] != "बिरयानी" {
		t.Errorf("Scan: %v %v", s, err)
	}
	if v, _ := (Names{"bn": "", "en": "x", "hi": "ह"}).Value(); v != `{"hi":"ह"}` {
		t.Errorf("Value = %v, want only the Hindi name", v)
	}
}

// The demo's Bangla names live in the texts table; an owner in India names a dish in Hindi; a
// guest sees it in Hindi, English when a Hindi name is missing, and an order keeps the Hindi name.
func TestDishNamesPerLanguage(t *testing.T) {
	a, srv := testApp(t)
	g := newTClient(t, srv)
	g.do("GET", "/lang?l=bn&next=/t/demo-table-1", nil)
	g.do("POST", "/t/demo-table-1/enter", url.Values{"name": {"Rafi"}, "choice": {"new"}})
	if b := g.get("/t/demo-table-1"); !strings.Contains(b, "কাচ্চি বিরিয়ানি") {
		var n int
		a.db.QueryRow(`SELECT COUNT(*) FROM menu_item_texts`).Scan(&n)
		t.Fatalf("a Bangla guest does not see the demo's Bangla dish name (%d texts)", n)
	}

	var bid int64
	a.db.QueryRow(`SELECT business_id FROM restaurants WHERE slug='demo'`).Scan(&bid)
	a.db.Exec(`UPDATE businesses SET country='IN' WHERE id=?`, bid)
	owner := newTClient(t, srv)
	owner.do("POST", "/login", url.Values{"phone": {"01700000000"}, "password": {"demo1234"}})
	id := itemID(t, a, "Kacchi Biryani")
	page := owner.get("/owner/items/" + id)
	if !strings.Contains(page, `name="name_hi"`) || strings.Contains(page, `name="name_bn"`) {
		t.Fatal("the dish page of an Indian restaurant does not ask for a Hindi name only")
	}
	var cat string
	a.db.QueryRow(`SELECT category_id FROM menu_items WHERE id=?`, id).Scan(&cat)
	owner.do("POST", "/owner/items/"+id, url.Values{"category_id": {cat}, "name_en": {"Kacchi Biryani"}, "name_hi": {"कच्ची बिरयानी"},
		"desc_hi": {"मटन और चावल"}, "price": {"380"}, "prep_minutes": {"20"}})
	var bn string
	a.db.QueryRow(`SELECT name FROM menu_item_texts WHERE item_id=? AND lang='bn'`, id).Scan(&bn)
	if bn != "কাচ্চি বিরিয়ানি" {
		t.Errorf("saving the Hindi name lost the Bangla one: %q", bn)
	}

	h := newTClient(t, srv)
	h.do("GET", "/lang?l=hi&next=/t/demo-table-1", nil)
	h.do("POST", "/t/demo-table-1/enter", url.Values{"name": {"Asha"}, "choice": {"new"}})
	b := h.get("/t/demo-table-1")
	if !strings.Contains(b, "कच्ची बिरयानी") || !strings.Contains(b, "मटन और चावल") {
		t.Error("a Hindi guest does not see the Hindi dish name and description")
	}
	if !strings.Contains(b, "Beef Tehari") && !strings.Contains(b, "Tehari") {
		t.Error("a dish without a Hindi name does not fall back to English")
	}
	h.post("/t/demo-table-1/cart/add", url.Values{"item_id": {id}, "from": {"sheet"}})
	h.post("/t/demo-table-1/order", nil)
	var names string
	a.db.QueryRow(`SELECT names::TEXT FROM order_items WHERE menu_item_id=? ORDER BY id DESC LIMIT 1`, id).Scan(&names)
	if !strings.Contains(names, "कच्ची बिरयानी") {
		t.Errorf("the order line kept %s, not the Hindi name", names)
	}
	_ = i18n.Default
}
