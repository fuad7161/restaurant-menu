package server

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"
)

// Live updates (docs/Bosho Live updates (SSE) on the free tier.md).
//
// The six screens that refresh themselves (kitchen board, counter list, and the guest's waiting
// screen, bottom bar, cart and orders) keep one Server-Sent Events stream open at /events. A
// change sends a bare "changed" message to the streams it concerns, and those screens reload
// their parts from the URLs they already poll. The reloads go through the usual login and
// permission checks and the 204 "nothing changed" shortcut, so a message carries no data.
//
// Who hears a change (liveTopic.hears):
//   - a guest's change (any /t/{tok} request): that table's guest screens and the branch's staff;
//   - a staff change: every screen of the branch, guests included (an accepted order, a paid
//     bill or a sold-out dish shows on guest phones);
//   - an owner in "All branches" mode: every branch of the business;
//   - background cleanup: everyone.
//
// The scope is noted by gctx and currentStaff, which every guest and staff request goes
// through, so handlers need no changes. A request that reaches neither (a failed login, a bot)
// tells no one.
//
// Screens still poll once a minute as a backup. That poll also keeps Render's free plan awake:
// Render counts only incoming requests, so an open stream alone lets it sleep after 15 minutes
// (tested on Render in December 2026). If the stream cannot be opened, screens poll every 3 to
// 4 seconds as before (app.js). Everything lives in this one process: with two or more app
// servers, a change on one would reach the other's screens only through that backup poll.

const livePath = "/events"

const (
	liveKeepAlive = 20 * time.Second // a comment line, so proxies keep a quiet stream open
	liveGap       = 2 * time.Second  // at most one message per stream per gap: a burst of writes is one reload
	liveMaxAge    = 30 * time.Minute // then the browser reconnects and its login is checked again

	liveMaxStreams = 3000 // in all; an idle stream costs a few tens of KB
	liveMaxPerIP   = 300  // guests at one restaurant often share its Wi-Fi address
)

// liveTopic says who a stream is for, or who a change concerns. branch 0 is everyone; table 0
// is the whole branch (for a stream: a staff screen, which hears every table).
type liveTopic struct{ branch, table int64 }

func (t liveTopic) String() string { return fmt.Sprintf("branch %d table %d", t.branch, t.table) }

// hears reports whether a stream for t should hear the change ev.
func (t liveTopic) hears(ev liveTopic) bool {
	if ev.branch == 0 {
		return true
	}
	if ev.branch != t.branch {
		return false
	}
	return ev.table == 0 || t.table == 0 || ev.table == t.table
}

type liveSub struct {
	topic liveTopic
	ip    string
	c     chan struct{} // holds at most one pending message: more in the meantime is the same reload
}

// liveHub is the in-memory notice board.
type liveHub struct {
	keepAlive, gap, maxAge time.Duration // the live* constants; tests shorten them

	mu    sync.Mutex
	subs  map[*liveSub]struct{}
	perIP map[string]int
	done  chan struct{}
	once  sync.Once
}

func newLiveHub() *liveHub {
	return &liveHub{keepAlive: liveKeepAlive, gap: liveGap, maxAge: liveMaxAge,
		subs: map[*liveSub]struct{}{}, perIP: map[string]int{}, done: make(chan struct{})}
}

// subscribe adds a stream. ip is "" when addresses can't be told apart (no trusted proxy), and
// then only the overall limit applies.
func (h *liveHub) subscribe(t liveTopic, ip string) (*liveSub, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.subs) >= liveMaxStreams || (ip != "" && h.perIP[ip] >= liveMaxPerIP) {
		return nil, false
	}
	s := &liveSub{topic: t, ip: ip, c: make(chan struct{}, 1)}
	h.subs[s] = struct{}{}
	if ip != "" {
		h.perIP[ip]++
	}
	return s, true
}

func (h *liveHub) unsubscribe(s *liveSub) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.subs[s]; !ok {
		return
	}
	delete(h.subs, s)
	if s.ip != "" {
		if h.perIP[s.ip]--; h.perIP[s.ip] <= 0 {
			delete(h.perIP, s.ip)
		}
	}
}

// publish tells the streams that hear any of evs. It never waits on a stream.
func (h *liveHub) publish(evs ...liveTopic) {
	if h == nil || len(evs) == 0 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.subs {
		for _, ev := range evs {
			if s.topic.hears(ev) {
				select {
				case s.c <- struct{}{}:
				default:
				}
				break
			}
		}
	}
}

func (h *liveHub) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.subs)
}

// CloseLive ends every stream, so a shutdown is not held up by them. Browsers reconnect to
// the new server by themselves.
func (a *App) CloseLive() {
	if a.live != nil {
		a.live.once.Do(func() { close(a.live.done) })
	}
}

