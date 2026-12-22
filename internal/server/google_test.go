package server

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func fakeIDToken(claims map[string]any) string {
	b, _ := json.Marshal(claims)
	return "eyJhbGciOiJSUzI1NiJ9." + base64.RawURLEncoding.EncodeToString(b) + ".sig"
}

func TestGoogleIDEmail(t *testing.T) {
	at := time.Unix(1_000_000, 0)
	good := map[string]any{"iss": "https://accounts.google.com", "aud": "cid", "exp": 1_000_100,
		"email": "owner@example.com", "email_verified": true, "name": "Rahim Uddin"}
	if got, err := parseGoogleID(fakeIDToken(good), "cid", at); err != nil || got.Email != "owner@example.com" || got.Name != "Rahim Uddin" {
		t.Fatalf("good token: %+v %v", got, err)
	}
	for name, change := range map[string]map[string]any{
		"other app":     {"aud": "someone-else"},
		"other issuer":  {"iss": "https://evil.example"},
		"expired":       {"exp": 999_000},
		"not confirmed": {"email_verified": false},
		"no email":      {"email": ""},
	} {
		c := map[string]any{}
		for k, v := range good {
			c[k] = v
		}
		for k, v := range change {
			c[k] = v
		}
		if _, err := parseGoogleID(fakeIDToken(c), "cid", at); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := parseGoogleID("not-a-token", "cid", at); err == nil {
		t.Error("garbage accepted")
	}
}

// googleFlow is a fake Google for one test: whoever signs in is *email.
func googleFlow(t *testing.T, a *App, srv *httptest.Server, email *string) (start func(c *tclient, from, next string) string) {
	t.Helper()
	a.cfg.GoogleClientID, a.cfg.GoogleClientSecret = "cid", "secret"
	google := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.FormValue("code") != "good-code" || r.FormValue("client_secret") != "secret" {
			w.WriteHeader(400)
			w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"id_token": fakeIDToken(map[string]any{
			"iss": "https://accounts.google.com", "aud": "cid", "exp": time.Now().Add(time.Hour).Unix(),
			"email": *email, "email_verified": true, "name": "Rahim Uddin"})})
	}))
	t.Cleanup(google.Close)
	oldAuth, oldToken := googleAuthURL, googleTokenURL
	googleAuthURL, googleTokenURL = google.URL+"/auth", google.URL+"/token"
	t.Cleanup(func() { googleAuthURL, googleTokenURL = oldAuth, oldToken })

	// start presses the Google button and returns the state Google would be given.
	return func(c *tclient, from, next string) string {
		t.Helper()
		c.c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		defer func() { c.c.CheckRedirect = nil }()
		resp, err := c.c.Get(c.url + "/auth/google?from=" + from + "&next=" + url.QueryEscape(next))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		loc, _ := url.Parse(resp.Header.Get("Location"))
		if !strings.HasPrefix(loc.String(), google.URL+"/auth") || loc.Query().Get("redirect_uri") != srv.URL+googleCallback {
			t.Fatalf("sent to %s", loc)
		}
		return loc.Query().Get("state")
	}
}

// TestGoogleLogin: an owner whose account email is the Google email gets in; a wrong state does not.
func TestGoogleLogin(t *testing.T) {
	a, srv := testApp(t)
	email := "owner@example.com"
	start := googleFlow(t, a, srv, &email)
	if _, err := a.db.Exec(`UPDATE staff_users SET email='Owner@Example.com' WHERE phone='01700000000'`); err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"/login", "/signup", "/forgot"} {
		if !strings.Contains(newTClient(t, srv).get(page), "/auth/google?from=") {
			t.Errorf("%s has no Google button", page)
		}
	}

	owner := newTClient(t, srv)
	start(owner, "login", "/owner/tables")
	if b := owner.get(googleCallback + "?code=good-code&state=wrong"); !strings.Contains(b, "took too long") {
		t.Fatal("wrong state accepted")
	}
	// An account email nobody confirmed does not let Google in: someone else may have typed it.
	a.db.Exec(`UPDATE staff_users SET email_verified_at=0 WHERE phone='01700000000'`)
	state := start(owner, "login", "/owner/tables")
	if b := owner.get(googleCallback + "?code=good-code&state=" + state); !strings.Contains(b, "isn&#39;t confirmed yet") {
		t.Fatal("no message for an unconfirmed email:\n" + b)
	}
	if a.currentStaffByJar(owner) != "" {
		t.Fatal("Google logged into an account whose email nobody confirmed")
	}
	a.db.Exec(`UPDATE staff_users SET email_verified_at=? WHERE phone='01700000000'`, now())
	state = start(owner, "login", "/owner/tables")
	owner.get(googleCallback + "?code=good-code&state=" + state)
	if a.currentStaffByJar(owner) != "01700000000" {
		t.Fatal("owner not logged in after Google")
	}

	// A cancelled sign-in shows its message on the page it started from.
	other := newTClient(t, srv)
	start(other, "signup", "")
	if b := other.get(googleCallback + "?error=access_denied"); !strings.Contains(b, "was cancelled") || !strings.Contains(b, "Set up your restaurant") {
		t.Error("cancel not shown on the signup page")
	}
}

