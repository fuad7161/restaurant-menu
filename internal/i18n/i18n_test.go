package i18n

import (
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// Every text has a Hindi and an Arabic version, and neither has a key English lacks.
func TestEveryLanguageHasEveryText(t *testing.T) {
	for name, m := range map[string]map[string]string{"hi": hiTexts, "ar": arTexts} {
		for k := range texts {
			if strings.TrimSpace(m[k]) == "" {
				t.Errorf("%s: %q is missing", name, k)
			}
		}
		for k := range m {
			if _, ok := texts[k]; !ok {
				t.Errorf("%s: %q is not an English key", name, k)
			}
		}
	}
	for k, s := range texts {
		if strings.TrimSpace(s[0]) == "" || strings.TrimSpace(s[1]) == "" {
			t.Errorf("%q: English or Bangla is empty", k)
		}
	}
}

var verb = regexp.MustCompile(`%(\[\d+\])?[sdv]`)

// A translation takes the same fmt arguments as the English: filled with distinct values, every
// value shows up and fmt reports no mistake (a "%!" in the result).
func TestTranslationsTakeTheSameArguments(t *testing.T) {
	for k := range texts {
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
		r := httptest.NewRequest("GET", "/", nil)
		if cookie != "" {
			r.Header.Set("Cookie", "lang="+cookie+"; staff_lang="+cookie)
		}
		if got := Lang(r); got != want {
			t.Errorf("guest cookie %q: %q, want %q", cookie, got, want)
		}
		if got := StaffLang(r); got != want {
			t.Errorf("staff cookie %q: %q, want %q", cookie, got, want)
		}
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
