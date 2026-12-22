package server

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"bosho/internal/i18n"
)

// Sign in and sign up with Google, for owners. It is the OAuth authorization code flow of Google's
// OpenID Connect, done with net/http only, and is offered only when GOOGLE_CLIENT_ID and
// GOOGLE_CLIENT_SECRET are set. Staff log in with their phone number (they have no email).
//
//   - A Google account whose email is an owner's account email logs in, from any page that offers it.
//   - Any other Google account goes to the signup page with the name and the confirmed email filled
//     in (googleSignup carries them, encrypted, in a cookie for 30 minutes); the owner adds the
//     restaurant name and phone, and a password only if they want one.

// Google's addresses; tests point them at a fake server.
var (
	googleAuthURL  = "https://accounts.google.com/o/oauth2/v2/auth"
	googleTokenURL = "https://oauth2.googleapis.com/token"
)

const googleCallback = "/auth/google/callback"

func (a *App) googleOn() bool { return a.cfg.GoogleClientID != "" && a.cfg.GoogleClientSecret != "" }

func (a *App) googleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /auth/google", a.googleStart)
	mux.HandleFunc("GET "+googleCallback, a.googleCallback)
}

// googleStart sends the browser to Google. A random state, kept in a short-lived cookie, ties the
// answer to this browser, so nobody can log someone else in with their own Google login. The cookie
// also keeps the page to go to afterwards (?next=) and the page the button was on (?from=), where
// a problem is shown.
func (a *App) googleStart(w http.ResponseWriter, r *http.Request) {
	if !a.googleOn() {
		http.NotFound(w, r)
		return
	}
	state := randToken(24)
	setCookie(w, r, &http.Cookie{Name: "bosho_gstate", Value: state + "|" + googleFrom(r.URL.Query().Get("from")) + "|" + safeNext(r.URL.Query().Get("next")),
		MaxAge: 600, HttpOnly: true})
	q := url.Values{
		"client_id":     {a.cfg.GoogleClientID},
		"redirect_uri":  {requestBase(r) + googleCallback},
		"response_type": {"code"},
		"scope":         {"openid email profile"},
		"state":         {state},
		"prompt":        {"select_account"},
	}
	http.Redirect(w, r, googleAuthURL+"?"+q.Encode(), http.StatusSeeOther)
}