// TestGoogleSignup: a new Google account goes to a prefilled signup, ends up with a confirmed email
// and no password, can set one without a current one, and can't swap the email on the way.
func TestGoogleSignup(t *testing.T) {
	a, srv := testApp(t)
	email := "new.owner@example.com"
	start := googleFlow(t, a, srv, &email)

	c := newTClient(t, srv)
	state := start(c, "login", "")
	b := c.get(googleCallback + "?code=good-code&state=" + state)
	if !strings.Contains(b, "Finish setting up") || !strings.Contains(b, "new.owner@example.com") || strings.Contains(b, `name="name"`) {
		t.Fatal("not sent to a prefilled signup:\n" + b)
	}
	if a.currentStaffByJar(c) != "" {
		t.Fatal("logged in before signing up")
	}
	if strings.Contains(b, `name="password"`) {
		t.Error("Google signup asks for a password")
	}
	// The email (and any password) sent with the form is ignored: the one Google confirmed is used.
	// The page asks no name: the owner's name is the one on the Google account.
	c.do("POST", "/signup", url.Values{"restaurant": {"Rahim's Kitchen"}, "phone": {"01811111111"},
		"email": {"someone.else@example.com"}, "password": {"sent-anyway-1"}})
	if a.currentStaffByJar(c) != "01811111111" {
		t.Fatal("not logged in after Google signup")
	}
	var got, name string
	var verified int64
	var pwSet bool
	a.db.QueryRow(`SELECT email,name,email_verified_at,password_set FROM staff_users WHERE phone='01811111111'`).Scan(&got, &name, &verified, &pwSet)
	if got != "new.owner@example.com" || name != "Rahim Uddin" || verified == 0 || pwSet {
		t.Fatalf("saved email %q name %q verified %d password_set %v", got, name, verified, pwSet)
	}
	if b := c.get("/staff/account"); !strings.Contains(b, "Set a password") {
		t.Error("account page doesn't offer to set a password")
	}
	c.do("POST", "/staff/account/password", url.Values{"password": {"newpass123"}})
	a.db.QueryRow(`SELECT password_set FROM staff_users WHERE phone='01811111111'`).Scan(&pwSet)
	if !pwSet {
		t.Fatal("first password not saved")
	}
	phone := newTClient(t, srv)
	phone.do("POST", "/login", url.Values{"phone": {"01811111111"}, "password": {"newpass123"}})
	if a.currentStaffByJar(phone) != "01811111111" {
		t.Fatal("can't log in with the new password")
	}
	// Now a current password is needed to change it.
	c.do("POST", "/staff/account/password", url.Values{"password": {"other-pass-1"}})
	if bcryptMatches(a, "01811111111", "other-pass-1") {
		t.Fatal("password changed without the current one")
	}

	// Signing in again with Google logs straight in.
	again := newTClient(t, srv)
	state = start(again, "signup", "")
	again.get(googleCallback + "?code=good-code&state=" + state)
	if a.currentStaffByJar(again) != "01811111111" {
		t.Fatal("second Google sign-in didn't log in")
	}

	// A forged or changed signup cookie is ignored: the normal form, with a required password.
	forged := newTClient(t, srv)
	u, _ := url.Parse(srv.URL)
	forged.c.Jar.SetCookies(u, []*http.Cookie{{Name: "bosho_gsignup", Value: "dGFtcGVyZWQ", Path: "/"}})
	if b := forged.get("/signup"); strings.Contains(b, "Finish setting up") {
		t.Fatal("forged Google signup accepted")
	}
}

func bcryptMatches(a *App, phone, pass string) bool {
	var hash string
	a.db.QueryRow(`SELECT password_hash FROM staff_users WHERE phone=?`, phone).Scan(&hash)
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)) == nil
}

// currentStaffByJar returns the phone of the staff member logged in with c's cookies, or "".
func (a *App) currentStaffByJar(c *tclient) string {
	u, _ := url.Parse(c.url)
	req := httptest.NewRequest("GET", "/", nil)
	for _, ck := range c.c.Jar.Cookies(u) {
		req.AddCookie(ck)
	}
	if s := a.currentStaff(req); s != nil {
		return s.Phone
	}
	return ""
}
