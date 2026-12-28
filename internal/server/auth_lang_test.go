package server

import (
	"net/http/httptest"
	"strings"
	"testing"

	"bosho/internal/config"
	"bosho/internal/i18n"
)

// The login, sign-up and password pages are in the visitor's language, right to left in Arabic,
// with a language menu when the country offers more than English.
func TestAuthPagesLanguage(t *testing.T) {
	tpl, err := newTemplates()
	if err != nil {
		t.Fatal(err)
	}
	a := &App{cfg: config.Config{CountryOverride: "SA"}, tpl: tpl}
	get := func(name, lang string, data M) string {
		t.Helper()
		r := httptest.NewRequest("GET", "/"+name, nil)
		if lang != "" {
			r.Header.Set("Cookie", i18n.Cookie+"="+lang)
		}
		w := httptest.NewRecorder()
		a.render(w, r, name, data)
		if w.Code != 200 {
			t.Fatalf("%s in %s: status %d: %s", name, lang, w.Code, w.Body)
		}
		return w.Body.String()
	}

	login := get("login", "ar", M{"Err": i18n.T("ar", "u_err_wrong")})
	for _, want := range []string{`<html lang="ar" dir="rtl">`, "سجّل الدخول لإدارة مطعمك", "رقم الهاتف أو كلمة المرور غير صحيحة", `action="/lang"`} {
		if !strings.Contains(login, want) {
			t.Errorf("Arabic login page: missing %q", want)
		}
	}
	if strings.Contains(login, "Welcome back") {
		t.Error("Arabic login page: still in English")
	}

	for _, name := range []string{"signup", "forgot", "reset", "verified"} {
		if p := get(name, "ar", M{}); !strings.Contains(p, `<html lang="ar" dir="rtl">`) || !strings.Contains(p, `action="/lang"`) {
			t.Errorf("Arabic %s page: not right to left, or no language menu", name)
		}
	}

	// English stays as it was.
	if p := get("reset", "en", M{"Bad": true}); !strings.Contains(p, "This link doesn't work") || !strings.Contains(p, `<html lang="en" dir="ltr">`) {
		t.Error("English reset page: wording changed")
	}

	// Elsewhere only English: no menu, and an Arabic cookie doesn't count.
	a.cfg.CountryOverride = "US"
	if p := get("login", "ar", M{}); !strings.Contains(p, `<html lang="en" dir="ltr">`) || strings.Contains(p, `action="/lang"`) {
		t.Error("login page in the US: want English and no language menu")
	}
}

// The owner emails are in the language asked for, right to left in Arabic.
func TestLinkEmailLanguage(t *testing.T) {
	m := linkEmail("hi", "reset_password", "Karim", "k@example.com", "https://bosho.example/reset?token=x")
	if m.ReplyTo != contact.Email || !strings.Contains(m.HTML, "mailto:"+contact.Email) || !strings.Contains(m.Text, contact.Email) {
		t.Errorf("the email does not say how to reach Bosho: reply to %q\n%s", m.ReplyTo, m.Text)
	}
	if m.Subject != "नया Bosho पासवर्ड सेट करें" {
		t.Errorf("Hindi reset email: subject %q", m.Subject)
	}
	if !strings.Contains(m.Text, "नमस्ते Karim,") || !strings.Contains(m.HTML, `lang="hi"`) || !strings.Contains(m.HTML, "https://bosho.example/reset?token=x") {
		t.Errorf("Hindi reset email: body %q", m.Text)
	}
	if m := linkEmail("ar", "verify", "Karim", "k@example.com", "https://x/v"); !strings.Contains(m.HTML, `dir="rtl" lang="ar"`) || m.Subject != i18n.T("ar", "u_mail_verify_subj") {
		t.Errorf("Arabic verify email: %q %q", m.Subject, m.HTML)
	}
	if m := linkEmail("en", "verify", "Karim", "k@example.com", "https://x/v"); m.Subject != "Confirm your email for Bosho" || !strings.Contains(m.HTML, `dir="ltr" lang="en"`) {
		t.Errorf("English verify email: %q", m.Subject)
	}
}