// liveNote collects, during one write request, which branches and tables it concerns.
type liveNote struct {
	mu  sync.Mutex
	evs []liveTopic
}

type liveNoteKey struct{}

func withLiveNote(r *http.Request) (*http.Request, *liveNote) {
	n := &liveNote{}
	return r.WithContext(context.WithValue(r.Context(), liveNoteKey{}, n)), n
}

// noteLive records that this request concerns the branch (table 0: all of it) or one table.
// Outside a write request it does nothing.
func noteLive(r *http.Request, branch, table int64) {
	n, _ := r.Context().Value(liveNoteKey{}).(*liveNote)
	if n == nil || branch == 0 {
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	ev := liveTopic{branch, table}
	for _, e := range n.evs {
		if e == ev {
			return
		}
	}
	n.evs = append(n.evs, ev)
}

func (n *liveNote) events() []liveTopic {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]liveTopic(nil), n.evs...)
}

// noteStaffLive records the branch a staff member works in, or every branch for an owner in
// "All branches" mode.
func noteStaffLive(r *http.Request, s *Staff) {
	if s.AllBranches {
		for _, b := range s.Branches {
			noteLive(r, b.ID, 0)
		}
		return
	}
	noteLive(r, s.R.ID, 0)
}

// liveTopicFor works out who is asking for a stream: a guest by the table's QR token (?t=), or a
// logged-in staff member by their session. status is 200 when one of them is valid.
func (a *App) liveTopicFor(r *http.Request) (t liveTopic, status int) {
	if tok := r.URL.Query().Get("t"); tok != "" {
		err := a.db.QueryRow(`SELECT t.restaurant_id,t.id FROM tables t JOIN restaurants r ON r.id=t.restaurant_id
			WHERE t.qr_token=? AND t.is_active AND r.status!='archived'`, tok).Scan(&t.branch, &t.table)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return t, http.StatusNotFound
		case err != nil:
			return t, http.StatusServiceUnavailable
		}
		return t, http.StatusOK
	}
	s := a.currentStaff(r)
	if s == nil {
		return t, http.StatusUnauthorized
	}
	return liveTopic{branch: s.R.ID}, http.StatusOK
}

// liveStream serves /events.
func (a *App) liveStream(w http.ResponseWriter, r *http.Request) {
	t, status := a.liveTopicFor(r)
	if status != http.StatusOK {
		http.Error(w, http.StatusText(status), status)
		return
	}
	a.serveLive(w, r, t)
}

// serveLive keeps one stream open. protect lets it past the 20-second handler limit, and it
// lifts the server's read and write time limits for its own connection.
func (a *App) serveLive(w http.ResponseWriter, r *http.Request, t liveTopic) {
	ip := ""
	if a.cfg.TrustProxy { // without a trusted proxy every guest may seem to share its address
		if addr, ok := a.clientIP(r); ok {
			ip = addr.String()
		}
	}
	sub, ok := a.live.subscribe(t, ip)
	if !ok {
		slog.Warn("live: too many streams", "streams", a.live.count(), "ip", ip)
		w.Header().Set("Retry-After", "60")
		http.Error(w, "Too many live screens. Please try again later.", http.StatusServiceUnavailable)
		return
	}
	defer a.live.unsubscribe(sub)

	rc := http.NewResponseController(w)
	rc.SetReadDeadline(time.Time{}) // the request is read; don't let ReadTimeout end the stream
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Accel-Buffering", "no")
	send := func(s string) bool {
		rc.SetWriteDeadline(time.Now().Add(a.live.keepAlive + 15*time.Second))
		if _, err := io.WriteString(w, s); err != nil {
			return false
		}
		return rc.Flush() == nil
	}
	// Browsers reconnect after "retry" milliseconds. A spread of 3 to 8 seconds keeps every screen
	// from reconnecting, and reloading, in the same moment after a deploy.
	if !send(fmt.Sprintf("retry: %d\n\n", 3000+rand.IntN(5000))) {
		return
	}
	keep := time.NewTicker(a.live.keepAlive)
	defer keep.Stop()
	maxAge := time.NewTimer(a.live.maxAge + rand.N(a.live.maxAge/6+1)) // spread, like retry
	defer maxAge.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-a.live.done:
			return
		case <-maxAge.C:
			return
		case <-keep.C:
			if !send(": ping\n\n") {
				return
			}
		case <-sub.c:
			if !send("data: changed\n\n") {
				return
			}
			select {
			case <-time.After(a.live.gap):
			case <-r.Context().Done():
				return
			case <-a.live.done:
				return
			}
		}
	}
}
