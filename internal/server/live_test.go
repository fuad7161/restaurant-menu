package server

import (
	"bufio"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"bosho/internal/config"
)

func TestLiveTopicHears(t *testing.T) {
	guest1 := liveTopic{branch: 1, table: 10}
	guest2 := liveTopic{branch: 1, table: 11}
	staff1 := liveTopic{branch: 1}
	guestB2 := liveTopic{branch: 2, table: 20}
	staff2 := liveTopic{branch: 2}
	everyone := liveTopic{}
	cases := []struct {
		stream, ev liveTopic
		want       bool
	}{
		{guest1, liveTopic{1, 10}, true},  // own table
		{guest2, liveTopic{1, 10}, false}, // another table of the branch
		{staff1, liveTopic{1, 10}, true},  // staff hear every table of their branch
		{guestB2, liveTopic{1, 10}, false},
		{staff2, liveTopic{1, 10}, false}, // another branch
		{guest1, liveTopic{1, 0}, true},   // a staff change reaches the whole branch
		{guest2, liveTopic{1, 0}, true},
		{staff1, liveTopic{1, 0}, true},
		{guestB2, liveTopic{1, 0}, false},
		{staff2, liveTopic{1, 0}, false},
		{guest1, everyone, true}, // background cleanup
		{staff2, everyone, true},
	}
	for _, c := range cases {
		if got := c.stream.hears(c.ev); got != c.want {
			t.Errorf("stream %v hears %v: %v, want %v", c.stream, c.ev, got, c.want)
		}
	}
}

func TestLivePublishReachesOnlyItsTopic(t *testing.T) {
	h := newLiveHub()
	t1, _ := h.subscribe(liveTopic{1, 10}, "")
	t2, _ := h.subscribe(liveTopic{1, 11}, "")
	k1, _ := h.subscribe(liveTopic{1, 0}, "")
	k2, _ := h.subscribe(liveTopic{2, 0}, "")
	got := func() string {
		s := ""
		for _, x := range []*liveSub{t1, t2, k1, k2} {
			select {
			case <-x.c:
				s += "1"
			default:
				s += "0"
			}
		}
		return s
	}
	h.publish(liveTopic{1, 10})
	if g := got(); g != "1010" {
		t.Errorf("guest change at table 10: %s, want 1010", g)
	}
	h.publish(liveTopic{1, 0})
	if g := got(); g != "1110" {
		t.Errorf("staff change in branch 1: %s, want 1110", g)
	}
	h.publish(liveTopic{1, 10}, liveTopic{2, 0}) // one request may concern several
	if g := got(); g != "1011" {
		t.Errorf("two topics: %s, want 1011", g)
	}
	h.publish() // a request that concerned no one
	if g := got(); g != "0000" {
		t.Errorf("no topic: %s, want 0000", g)
	}
	h.publish(liveTopic{})
	if g := got(); g != "1111" {
		t.Errorf("everyone: %s, want 1111", g)
	}
}

// liveServer runs a stream for branch 1 behind the real middleware, on a server with time limits
// much shorter than a stream lives, like cmd/bosho's (which are 1 to 2 minutes). POST /change
// stands for a write that concerns branch 1, POST /other for one in branch 2.
func liveServer(t *testing.T) (*App, *httptest.Server) {
	t.Helper()
	a := &App{ver: &fakeVersions{}, limits: newLimiter(), live: newLiveHub()}
	a.live.keepAlive, a.live.gap = 300*time.Millisecond, 50*time.Millisecond
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+livePath, func(w http.ResponseWriter, r *http.Request) { a.serveLive(w, r, liveTopic{branch: 1}) })
	mux.HandleFunc("POST /change", func(w http.ResponseWriter, r *http.Request) { noteLive(r, 1, 7) })
	mux.HandleFunc("POST /other", func(w http.ResponseWriter, r *http.Request) { noteLive(r, 2, 0) })
	mux.HandleFunc("POST /nobody", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("POST /refused", func(w http.ResponseWriter, r *http.Request) {
		noteLive(r, 1, 0)
		http.Error(w, "no", http.StatusForbidden)
	})
	srv := httptest.NewUnstartedServer(a.protect(a.bumpOnWrite(mux)))
	srv.Config.ReadTimeout = 500 * time.Millisecond
	srv.Config.WriteTimeout = 500 * time.Millisecond
	srv.Start()
	t.Cleanup(srv.Close)
	return a, srv
}

