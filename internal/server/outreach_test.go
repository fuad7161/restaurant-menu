package server

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
)

func TestBDPhone(t *testing.T) {
	for in, want := range map[string]string{
		"01712345678":       "8801712345678",
		"01712-345678":      "8801712345678",
		"+880 1712 345678":  "8801712345678",
		"008801712345678":   "8801712345678",
		"8801712345678":     "8801712345678",
		"1712345678":        "8801712345678",
		"০১৭১২৩৪৫৬৭৮":       "8801712345678",
		"01212345678":       "", // no Bangladesh operator starts 012
		"0171234567":        "", // too short
		"029876543":         "", // a landline
		"":                  "",
		"call 01812 345678": "8801812345678",
	} {
		if got := bdPhone(in); got != want {
			t.Errorf("bdPhone(%q) = %q, want %q", in, got, want)
		}
	}
	if got := showPhone("8801712345678"); got != "01712-345678" {
		t.Errorf("showPhone = %q", got)
	}
	link := waLink("8801712345678", "Hi Kacchi Ghar & co\nনতুন")
	if !strings.HasPrefix(link, "https://wa.me/8801712345678?text=") || strings.Contains(link, "+") || strings.Contains(link, " ") {
		t.Errorf("waLink = %q", link)
	}
	if u, _ := url.Parse(link); u.Query().Get("text") != "Hi Kacchi Ghar & co\nনতুন" {
		t.Errorf("waLink text = %q", u.Query().Get("text"))
	}
}

// The outreach page renders without a database, with a lead in every state.
func TestOutreachPageRenders(t *testing.T) {
	tpl, err := newTemplates()
	if err != nil {
		t.Fatal(err)
	}
	set := outreachSettings{First: defaultFirstMsg, Follow: defaultFollowMsg, Picture: "abc.png", TestPhone: "8801754000000"}
	leads := []Lead{
		{ID: 1, Restaurant: "Kacchi Ghar", Phone: "8801712345678", Area: "Mirpur", Status: "new", Chat: waLink("8801712345678", "hi")},
		{ID: 2, Restaurant: "Cafe Nook", Phone: "8801812345678", Status: "sent", SentAt: 1, Chat: waLink("8801812345678", "again")},
		{ID: 3, Restaurant: "Tea Corner", Email: "tea@example.com", Status: "new", Note: "owner Karim"},
		{ID: 4, Restaurant: "Burger Hut", Phone: "8801912345678", Status: "client", Chat: waLink("8801912345678", "x")},
	}
	var b bytes.Buffer
	err = tpl.ExecuteTemplate(&b, "admin_outreach", M{
		"Admin": &Admin{ID: 1, Email: "admin@example.com"}, "Leads": leads, "Tab": "all", "Tabs": leadTabs,
		"Counts": map[string]int{"todo": 1, "due": 1, "replied": 1}, "Q": "", "Today": 20, "Daily": dailyOutreach,
		"Statuses": leadStatus, "Set": set, "Picture": "/uploads/abc.png",
		"TestFirst": testChat(set.TestPhone, set.First), "TestFollow": testChat(set.TestPhone, set.Follow), "Msg": "Added Kacchi Ghar.",
	})
	if err != nil {
		t.Fatal(err)
	}
	page := b.String()
	for _, want := range []string{
		`href="https://wa.me/8801712345678?text=hi"`, `Open follow-up`, `Follow-up due`, `no WhatsApp number`, `owner Karim`,
		`data-copy-pic`, `data-outreach-pic="/uploads/abc.png"`, `Test message`, `01754-000000`, `Stop here`,
		`name="do" value="sent"`, `name="do" value="follow"`, `href="/admin/outreach"`, `Added Kacchi Ghar.`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("outreach page lacks %q", want)
		}
	}
}

