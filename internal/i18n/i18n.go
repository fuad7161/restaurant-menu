// Package i18n holds Bosho's languages and their texts.
//
// One registry (languages) says, for each language, its code, its name in its own script, its
// writing direction, its digits and its font. The texts are a lookup by language (en.go, bn.go,
// hi.go, ar.go, all with the same keys); English stands in for any text a language lacks.
// Which languages a page offers depends on the country (country.go); which one it shows is the
// visitor's choice, kept in one cookie for every page (FromRequest).
package i18n

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
)

// Language is one language Bosho speaks.
type Language struct {
	Code   string // "en", "bn", "hi", "ar": the HTML lang attribute and the cookie value
	Name   string // its name in its own script, for the language menu: "বাংলা"
	Dir    string // "ltr", or "rtl" for Arabic
	Digits string // the digits numbers are written in on its home page: "latn" or "beng"
	Font   string // the extra font stylesheet in web/static/fonts it needs ("fonts-hi.css"), or "" when fonts.css covers it
	Locale string // the og:locale of its pages: "bn_BD"
}

// languages is the registry, in the order a language menu lists them. English comes first: it is
// the fallback for every missing text and the default language.
var languages = []Language{
	{Code: "en", Name: "English", Dir: "ltr", Digits: "latn", Locale: "en_US"},
	{Code: "bn", Name: "বাংলা", Dir: "ltr", Digits: "beng", Locale: "bn_BD"},
	{Code: "hi", Name: "हिन्दी", Dir: "ltr", Digits: "latn", Font: "fonts-hi.css", Locale: "hi_IN"},
	{Code: "ar", Name: "العربية", Dir: "rtl", Digits: "latn", Font: "fonts-ar.css", Locale: "ar_AR"},
}

// texts are every language's texts, by language code. The guest and staff service texts are in
// en.go, bn.go, hi.go and ar.go; the other areas (owner pages, admin, login and sign-up, emails)
// each keep theirs in one file of their own and add them with addArea.
var texts = map[string]map[string]string{"en": enTexts, "bn": bnTexts, "hi": hiTexts, "ar": arTexts}

// addArea adds one area's texts, given by language code then key, to texts. It is called from the
// area files' init functions. A key that is already taken is a mistake in the code: it panics, so
// the tests catch it.
func addArea(area map[string]map[string]string) {
	for lang, m := range area {
		dst, ok := texts[lang]
		if !ok {
			panic("i18n: texts for unknown language " + lang)
		}
		for k, v := range m {
			if _, dup := dst[k]; dup {
				panic("i18n: text key used twice: " + k)
			}
			dst[k] = v
		}
	}
}

// Default is the language of a visitor who has not picked one.
const Default = "en"

// Langs are the codes of every language, in registry order.
var Langs = func() []string {
	var out []string
	for _, l := range languages {
		out = append(out, l.Code)
	}
	return out
}()

// Get is the registry entry for code; an unknown code gets English.
func Get(code string) Language {
	for _, l := range languages {
		if l.Code == code {
			return l
		}
	}
	return languages[0]
}

// Supported reports whether code is a language in the registry.
func Supported(code string) bool { return slices.Contains(Langs, code) }

// Name is a language's name in that language: "हिन्दी" for "hi".
func Name(code string) string { return Get(code).Name }

// Dir is the writing direction of a language, for the HTML dir attribute: "rtl" for Arabic,
// "ltr" for the others.
func Dir(code string) string { return Get(code).Dir }

var bengaliDigits = strings.NewReplacer("0", "০", "1", "১", "2", "২", "3", "৩", "4", "৪", "5", "৫", "6", "৬", "7", "৭", "8", "৮", "9", "৯")

// Num writes n in the language's digits: Bangla digits for Bangla, 0 to 9 for the others.
func Num(code string, n int) string {
	s := strconv.Itoa(n)
	if Get(code).Digits == "beng" {
		return bengaliDigits.Replace(s)
	}
	return s
}

// T is the text for key in lang. A text missing in lang falls back to English (the tests make
// sure none is missing), and an unknown key is returned as it is.
func T(lang, key string) string {
	if s, ok := texts[lang][key]; ok {
		return s
	}
	if s, ok := enTexts[key]; ok {
		return s
	}
	return key
}

// Pick chooses between a name the owner typed in Bangla and in English (dishes, categories):
// the Bangla one for a Bangla reader, the English one for everyone else, falling back to
// whichever exists.
func Pick(lang, bn, en string) string {
	if lang == "bn" && bn != "" || en == "" {
		return bn
	}
	return en
}

// Cookie is the cookie that keeps a visitor's language on every page: guest, staff, owner and
// admin. It replaces "lang" (guest screens) and "staff_lang" (staff screens), which are still
// read so nobody loses their choice.
const Cookie = "bosho_lang"

// Chosen is the language the visitor picked: the Cookie, or else the old cookie of this kind of
// page ("staff_lang" first on staff pages, "lang" first elsewhere). "" when none names a language.
func Chosen(r *http.Request, staff bool) string {
	order := []string{Cookie, "lang", "staff_lang"}
	if staff {
		order = []string{Cookie, "staff_lang", "lang"}
	}
	for _, name := range order {
		if c, err := r.Cookie(name); err == nil && Supported(c.Value) {
			return c.Value
		}
	}
	return ""
}

// FromRequest is the language to show: the visitor's choice when it is one of offered, else the
// first offered language (English). With no offered list every language is allowed.
func FromRequest(r *http.Request, staff bool, offered []string) string {
	l := Chosen(r, staff)
	if l != "" && (offered == nil || slices.Contains(offered, l)) {
		return l
	}
	if len(offered) > 0 {
		return offered[0]
	}
	return Default
}

// Lang is the guest's language, with every language allowed (see FromRequest).
func Lang(r *http.Request) string { return FromRequest(r, false, nil) }

// StaffLang is a staff member's language, with every language allowed (see FromRequest).
func StaffLang(r *http.Request) string { return FromRequest(r, true, nil) }
