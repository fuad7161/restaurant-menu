// Package server holds the HTTP handlers: guest screens, staff screens and the owner dashboard.
package server

import (
	"bytes"
	"crypto/cipher"
	"fmt"
	"hash/fnv"
	"html/template"
	"io/fs"
	"log"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // the container image has no time zone files

	"bosho/internal/cache"
	"bosho/internal/config"
	"bosho/internal/database"
	"bosho/internal/mail"
	"bosho/internal/storage"
	"bosho/web"
)

type App struct {
	cfg    config.Config
	db     *database.DB
	photos *storage.Photos
	tpl    *template.Template
	ver    versionStore   // Redis change counter; nothing configured = no shortcut
	live   *liveHub       // live-update streams (see live.go)
	loc    *time.Location // restaurant-local time, used for "today" on the dashboard
	limits *limiter       // login attempts and guest taps (see middleware.go)
	mail   mail.Sender    // verify-email and reset-password emails (log only without RESEND_API_KEY)
	pwKey  cipher.AEAD    // encrypts staff passwords the owner can look up (see secret.go)
}

// New builds the app. ver may be nil (no Redis): refreshes then always query PostgreSQL.
func New(cfg config.Config, db *database.DB, photos *storage.Photos, ver *cache.Versions) (*App, error) {
	tpl, err := newTemplates()
	if err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation("Asia/Dhaka")
	if err != nil {
		loc = time.FixedZone("BDT", 6*3600)
	}
	a := &App{cfg: cfg, db: db, photos: photos, tpl: tpl, loc: loc, ver: ver, limits: newLimiter(), live: newLiveHub(),
		mail: mail.New(mail.Settings{BrevoKey: cfg.BrevoAPIKey, SMTPHost: cfg.SMTPHost, SMTPPort: cfg.SMTPPort, SMTPUser: cfg.SMTPUser,
			SMTPPassword: cfg.SMTPPassword, ResendKey: cfg.ResendAPIKey, From: cfg.EmailFrom})}
	slog.Info("email sender", "via", strings.TrimPrefix(fmt.Sprintf("%T", a.mail), "*mail."))
	if a.pwKey, err = a.passwordCipher(); err != nil {
		return nil, err
	}
	if cfg.Demo {
		a.seedDemo()
		if cfg.DemoBranches {
			a.seedDemoBranches()
		}
		if cfg.DemoShops {
			a.seedDemoShops()
			go a.seedDemoPhotos() // uploads take a while: don't hold up the start
		}
	}
	return a, nil
}

func init() {
	// The staff screens' web app manifest (Go does not know this extension).
	mime.AddExtensionType(".webmanifest", "application/manifest+json")
}

func newTemplates() (*template.Template, error) {
	return template.New("").Funcs(templateFuncs).ParseFS(web.Templates, "templates/*.html")
}

// Handler returns the router with every route registered.
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(web.Static, "static")
	files := http.StripPrefix("/static/", http.FileServerFS(static))
	mux.HandleFunc("GET /static/", func(w http.ResponseWriter, r *http.Request) {
		// Versioned links (see asset) and font files never change: cache them for a year.
		// Anything else, such as images named in the CSS, for a day.
		if r.URL.Query().Get("v") != "" || strings.HasPrefix(r.URL.Path, "/static/fonts/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=86400")
		}
		files.ServeHTTP(w, r)
	})
	// Browsers ask for /favicon.ico by themselves (pages also link the icons, see "icons").
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFileFS(w, r, static, "img/favicon.ico")
	})
	mux.HandleFunc("GET /icon/{name}", a.logoIcon(static))
	mux.HandleFunc("GET /uploads/{name}", func(w http.ResponseWriter, r *http.Request) {
		a.photos.Serve(w, r, r.PathValue("name"))
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		var one int
		if err := a.db.QueryRow(`SELECT 1`).Scan(&one); err != nil {
			http.Error(w, "database down", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET "+livePath, a.liveStream)
	a.guestRoutes(mux)
	a.seoRoutes(mux)
	mux.HandleFunc("GET /lang", a.langSwitch)
	a.staffRoutes(mux)
	a.googleRoutes(mux)
	a.emailRoutes(mux)
	a.ownerRoutes(mux)
	a.branchRoutes(mux)
	a.adminRoutes(mux)
	return a.protect(a.bumpOnWrite(mux))
}

// render writes a page or a fragment. Every page knows its language: when the handler's data
// (an M, or nil) names none, render adds the request's (see withLang).
func (a *App) render(w http.ResponseWriter, r *http.Request, name string, data any) {
	// The same for a tap that redraws a screen (the kitchen board after Accept): an error, which
	// shows the "something went wrong" toast, rather than an empty board.
	if m, ok := data.(M); ok && m[dbFailed] == true {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	if m, ok := data.(M); ok || data == nil {
		if m == nil {
			m = M{}
		}
		a.withLang(r, m)
		data = m
	}
	var buf bytes.Buffer
	if err := a.tpl.ExecuteTemplate(&buf, name, data); err != nil {
		log.Println("template", name, err)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

// renderPoll renders a fragment that the page refreshes every few seconds. The response carries
// a token in X-Hash (see poll.go); app.js sends it back as X-Seen on the next poll. When the HTML
// is unchanged the reply is 204 No Content, which htmx does not swap: no repaint, no flicker, and
// only a few bytes on the wire instead of the whole board.
// dbFailed is set (true) in a screen's data when a query behind it failed; see renderPoll.
const dbFailed = "dbFailed"

func (a *App) renderPoll(w http.ResponseWriter, r *http.Request, name string, data any) {
	// A screen whose data could not be read answers 503 instead of an empty list: the page keeps
	// what it shows (htmx does not swap in an error) and tries again at the next refresh, so a
	// database hiccup never shows the kitchen "no orders" while orders are waiting.
	if m, ok := data.(M); ok && m[dbFailed] == true {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	var buf bytes.Buffer
	if err := a.tpl.ExecuteTemplate(&buf, name, data); err != nil {
		log.Println("template", name, err)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
	h := fnv.New64a()
	h.Write(buf.Bytes())
	sum := strconv.FormatUint(h.Sum64(), 36)
	st, ok := r.Context().Value(pollKey{}).(pollState)
	if !ok {
		st = pollState{version: "-", slot: pollSlotNow(), who: pollWho(r)}
	}
	w.Header().Set("X-Hash", st.version+"."+st.slot+"."+st.who+"."+sum)
	w.Header().Set("Cache-Control", "no-store")
	if seen := strings.Split(r.Header.Get("X-Seen"), "."); len(seen) == 4 && seen[3] == sum {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

// base is the public address of the site, used inside QR codes.
func (a *App) base(r *http.Request) string {
	if a.cfg.BaseURL != "" {
		return a.cfg.BaseURL
	}
	return requestBase(r)
}

// requestBase is the address the browser used for this request. Google sign-in returns there, not to
// BASE_URL, so the state cookie set on that host is still there, and so a LAN BASE_URL (which Google
// refuses as a redirect) doesn't break sign-in on http://localhost.
func requestBase(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