// lines reads a stream's non-empty lines onto a channel, which is closed when the stream ends.
func lines(t *testing.T, c *http.Client, url string) chan string {
	t.Helper()
	resp, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "text/event-stream" {
		resp.Body.Close()
		t.Fatalf("%s: status %d, type %q", url, resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	out := make(chan string, 100)
	go func() {
		defer resp.Body.Close()
		defer close(out)
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			if l := sc.Text(); l != "" {
				out <- l
			}
		}
	}()
	t.Cleanup(func() { resp.Body.Close() })
	// Wait for the opening "retry:" line, so the stream is subscribed before the test goes on.
	select {
	case l := <-out:
		if !strings.HasPrefix(l, "retry: ") {
			t.Fatalf("first line %q, want retry", l)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("stream did not start")
	}
	return out
}

func waitFor(t *testing.T, ch chan string, want string, within time.Duration) {
	t.Helper()
	deadline := time.After(within)
	for {
		select {
		case l, ok := <-ch:
			if !ok {
				t.Fatalf("stream ended while waiting for %q", want)
			}
			if l == want {
				return
			}
		case <-deadline:
			t.Fatalf("no %q within %v", want, within)
		}
	}
}

// quiet checks that ch gets no "changed" for a while (pings are fine).
func quiet(t *testing.T, ch chan string, within time.Duration, why string) {
	t.Helper()
	deadline := time.After(within)
	for {
		select {
		case l := <-ch:
			if l == "data: changed" {
				t.Fatalf("got a change it should not hear: %s", why)
			}
		case <-deadline:
			return
		}
	}
}

// settle waits for messages still on their way from earlier steps and throws them away.
func settle(chs ...chan string) {
	time.Sleep(300 * time.Millisecond)
	for _, ch := range chs {
		for empty := false; !empty; {
			select {
			case <-ch:
			default:
				empty = true
			}
		}
	}
}

func drained(t *testing.T, ch chan string, within time.Duration) {
	t.Helper()
	deadline := time.After(within)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("stream still open")
		}
	}
}