func (a *App) googleCallback(w http.ResponseWriter, r *http.Request) {
	if !a.googleOn() {
		http.NotFound(w, r)
		return
	}
	var state, from, next string
	if c, err := r.Cookie("bosho_gstate"); err == nil {
		parts := strings.SplitN(c.Value, "|", 3)
		if len(parts) == 3 {
			state, from, next = parts[0], googleFrom(parts[1]), safeNext(parts[2])
		}
	}
	setCookie(w, r, &http.Cookie{Name: "bosho_gstate", MaxAge: -1, HttpOnly: true})
	// fail shows the page the button was on with the problem, msg being its text key.
	fail := func(msg string) {
		if from == "" {
			from = "login"
		}
		a.render(w, r, from, M{"Err": i18n.T(a.pageLang(r), msg), "Google": true, "Next": next})
	}
	q := r.URL.Query()
	if q.Get("error") != "" {
		fail("u_err_google_stop")
		return
	}
	if state == "" || q.Get("state") != state || q.Get("code") == "" {
		fail("u_err_google_slow")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	g, err := a.googleUser(ctx, q.Get("code"), requestBase(r)+googleCallback)
	if err != nil {
		slog.Warn("google login", "err", err)
		fail("u_err_google_fail")
		return
	}
	var id, verified int64
	var role, status string
	err = a.db.QueryRow(`SELECT u.id,u.role,r.status,u.email_verified_at FROM staff_users u JOIN restaurants r ON r.id=u.restaurant_id
		WHERE lower(u.email)=lower(?) ORDER BY u.id LIMIT 1`, g.Email).Scan(&id, &role, &status, &verified)
	if err != nil {
		// No account yet: finish signing up, with what Google told us filled in.
		a.setGoogleSignup(w, r, googleSignup{Email: g.Email, Name: g.Name, Exp: time.Now().Add(30 * time.Minute).Unix()})
		http.Redirect(w, r, "/signup", http.StatusSeeOther)
		return
	}
	if status == "archived" && role != "owner" {
		fail("u_err_archived")
		return
	}
	// An account whose email nobody has confirmed is not opened by Google: anyone can type any
	// email at sign-up, so whoever did so first would share the account with the real owner of the
	// address (and still know its password). The owner logs in with their phone and confirms the
	// email on My account; from then on Google works.
	if verified == 0 {
		fail("u_err_google_unconfirmed")
		return
	}
	clearGoogleSignup(w, r)
	a.startStaffSession(w, r, id)
	if next == "" {
		next = staffHome(role)
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

// googleFrom accepts only the pages that offer the Google button.
func googleFrom(page string) string {
	switch page {
	case "login", "signup", "forgot":
		return page
	}
	return ""
}

// googleUser trades the code for Google's ID token and returns the confirmed email and name. The token
// comes straight from Google over HTTPS, so its signature need not be checked (OpenID Connect
// Core 3.1.3.7); its audience, issuer and expiry still are.
func (a *App) googleUser(ctx context.Context, code, redirect string) (googleID, error) {
	form := url.Values{
		"code":          {code},
		"client_id":     {a.cfg.GoogleClientID},
		"client_secret": {a.cfg.GoogleClientSecret},
		"redirect_uri":  {redirect},
		"grant_type":    {"authorization_code"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, googleTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return googleID{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return googleID{}, err
	}
	defer resp.Body.Close()
	var tok struct {
		IDToken string `json:"id_token"`
		Error   string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return googleID{}, err
	}
	if resp.StatusCode != http.StatusOK || tok.IDToken == "" {
		return googleID{}, fmt.Errorf("token exchange: %d %s", resp.StatusCode, tok.Error)
	}
	return parseGoogleID(tok.IDToken, a.cfg.GoogleClientID, time.Now())
}

// googleID is who Google says signed in.
type googleID struct{ Email, Name string }

// parseGoogleID reads the email and name from an ID token that came straight from Google.
func parseGoogleID(idToken, clientID string, at time.Time) (googleID, error) {
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return googleID{}, errors.New("id token: not a JWT")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return googleID{}, fmt.Errorf("id token: %w", err)
	}
	var c struct {
		Iss      string `json:"iss"`
		Aud      string `json:"aud"`
		Exp      int64  `json:"exp"`
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
		Name     string `json:"name"`
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return googleID{}, fmt.Errorf("id token: %w", err)
	}
	switch {
	case c.Iss != "https://accounts.google.com" && c.Iss != "accounts.google.com":
		return googleID{}, errors.New("id token: wrong issuer " + c.Iss)
	case c.Aud != clientID:
		return googleID{}, errors.New("id token: made for another app")
	case c.Exp < at.Unix():
		return googleID{}, errors.New("id token: expired")
	case c.Email == "" || !c.Verified || validEmail(c.Email) == "":
		return googleID{}, errors.New("id token: email not confirmed by Google")
	}
	return googleID{Email: c.Email, Name: clean(c.Name, 40)}, nil
}

// googleSignup is a Google account on its way through the signup form.
type googleSignup struct {
	Email string `json:"e"`
	Name  string `json:"n"`
	Exp   int64  `json:"x"`
}

// The cookie is sealed with the app's AES-GCM key, so the browser can neither read nor change the
// email in it; the extra label keeps a sealed staff password from passing as one.
var googleSignupLabel = []byte("bosho google signup")

func (a *App) setGoogleSignup(w http.ResponseWriter, r *http.Request, g googleSignup) {
	plain, _ := json.Marshal(g)
	nonce := make([]byte, a.pwKey.NonceSize())
	rand.Read(nonce)
	setCookie(w, r, &http.Cookie{Name: "bosho_gsignup", Value: base64.RawURLEncoding.EncodeToString(a.pwKey.Seal(nonce, nonce, plain, googleSignupLabel)),
		MaxAge: 1800, HttpOnly: true})
}

// googleSignupOf returns the Google account this browser is signing up with, if any.
func (a *App) googleSignupOf(r *http.Request) (googleSignup, bool) {
	var g googleSignup
	c, err := r.Cookie("bosho_gsignup")
	if err != nil {
		return g, false
	}
	b, err := base64.RawURLEncoding.DecodeString(c.Value)
	n := a.pwKey.NonceSize()
	if err != nil || len(b) < n {
		return g, false
	}
	plain, err := a.pwKey.Open(nil, b[:n], b[n:], googleSignupLabel)
	if err != nil || json.Unmarshal(plain, &g) != nil || g.Exp < time.Now().Unix() || g.Email == "" {
		return googleSignup{}, false
	}
	return g, true
}

func clearGoogleSignup(w http.ResponseWriter, r *http.Request) {
	setCookie(w, r, &http.Cookie{Name: "bosho_gsignup", MaxAge: -1, HttpOnly: true})
}
