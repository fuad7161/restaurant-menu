package server

import (
	"net/http"
	"strings"

	"bosho/internal/i18n"
)

// Languages on the server side: which language a page is in and the link that changes it.

// isStaffPath reports whether a path belongs to the staff, owner or admin screens, where the old
// "staff_lang" cookie still counts first (see i18n.Chosen).
func isStaffPath(p string) bool {
	return strings.HasPrefix(p, "/staff") || strings.HasPrefix(p, "/owner") || strings.HasPrefix(p, "/admin")
}

// pageLang is the language of a page that is not tied to a restaurant: the visitor's choice.
func (a *App) pageLang(r *http.Request) string {
	return i18n.FromRequest(r, isStaffPath(r.URL.Path), nil)
}

// withLang fills in "Lang" when the handler left it out: the staff member's language on staff
// pages, the visitor's otherwise.
func (a *App) withLang(r *http.Request, m M) {
	if l, _ := m["Lang"].(string); l != "" {
		return
	}
	if s, ok := m["Staff"].(*Staff); ok && s != nil && s.Lang != "" {
		m["Lang"] = s.Lang
		return
	}
	if r != nil {
		m["Lang"] = a.pageLang(r)
		return
	}
	m["Lang"] = i18n.Default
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
