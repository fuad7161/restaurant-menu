package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Every page links the tab icon, and /favicon.ico (which browsers ask for by themselves) is served.
func TestFavicon(t *testing.T) {
	tpl, err := newTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"home", "login", "signup"} {
		var b bytes.Buffer
		if err := tpl.ExecuteTemplate(&b, name, M{}); err != nil {
			t.Fatal(name, err)
		}
		if !strings.Contains(b.String(), `rel="icon"`) {
			t.Errorf("%s: no favicon link", name)
		}
	}
	var b bytes.Buffer
	if err := tpl.ExecuteTemplate(&b, "ghead", M{"R": Restaurant{}, "Lang": "en"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `rel="icon"`) {
		t.Error("guest pages: no favicon link")
	}

	// With a logo, the guest pages (and the staff pages, through phead) ask for the round logo icon.
	b.Reset()
	if err := tpl.ExecuteTemplate(&b, "ghead", M{"R": Restaurant{Logo: "0123456789abcdef01234567-l.jpg"}, "Lang": "en"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `href="/icon/0123456789abcdef01234567-l.jpg"`) || strings.Contains(b.String(), "favicon.ico") {
		t.Error("guest pages with a logo: want only the logo icon")
	}

	a := &App{}
	// A name that is not an upload, or a logo that cannot be read, gets the ব icon, not cached.
	for _, path := range []string{"/icon/secret.txt", "/icon/0123456789abcdef01234567.png"} {
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" || w.Body.Len() == 0 {
			t.Errorf("%s: %d %q", path, w.Code, w.Header().Get("Cache-Control"))
		}
	}
	for _, path := range []string{"/favicon.ico", asset("img/favicon.ico"), asset("img/favicon-64.png")} {
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != http.StatusOK || w.Body.Len() == 0 {
			t.Errorf("%s: %d, %d bytes", path, w.Code, w.Body.Len())
		}
	}
}
