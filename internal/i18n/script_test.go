package i18n

import (
	"testing"
	"unicode"
)

// A letter from an unrelated script (a Hebrew letter in Arabic, Bangla in Hindi) is a typing or
// machine-translation slip that a reader sees as a broken word.
func TestTextsUseTheirOwnScript(t *testing.T) {
	foreign := map[string][]*unicode.RangeTable{
		"en": {unicode.Hebrew, unicode.Arabic, unicode.Devanagari, unicode.Bengali, unicode.Cyrillic, unicode.Han},
		"bn": {unicode.Hebrew, unicode.Arabic, unicode.Devanagari, unicode.Cyrillic, unicode.Han},
		"hi": {unicode.Hebrew, unicode.Arabic, unicode.Bengali, unicode.Cyrillic, unicode.Han},
		"ar": {unicode.Hebrew, unicode.Devanagari, unicode.Bengali, unicode.Cyrillic, unicode.Han},
	}
	for lang, m := range texts {
		for k, v := range m {
			for _, r := range v {
				if unicode.In(r, foreign[lang]...) {
					t.Errorf("%s %s: %q does not belong in %q", lang, k, r, v)
					break
				}
			}
		}
	}
}
