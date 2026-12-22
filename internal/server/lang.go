package server

import (
	"net/http"
	"strings"

	"bosho/internal/geo"
	"bosho/internal/i18n"
)

// Languages on the server side: which language a page is in and the link that changes it.

// isStaffPath reports whether a path belongs to the staff, owner or admin screens, where the old
// "staff_lang" cookie still counts first (see i18n.Chosen).
func isStaffPath(p string) bool {
	return strings.HasPrefix(p, "/staff") || strings.HasPrefix(p, "/owner") || strings.HasPrefix(p, "/admin")
}

// visitorCountry is the country the visitor is in ("BD"), or "" when unknown: COUNTRY_OVERRIDE
// when set (for testing); else Cloudflare's CF-IPCountry header, when Cloudflare is in front
// (TRUST_PROXY=1); else the built-in IP database. Never an outside service, and never a reason to
// redirect or hide a page: search engines crawl from the US and must see every page.
func (a *App) visitorCountry(r *http.Request) string {
	if a.cfg.CountryOverride != "" {
		return a.cfg.CountryOverride
	}
	if a.cfg.TrustProxy {
		// Cloudflare sends "XX" for unknown and "T1" for Tor
		if c := strings.ToUpper(r.Header.Get("CF-IPCountry")); len(c) == 2 && c != "XX" && c != "T1" {
			return c
		}
	}
	if ip, ok := a.clientIP(r); ok {
		return geo.Country(ip.String())
	}
	return ""
}

// visitorLangs are the languages offered on a page that belongs to no restaurant (home, blog,
// login, sign-up, admin): those of the visitor's country.
func (a *App) visitorLangs(r *http.Request) []string { return i18n.Offered(a.visitorCountry(r)) }

// pageLang is the language of a page that belongs to no restaurant: the visitor's choice among
// the languages of their country, else English.
func (a *App) pageLang(r *http.Request) string {
	return i18n.FromRequest(r, isStaffPath(r.URL.Path), a.visitorLangs(r))
}

// withLang fills in what every page needs for its language, when the handler left it out:
//   - Lang: the staff member's language on staff pages, the visitor's otherwise;
//   - Langs: the languages its language menu offers (the restaurant's country's on staff pages,
//     the visitor's country's otherwise; one language means no menu);
//   - Path: the page's own address, where the language menu comes back to.
func (a *App) withLang(r *http.Request, m M) {
	s, _ := m["Staff"].(*Staff)
	if l, _ := m["Lang"].(string); l == "" {
		switch {
		case s != nil && s.Lang != "":
			m["Lang"] = s.Lang
		case r != nil:
			m["Lang"] = a.pageLang(r)
		default:
			m["Lang"] = i18n.Default
		}
	}
	if _, ok := m["Langs"]; !ok {
		switch {
		case s != nil:
			m["Langs"] = s.R.Langs()
		case r != nil:
			m["Langs"] = a.visitorLangs(r)
		default:
			m["Langs"] = []string{i18n.Default}
		}
	}
	if _, ok := m["Path"]; !ok && r != nil {
		m["Path"] = r.URL.RequestURI()
	}
}

// setLang keeps the visitor's language in the one language cookie, for every page.
func setLang(w http.ResponseWriter, r *http.Request, l string) {
	if !i18n.Supported(l) {
		l = i18n.Default
	}
	setCookie(w, r, &http.Cookie{Name: i18n.Cookie, Value: l, MaxAge: 365 * 86400, HttpOnly: true})
}

// localPath is next when it is a path on this site ("/owner/menu", "/login"), else fallback. It
// keeps the language link from sending anyone to another site. Unlike safeNext it allows the
// home, login and sign-up pages, which have a language menu too.
func localPath(next, fallback string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/\\") ||
		strings.ContainsAny(next, "\r\n") || strings.HasPrefix(next, "/lang") {
		return fallback
	}
	return next
}

// langSwitch is GET /lang?l=bn&next=/owner: it keeps the language and goes back to the page.
func (a *App) langSwitch(w http.ResponseWriter, r *http.Request) {
	setLang(w, r, r.URL.Query().Get("l"))
	http.Redirect(w, r, localPath(r.URL.Query().Get("next"), "/"), http.StatusSeeOther)
}
