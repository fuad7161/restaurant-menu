package i18n

import (
	"slices"
	"strings"
)

// Which languages a page offers depends on the country: the restaurant's country on its guest,
// staff and owner pages, the visitor's on the others (home, blog, login, sign-up, admin).

// arabCountries are the Arabic-speaking countries, where pages offer English and Arabic.
var arabCountries = []string{"SA", "AE", "QA", "KW", "BH", "OM", "JO", "LB", "EG", "IQ", "SY", "YE", "PS", "MA", "DZ", "TN", "LY", "SD", "MR"}

// Offered are the languages a page offers in a country, English first: English and Bangla in
// Bangladesh, English and Hindi in India, English and Arabic in Arab countries, English alone
// anywhere else (and when the country is unknown). One language means no language menu.
func Offered(country string) []string {
	switch c := strings.ToUpper(country); {
	case c == "BD":
		return []string{"en", "bn"}
	case c == "IN":
		return []string{"en", "hi"}
	case slices.Contains(arabCountries, c):
		return []string{"en", "ar"}
	}
	return []string{"en"}
}

// Country is a country a restaurant can be in, for the owner's profile.
type Country struct{ Code, Name string }

// Countries are the countries an owner can pick for their restaurant: the ones Bosho has a
// language for, by name, then "Other". The restaurant's country decides the languages its
// guests and staff are offered.
var Countries = func() []Country {
	names := map[string]string{
		"BD": "Bangladesh", "IN": "India", "SA": "Saudi Arabia", "AE": "United Arab Emirates", "QA": "Qatar",
		"KW": "Kuwait", "BH": "Bahrain", "OM": "Oman", "JO": "Jordan", "LB": "Lebanon", "EG": "Egypt", "IQ": "Iraq",
		"SY": "Syria", "YE": "Yemen", "PS": "Palestine", "MA": "Morocco", "DZ": "Algeria", "TN": "Tunisia",
		"LY": "Libya", "SD": "Sudan", "MR": "Mauritania",
	}
	var out []Country
	for code, name := range names {
		out = append(out, Country{code, name})
	}
	slices.SortFunc(out, func(a, b Country) int { return strings.Compare(a.Name, b.Name) })
	return append(out, Country{"XX", "Other"})
}()

// KnownCountry reports whether code is one of Countries.
func KnownCountry(code string) bool {
	return slices.ContainsFunc(Countries, func(c Country) bool { return c.Code == code })
}
