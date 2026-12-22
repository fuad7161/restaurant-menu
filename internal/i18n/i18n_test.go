package i18n

import (
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// Every language in the registry has every English text, and no key English lacks. This is the
// test that fails when a text is added in one language only.
func TestEveryLanguageHasEveryText(t *testing.T) {
	for _, l := range Langs {
		m, ok := texts[l]
		if !ok {
			t.Fatalf("%s is in the registry but has no texts", l)
		}
		for k := range enTexts {
			if strings.TrimSpace(m[k]) == "" {
				t.Errorf("%s: %q is missing", l, k)
			}
		}
		for k := range m {
			if _, ok := enTexts[k]; !ok {
				t.Errorf("%s: %q is not an English key", l, k)
			}
		}
	}
	if len(texts) != len(Langs) {
		t.Errorf("texts has %d languages, the registry %d", len(texts), len(Langs))
	}
}

var verb = regexp.MustCompile(`%(\[\d+\])?[sdv]`)

// A translation takes the same fmt arguments as the English: filled with distinct values, every
// value shows up and fmt reports no mistake (a "%!" in the result).
func TestTranslationsTakeTheSameArguments(t *testing.T) {
	for k := range enTexts {
		en := T("en", k)
		var args []any
		for i, v := range verb.FindAllString(en, -1) {
			if strings.HasSuffix(v, "d") {
				args = append(args, 9100+i)
			} else {
				args = append(args, fmt.Sprintf("«A%d»", i))
			}
		}
		for _, l := range Langs {
			got := fmt.Sprintf(T(l, k), args...) // with no arguments, only %% may appear
			if strings.Contains(got, "%!") {
				t.Errorf("%s %q: %s", l, k, got)
			}
			for _, a := range args {
				if !strings.Contains(got, fmt.Sprint(a)) {
					t.Errorf("%s %q: %v is not shown in %q", l, k, a, got)
				}
			}
		}
	}
}

func TestLangCookie(t *testing.T) {
	for cookie, want := range map[string]string{"": "en", "en": "en", "bn": "bn", "hi": "hi", "ar": "ar", "fr": "en", "AR": "en"} {
		for _, name := range []string{Cookie, "lang", "staff_lang"} {
			r := httptest.NewRequest("GET", "/", nil)
			if cookie != "" {
				r.Header.Set("Cookie", name+"="+cookie)
			}
			if got := Lang(r); got != want {
				t.Errorf("guest %s=%q: %q, want %q", name, cookie, got, want)
			}
			if got := StaffLang(r); got != want {
				t.Errorf("staff %s=%q: %q, want %q", name, cookie, got, want)
			}
		}
	}
	// the old cookies keep their meaning: a staff page prefers staff_lang, a guest page lang, and the
	// new cookie beats both
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Cookie", "lang=bn; staff_lang=ar")
	if Lang(r) != "bn" || StaffLang(r) != "ar" {
		t.Errorf("old cookies: guest %s, staff %s", Lang(r), StaffLang(r))
	}
	r.Header.Set("Cookie", "lang=bn; staff_lang=ar; "+Cookie+"=hi")
	if Lang(r) != "hi" || StaffLang(r) != "hi" {
		t.Errorf("new cookie: guest %s, staff %s", Lang(r), StaffLang(r))
	}
}

// A choice counts only among the languages offered; otherwise the first offered one.
func TestFromRequestOffered(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Cookie", Cookie+"=bn")
	if got := FromRequest(r, false, []string{"en", "bn"}); got != "bn" {
		t.Errorf("bn offered: %s", got)
	}
	if got := FromRequest(r, false, []string{"en", "hi"}); got != "en" {
		t.Errorf("bn not offered: %s", got)
	}
	if got := FromRequest(httptest.NewRequest("GET", "/", nil), false, []string{"en", "ar"}); got != "en" {
		t.Errorf("no choice: %s", got)
	}
}

func TestNum(t *testing.T) {
	if Num("bn", 120) != "১২০" || Num("en", 120) != "120" || Num("hi", 7) != "7" || Num("ar", 7) != "7" {
		t.Error("wrong digits")
	}
}

func TestTFallsBack(t *testing.T) {
	if T("ar", "no_such_key") != "no_such_key" {
		t.Error("an unknown key is not returned as it is")
	}
	if T("fr", "table") != "Table" {
		t.Error("an unknown language does not fall back to English")
	}
	if T("hi", "table") != "टेबल" || T("ar", "table") != "طاولة" || T("bn", "table") != "টেবিল" {
		t.Error("wrong language")
	}
	if Dir("ar") != "rtl" || Dir("hi") != "ltr" || Dir("en") != "ltr" || Dir("bn") != "ltr" {
		t.Error("wrong direction")
	}
	for _, l := range Langs {
		if Name(l) == "" {
			t.Errorf("%s has no name", l)
		}
	}
}

func TestPick(t *testing.T) {
	cases := []struct{ lang, bn, en, want string }{
		{"bn", "ভাত", "Rice", "ভাত"},
		{"bn", "", "Rice", "Rice"},
		{"en", "ভাত", "Rice", "Rice"},
		{"en", "ভাত", "", "ভাত"},
		{"hi", "ভাত", "Rice", "Rice"},
		{"ar", "ভাত", "Rice", "Rice"},
		{"ar", "ভাত", "", "ভাত"},
	}
	for _, c := range cases {
		if got := Pick(c.lang, c.bn, c.en); got != c.want {
			t.Errorf("Pick(%q, %q, %q) = %q, want %q", c.lang, c.bn, c.en, got, c.want)
		}
	}
}

func TestOfferedByCountry(t *testing.T) {
	for country, want := range map[string]string{"BD": "en bn", "bd": "en bn", "IN": "en hi", "SA": "en ar", "AE": "en ar",
		"EG": "en ar", "MR": "en ar", "US": "en", "GB": "en", "": "en", "XX": "en"} {
		if got := strings.Join(Offered(country), " "); got != want {
			t.Errorf("%q: %s, want %s", country, got, want)
		}
	}
	if !KnownCountry("BD") || !KnownCountry("XX") || KnownCountry("US") {
		t.Error("wrong countries")
	}
	if Countries[len(Countries)-1].Code != "XX" {
		t.Error("Other is not last")
	}
}