func TestLiveStreamOutlivesTimeLimitsAndCarriesChanges(t *testing.T) {
	_, srv := liveServer(t)
	ch := lines(t, srv.Client(), srv.URL+livePath)

	// Well past the server's read and write limits, the stream is still open and pinging.
	time.Sleep(1200 * time.Millisecond)
	waitFor(t, ch, ": ping", time.Second)

	post := func(path string) {
		resp, err := srv.Client().Post(srv.URL+path, "text/plain", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	post("/other")
	post("/nobody")
	post("/refused")
	quiet(t, ch, 400*time.Millisecond, "a write in another branch, one that concerned no one, or a refused one")
	post("/change")
	waitFor(t, ch, "data: changed", time.Second)
}

func TestLiveStreamCoalescesBursts(t *testing.T) {
	a, srv := liveServer(t)
	a.live.gap = 400 * time.Millisecond
	ch := lines(t, srv.Client(), srv.URL+livePath)
	for range 10 {
		a.changedAt(1, 0)
	}
	waitFor(t, ch, "data: changed", time.Second)
	time.Sleep(200 * time.Millisecond)
	for range 10 {
		a.changedAt(1, 0)
	}
	// The second burst waits out the gap and arrives as a single message.
	got := 0
	timeout := time.After(800 * time.Millisecond)
	for done := false; !done; {
		select {
		case l := <-ch:
			if l == "data: changed" {
				got++
			}
		case <-timeout:
			done = true
		}
	}
	if got != 1 {
		t.Fatalf("got %d messages for a burst, want 1", got)
	}
}

func TestCloseLiveEndsStreams(t *testing.T) {
	a, srv := liveServer(t)
	ch := lines(t, srv.Client(), srv.URL+livePath)
	a.CloseLive()
	a.CloseLive() // twice is fine (shutdown hooks may run more than once)
	drained(t, ch, time.Second)
	for a.live.count() != 0 {
		time.Sleep(time.Millisecond)
	}
}

func TestLiveStreamEndsAfterMaxAge(t *testing.T) {
	a, srv := liveServer(t)
	a.live.maxAge = 300 * time.Millisecond
	ch := lines(t, srv.Client(), srv.URL+livePath)
	drained(t, ch, 2*time.Second)
}

func TestLiveStreamLimitPerAddress(t *testing.T) {
	a := &App{cfg: config.Config{TrustProxy: true}, live: newLiveHub()}
	for range liveMaxPerIP {
		if _, ok := a.live.subscribe(liveTopic{1, 0}, "1.2.3.4"); !ok {
			t.Fatal("refused below the limit")
		}
	}
	r := httptest.NewRequest("GET", livePath, nil)
	r.RemoteAddr = "10.0.0.1:1000"
	r.Header.Set("X-Forwarded-For", "1.2.3.4")
	w := httptest.NewRecorder()
	a.serveLive(w, r, liveTopic{1, 0})
	if w.Code != http.StatusServiceUnavailable || w.Header().Get("Retry-After") != "60" {
		t.Fatalf("status %d, want 503 with Retry-After", w.Code)
	}
	if _, ok := a.live.subscribe(liveTopic{1, 0}, "5.6.7.8"); !ok {
		t.Fatal("another address was refused")
	}
	// Without a trusted proxy, addresses may all be the proxy's: no limit per address.
	if _, ok := a.live.subscribe(liveTopic{1, 0}, ""); !ok {
		t.Fatal("refused without an address")
	}
}

func TestChangedWithoutHub(t *testing.T) {
	a := &App{ver: &fakeVersions{}}
	a.changed() // apps built without New (tests) have no hub; must not panic
	a.changedAt(1, 2)
}

// TestLiveTopicsAcrossTablesAndBranches runs the real app with two branches and checks who hears
// which change: a guest's order reaches their table and their branch's staff, a staff action the
// whole branch, a refused request no one, and nothing crosses to the other branch.
func TestLiveTopicsAcrossTablesAndBranches(t *testing.T) {
	a, srv := testAppWith(t, config.Config{Demo: true, DemoBranches: true})
	a.live.gap = 10 * time.Millisecond
	var dhn int64
	a.db.QueryRow(`SELECT id FROM restaurants WHERE slug='demo'`).Scan(&dhn)

	// Who may open a stream.
	anon := newTClient(t, srv)
	if code, _ := anon.do("GET", livePath, nil); code != http.StatusUnauthorized {
		t.Errorf("stream without a login: %d, want 401", code)
	}
	if code, _ := anon.do("GET", livePath+"?t=nope", nil); code != http.StatusNotFound {
		t.Errorf("stream with a wrong table token: %d, want 404", code)
	}

	// The owner works in Dhanmondi; the cashier is Gulshan's.
	owner := newTClient(t, srv)
	owner.do("POST", "/login", url.Values{"phone": {"01700000000"}, "password": {"demo1234"}})
	owner.do("POST", "/owner/branch", url.Values{"branch": {fmt.Sprint(dhn)}})
	cashier := newTClient(t, srv)
	cashier.do("POST", "/login", url.Values{"phone": {"01700000004"}, "password": {"demo1234"}})

	g1 := newTClient(t, srv) // Dhanmondi table 1, about to order
	g1.get("/t/demo-table-1")
	g1.do("POST", "/t/demo-table-1/enter", url.Values{"name": {"Rafi"}, "choice": {"new"}})

	staffDhn := lines(t, owner.c, srv.URL+livePath)
	staffGul := lines(t, cashier.c, srv.URL+livePath)
	table1 := lines(t, g1.c, srv.URL+livePath+"?t=demo-table-1")
	table2 := lines(t, newTClient(t, srv).c, srv.URL+livePath+"?t=demo-table-2")
	gulTable := lines(t, newTClient(t, srv).c, srv.URL+livePath+"?t=demo-gulshan-1")
	all := []chan string{table1, table2, gulTable, staffDhn, staffGul}

	// A guest's order: their table and Dhanmondi's staff, no one else.
	settle(all...)
	g1.post("/t/demo-table-1/cart/add", url.Values{"item_id": {itemID(t, a, "Borhani")}, "from": {"card"}})
	g1.do("POST", "/t/demo-table-1/order", url.Values{})
	waitFor(t, table1, "data: changed", time.Second)
	waitFor(t, staffDhn, "data: changed", time.Second)
	quiet(t, table2, 300*time.Millisecond, "another table's order")
	quiet(t, staffGul, 0, "another branch's order")
	quiet(t, gulTable, 0, "another branch's order")

	// The kitchen accepts it: every Dhanmondi screen, Gulshan's none.
	var oid int64
	a.db.QueryRow(`SELECT id FROM orders ORDER BY id DESC LIMIT 1`).Scan(&oid)
	settle(all...)
	owner.post(fmt.Sprintf("/staff/orders/%d/accept", oid), url.Values{"minutes": {"20"}})
	waitFor(t, table1, "data: changed", time.Second)
	waitFor(t, table2, "data: changed", time.Second)
	waitFor(t, staffDhn, "data: changed", time.Second)
	quiet(t, staffGul, 300*time.Millisecond, "another branch's kitchen")
	quiet(t, gulTable, 0, "another branch's kitchen")

	// A failed login concerns no one.
	settle(all...)
	anon.do("POST", "/login", url.Values{"phone": {"01700000000"}, "password": {"wrong"}})
	quiet(t, table1, 300*time.Millisecond, "a failed login")
	quiet(t, staffDhn, 0, "a failed login")

	// Something the cashier's role may not do changes nothing, so it reaches no one.
	settle(all...)
	if code, _ := cashier.do("POST", fmt.Sprintf("/staff/tables/%d/open", tableID(t, a, "demo-gulshan-1")), url.Values{}); code != http.StatusForbidden {
		t.Fatalf("cashier opening a table: %d, want 403", code)
	}
	quiet(t, staffGul, 300*time.Millisecond, "a refused request")
	quiet(t, gulTable, 0, "a refused request")

	// A Gulshan guest reaches Gulshan only.
	gg := newTClient(t, srv)
	gg.get("/t/demo-gulshan-1")
	settle(all...)
	gg.do("POST", "/t/demo-gulshan-1/enter", url.Values{"name": {"Nadia"}, "choice": {"new"}})
	waitFor(t, gulTable, "data: changed", time.Second)
	waitFor(t, staffGul, "data: changed", time.Second)
	quiet(t, staffDhn, 300*time.Millisecond, "another branch's guest")
	quiet(t, table1, 0, "another branch's guest")
}

func tableID(t *testing.T, a *App, tok string) int64 {
	t.Helper()
	var id int64
	if err := a.db.QueryRow(`SELECT id FROM tables WHERE qr_token=?`, tok).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
