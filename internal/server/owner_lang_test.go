package server

import (
	"net/url"
	"strings"
	"testing"
)

// The owner pages follow the owner's language: Arabic right to left in a Saudi restaurant, with
// the dishes named in Arabic where the owner gave an Arabic name; an English owner still sees
// English, left to right.
func TestOwnerPagesInArabic(t *testing.T) {
	a, srv := testApp(t)
	a.db.Exec(`UPDATE businesses SET country='SA' WHERE id=(SELECT business_id FROM restaurants WHERE slug='demo')`)
	var item int64
	a.db.QueryRow(`SELECT i.id FROM menu_items i JOIN restaurants r ON r.id=i.restaurant_id WHERE r.slug='demo' AND NOT i.deleted ORDER BY i.id LIMIT 1`).Scan(&item)
	a.db.Exec(`INSERT INTO menu_item_texts(item_id,lang,name,description) VALUES(?,'ar','طبق تجريبي','') ON CONFLICT (item_id,lang) DO UPDATE SET name=excluded.name`, item)

	owner := newTClient(t, srv)
	owner.do("POST", "/login", url.Values{"phone": {"01700000000"}, "password": {"demo1234"}})
	en := owner.get("/owner/menu")
	if !strings.Contains(en, `<html lang="en" dir="ltr">`) || !strings.Contains(en, "Add a category") || !strings.Contains(en, "Search dishes") {
		t.Error("an English owner does not see the menu page in English")
	}

	owner.do("GET", "/staff/lang?l=ar&next=/owner", nil)
	for path, want := range map[string][]string{
		"/owner/menu":     {"أضف فئة", "ابحث عن طبق", "طبق تجريبي"},
		"/owner":          {"مبيعات اليوم", "تقرير الإغلاق"},
		"/owner/settings": {"احفظ الإعدادات", "ساعات العمل"},
		"/owner/staff":    {"من يرى ماذا", "أضف موظفًا"},
		"/owner/tables":   {"الطاولات ورموز QR"},
		"/owner/reports":  {"المبيعات حسب اليوم"},
		"/owner/activity": {"سجل النشاط"},
		"/owner/profile":  {"ملف المطعم", `<span class="flip" aria-hidden="true">→</span>`},
	} {
		b := owner.get(path)
		if !strings.Contains(b, `<html lang="ar" dir="rtl">`) {
			t.Errorf("%s is not Arabic, right to left", path)
		}
		for _, w := range want {
			if !strings.Contains(b, w) {
				t.Errorf("%s lacks %q", path, w)
			}
		}
		for _, w := range []string{"Add a category", "Sales today", "Save settings", "Who sees what", "Activity log"} {
			if strings.Contains(b, w) {
				t.Errorf("%s still shows the English %q", path, w)
			}
		}
	}

	// A message from the server comes in the owner's language too.
	if _, b := owner.do("POST", "/owner/staff", url.Values{"name": {"X"}, "phone": {"01711111111"}, "password": {"short"}, "role": {"waiter"}}); !strings.Contains(b, "املأ كل الحقول") {
		t.Error("the staff page's error is not in Arabic")
	}
}