func TestOutreachFlow(t *testing.T) {
	a, fm, c := mailApp(t)
	CreateAdmin(a.db, "admin@example.com", "a-long-admin-password")

	// Not open without an admin login (the client follows the redirect to the login page).
	if body := c.get("/admin/outreach"); !strings.Contains(body, "Admin login") {
		t.Fatal("outreach open without an admin login")
	}
	adminLogin(t, c, fm, "admin@example.com", "a-long-admin-password")

	c.post("/admin/outreach/leads", url.Values{"restaurant": {"Kacchi Ghar"}, "phone": {"01712-345678"}, "area": {"Mirpur"}})
	if body := c.get("/admin/outreach?tab=todo"); !strings.Contains(body, "Kacchi Ghar") || !strings.Contains(body, "wa.me/8801712345678?text=") {
		t.Fatal("the new restaurant is not in To send with a WhatsApp link")
	}
	// the same number again is refused
	if body := c.post("/admin/outreach/leads", url.Values{"restaurant": {"Other"}, "phone": {"+8801712345678"}}); !strings.Contains(body, "already in the list") {
		t.Error("a number already in the list was added again")
	}
	if body := c.post("/admin/outreach/leads", url.Values{"restaurant": {"Bad"}, "phone": {"12345"}}); !strings.Contains(body, "not a Bangladesh mobile number") {
		t.Error("a wrong number was accepted")
	}

	// The message has the restaurant's name in it.
	c.post("/admin/outreach/messages", url.Values{"first": {"Hello {restaurant}\nfrom Bosho"}, "follow": {"Again, {restaurant}?"}, "test_phone": {"01754000000"}})
	body := c.get("/admin/outreach?tab=todo")
	if !strings.Contains(body, "Hello%20Kacchi%20Ghar%0Afrom%20Bosho") {
		t.Error("the chat link does not carry the saved message with the name")
	}
	if !strings.Contains(body, "wa.me/8801754000000?text=Hello%20Demo%20Restaurant") {
		t.Error("no test link to the admin's own number")
	}

	// Mark sent: counted today, waiting; two days on it is due a follow-up.
	var id string
	a.db.QueryRow(`SELECT id::text FROM leads WHERE phone='8801712345678'`).Scan(&id)
	c.post("/admin/outreach/leads/"+id, url.Values{"do": {"sent"}, "tab": {"todo"}})
	if body := c.get("/admin/outreach?tab=waiting"); !strings.Contains(body, "Kacchi Ghar") || !strings.Contains(body, "1 / 20") {
		t.Error("a sent message is not waiting or not counted today")
	}
	a.db.Exec(`UPDATE leads SET sent_at=sent_at-3*86400 WHERE id=?`, id)
	if body := c.get("/admin/outreach?tab=due"); !strings.Contains(body, "Kacchi Ghar") || !strings.Contains(body, "Again%2C%20Kacchi%20Ghar") {
		t.Error("three days after sending there is no follow-up with the follow-up message")
	}
	c.post("/admin/outreach/leads/"+id, url.Values{"do": {"follow"}})
	c.post("/admin/outreach/leads/"+id, url.Values{"do": {"status"}, "status": {"client"}})
	var status string
	a.db.QueryRow(`SELECT status FROM leads WHERE id=?`, id).Scan(&status)
	if status != "client" {
		t.Errorf("status %q, want client", status)
	}

	// Import: a known number fills in its empty email; a new row is added; a row without a number
	// or email is skipped.
	csvText := "name,whatsapp,email,area\nKacchi Ghar,01712345678,kacchi@example.com,\nCafe Nook,০১৮১২৩৪৫৬৭৮,,Dhanmondi\nNobody,,,\n"
	var mb bytes.Buffer
	mw := multipart.NewWriter(&mb)
	fw, _ := mw.CreateFormFile("csv", "leads.csv")
	io.WriteString(fw, csvText)
	mw.Close()
	req, _ := http.NewRequest("POST", c.url+"/admin/outreach/import", &mb)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := c.c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	rb, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(rb), "1 added, 1 already in the list") || !strings.Contains(string(rb), "1 rows skipped") {
		t.Errorf("import result not shown: %s", between(string(rb), "okmsg", "</p>"))
	}
	var email string
	var n int
	a.db.QueryRow(`SELECT email FROM leads WHERE id=?`, id).Scan(&email)
	a.db.QueryRow(`SELECT COUNT(*) FROM leads WHERE phone='8801812345678' AND area='Dhanmondi'`).Scan(&n)
	if email != "kacchi@example.com" || n != 1 {
		t.Errorf("import: email %q, new rows %d", email, n)
	}

	// Export gives the list back with the columns the email sender reads.
	_, out := c.do("GET", "/admin/outreach/export", nil)
	if !strings.HasPrefix(out, "email,restaurant,phone,area,status") || !strings.Contains(out, "kacchi@example.com,Kacchi Ghar,01712-345678") {
		t.Errorf("export:\n%s", out)
	}

	// Delete.
	c.post("/admin/outreach/leads/"+id, url.Values{"do": {"delete"}})
	a.db.QueryRow(`SELECT COUNT(*) FROM leads WHERE id=?`, id).Scan(&n)
	if n != 0 {
		t.Error("the restaurant was not deleted")
	}

	// A restaurant owner's login can't reach outreach.
	jar, _ := cookiejar.New(nil)
	owner := &tclient{t, &http.Client{Jar: jar}, c.url}
	owner.do("POST", "/login", url.Values{"phone": {"01700000000"}, "password": {"demo1234"}})
	owner.do("POST", "/admin/outreach/leads", url.Values{"restaurant": {"Sneaky"}, "phone": {"01912345678"}})
	a.db.QueryRow(`SELECT COUNT(*) FROM leads WHERE restaurant='Sneaky'`).Scan(&n)
	if n != 0 {
		t.Error("an owner added an outreach lead")
	}
}

func between(s, a, b string) string {
	i := strings.Index(s, a)
	if i < 0 {
		return ""
	}
	s = s[i:]
	if j := strings.Index(s, b); j >= 0 {
		return s[:j]
	}
	return s
}
