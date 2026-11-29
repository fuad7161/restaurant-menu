package server

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bosho/internal/config"
)

// Ordinary requests are logged only with LOG_REQUESTS=1; errors always are; queries never are.
func TestLogRequests(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("hi")) })
	fail := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "x", 500) })
	hit := func(a *App, h http.Handler, path string) string {
		buf.Reset()
		a.logRequests(h).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil))
		return buf.String()
	}

	quiet, loud := &App{}, &App{cfg: config.Config{LogRequests: true}}
	if s := hit(quiet, ok, "/owner"); s != "" {
		t.Errorf("default, ordinary request logged: %s", s)
	}
	if s := hit(quiet, fail, "/owner"); !strings.Contains(s, "level=WARN") || !strings.Contains(s, "status=500") {
		t.Errorf("default, error not logged as a warning: %s", s)
	}
	s := hit(loud, ok, "/reset?token=secret")
	if !strings.Contains(s, "level=INFO") || !strings.Contains(s, "path=/reset") || !strings.Contains(s, "status=200") {
		t.Errorf("LOG_REQUESTS=1, ordinary request: %s", s)
	}
	if strings.Contains(s, "secret") {
		t.Errorf("query string logged: %s", s)
	}
}
