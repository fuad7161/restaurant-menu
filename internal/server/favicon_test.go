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

	a := &App{}
	for _, path := range []string{"/favicon.ico", asset("img/favicon.ico"), asset("img/favicon-32.png")} {
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != http.StatusOK || w.Body.Len() == 0 {
			t.Errorf("%s: %d, %d bytes", path, w.Code, w.Body.Len())
		}
	}
}
