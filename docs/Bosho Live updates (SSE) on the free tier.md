# Bosho: Live updates (SSE) on the free tier

Dec 8, 2026 · @Dev

## Summary

Live updates fit the current free setup (Render, Supabase, Upstash) with no new services and no new Go libraries. The recommended design is **Server-Sent Events (SSE)** with a small in-memory notice board inside the Go app, keeping today's polling as a slow backup (about every 60 s).

- It cuts database and Redis traffic, because screens stop asking every 3 to 4 seconds.
- The main free-tier catch is Render's 15-minute sleep rule; the backup poll keeps the service awake while any screen is open.
- Six existing status screens switch over; their URLs, permission checks and the 204 "nothing changed" shortcut stay as they are.

## The 6 status screens today

Six screens ask the server for changes on a timer. All use htmx `hx-trigger="every Ns"`, and their server routes are wrapped in `a.poll(...)` (`internal/server/poll.go`). No other page reloads itself.

| # | URL | Every | Shows | Screen |
| --- | --- | --- | --- | --- |
| 1 | `GET /t/{tok}/wait` | 3 s | Whether the table let a new guest join; jumps to the menu when allowed | Guest: waiting to join |
| 2 | `GET /t/{tok}/bar` | 4 s | Cart count and total, active orders, join requests | Guest: bottom bar on menu, cart, orders |
| 3 | `GET /t/{tok}/cart/list` | 4 s (paused while typing) | The table's shared cart | Guest: cart |
| 4 | `GET /t/{tok}/orders/live` | 4 s (paused while typing) | Food status: placed, cooking, ready, served; bill state; "food is ready" sound | Guest: My orders |
| 5 | `GET /staff/kitchen/board` | 3 s (paused while typing) | New / Cooking / Ready, waiter calls, change requests, beep | Kitchen and waiters |
| 6 | `GET /staff/counter/list` | 4 s | Open bills, "bill requested" with beep | Cashier |

The waiter's Tables page, a single bill's page, the owner dashboard and the guest menu itself do not refresh on their own.

## Choosing the technology: SSE

SSE wins because every status screen only needs the server to tell the browser "something changed"; taps and orders already go to the server as normal POSTs.

|  | SSE (chosen) | WebSockets | Message broker (Kafka etc.) |
| --- | --- | --- | --- |
| Direction | Server to browser, which is all 6 screens need | Both ways, not needed | Server to server |
| htmx support | SSE extension | ws extension | none |
| New Go libraries | None, standard library | One library | A separate hosted service |
| Reconnecting | Built into the browser | Hand-written | not applicable |
| On Render free | Works (HTTP/2, long connections) | Supported, no time limit | Overkill for one server |

## How it would work

A write sends a tiny "changed" event to one topic, and only the screens on that topic reload their part from the URL they already use.

&#91;embedded content: live update flow · 5 parts, backup poll dashed\]

- **Topics:** guest screens listen on their table group (`session:{id}`); kitchen and counter listen on their branch (`branch:{id}`).
- **No data in the event:** the reload goes through the existing login and permission checks, so nothing leaks between tables or branches.
- **One server:** the app runs as one Render instance, so the notice board lives in the Go program; no Redis pub/sub or Postgres LISTEN is needed.

## Code changes required

Six changes to existing code make long-lived streams safe; none touch the order or money rules.

1. **20-second request limit.** `http.TimeoutHandler` in `protect` (`internal/server/middleware.go`, `handlerTimeout`) cuts every request at 20 s. The SSE route must skip it.
2. **1-minute write limit.** `WriteTimeout` in `cmd/bosho/main.go` ends responses after 60 s. Give each stream its own deadline with `http.ResponseController`, or let streams reconnect about every 55 s.
3. **Logging wrapper.** `statusWriter` hides the flush that SSE needs; it needs an `Unwrap` method.
4. **Keep-alive.** Send a comment line about every 20 s so Render (and Cloudflare, if used) don't drop quiet connections.
5. **Shutdown.** Close streams on SIGTERM so the app stops inside Render's 30-second deploy window (the app's own shutdown limit is 10 s).
6. **Refresh on reconnect.** After any reconnect, each screen reloads once to pick up changes it missed.

## Free-tier analysis

Every free limit is met; only Render's sleep rule needs a workaround, the 60 s backup poll.

| Limit | What it means for SSE |
| --- | --- |
| Render: 0.1 CPU, 512 MB RAM | Fine. An idle stream costs a few KB and no CPU, so hundreds of open screens fit, using less CPU than polling. |
| Render: sleeps after 15 min without *inbound* traffic | The main catch. **Tested on Render (Dec 2026): an open SSE stream alone does not count, and the service slept after 15 minutes; with the 60 s backup poll it stayed awake.** Waking takes "about one minute". With no screen open at all, it still sleeps. |
| Render: 750 free instance hours a month | Unchanged: enough for one service running 24/7. |
| Render: "might restart a Free web service at any time"; 30 s window on deploy | Streams drop; browsers reconnect and reload once. |
| Render: outbound bandwidth counts toward an allowance; over it, free services are suspended for the month without a card | SSE sends one small event per change instead of one request per screen every 3 to 4 s, so far less. |
| Supabase PostgreSQL | Fewer queries. Nothing new needed (no LISTEN/NOTIFY). |
| Upstash Redis: monthly command cap on the free plan | Each poll makes a Redis call today. With one server, SSE needs no Redis; it only matters again with 2+ servers. Check the exact cap on the Upstash dashboard. |

Sources: [Render free plan](https://render.com/docs/free), [Render WebSockets](https://render.com/docs/websocket), [Render web services](https://render.com/docs/web-services), read on 2026-12-08.

## Risks and size of the job

The work is medium-sized: one new file, small middleware fixes, 6 template changes and tests, with no new services.

**Risks**

- Render's free plan says "Do not use them for production applications"; restarts and wake-ups happen regardless, and SSE plus the backup poll handles them.
- ~~Whether an open SSE stream keeps Render awake is unknown.~~ Tested: it does not; the 60 s backup poll does.
- Phones drop connections when the screen locks; they reconnect and refresh on unlock.

**Work**

1. New file: the notice board (topics, subscribe, publish) and the SSE route with keep-alive.
2. Middleware and timeout fixes (see Code changes).
3. Send events from the write paths, starting from `bumpOnWrite`, with the right branch or table group.
4. The 6 templates listen for events; polling slows to about 60 s.
5. Tests: event delivery, permissions per topic, reconnect, shutdown.

**Next steps**

- [x] Write a step-by-step implementation plan (see "As built" below)
- [x] Test Render's sleep behaviour with an open SSE stream (a stream alone lets it sleep; the backup poll keeps it awake)
- [ ] Deploy, and watch a real evening: kitchen and phones update at once, and Render stays awake while screens are open

## As built (2026-12-11)

Built as designed above, with these decisions and additions.

**Where things are**

- `internal/server/live.go`: the notice board, topics, the `/events` route and the limits.
- `internal/server/poll.go`: `bumpOnWrite` sends the notices after each write; `changed` (cleanup, everyone) and `changedAt` (one table).
- `gctx` (`guest.go`) and `currentStaff` (`auth.go`) note which branch and table a request concerns, so no handler had to change and new routes are covered by themselves.
- `web/static/app.js` ("live updates"): one `EventSource` per page, and one clock that decides when each screen reloads. The six screens carry `data-live` (their stream), `data-every` (seconds between checks without the stream), `data-typing` (wait while someone types) and `hx-trigger="refresh"`.

**Who hears a change**

| Change | Reaches |
| --- | --- |
| A guest's (cart, order, call, bill, join) | That table's guest screens and the branch's staff screens |
| A staff member's (accept, ready, pay, sold out, open table) | Every screen of the branch, guests included |
| An owner in "All branches" mode | Every branch of the business |
| Background cleanup (every 10 min) | Everyone |
| A refused or failed request (403, 404, wrong password, bots) | No one: nothing changed |

A guest stream is opened with the table's QR token (`/events?t=…`), a staff stream with the staff login; others get 401 or 404. A notice still carries no data.

**Decisions that differ from the plan above**

- No htmx SSE extension: about 60 lines in `app.js` with the browser's own `EventSource`, so no new file to load.
- No htmx trigger filters (`every 3s [noFocus()]`): htmx compiles them with `eval`, which the page's security policy forbids, so htmx ignored them and polled regardless. That also means the old "pause while typing" never worked in the browser. `app.js` now does the timing and the typing pause itself and fires `refresh`; the security policy stays strict.
- Staff changes reach the whole branch, not only the table concerned. Working out the table for every staff action would need a change in each handler, and a missed one would leave a screen stale; branch-wide is always right and costs a few extra 204 answers.
- The Redis change counter stays: a notice makes a screen ask, and the counter still lets an unchanged screen get 204 without PostgreSQL.
- If the stream can't open (old browser, proxy, server full), screens go back to polling every 3 to 4 seconds, so nothing is ever worse than before.

**Stability**

- A burst of writes is one reload: at most one notice per screen every 2 seconds.
- Streams skip the 20 s handler limit and lift the server's read and write limits for themselves; a ping every 20 s keeps proxies from closing them.
- Each stream ends after 30 to 35 minutes and the browser reconnects, so a logged-out staff member stops hearing notices.
- Reconnect delay is spread between 3 and 8 seconds, so after a deploy screens don't all reconnect in the same moment; on reconnect each screen reloads once to catch up.
- On shutdown every stream is closed at once (`RegisterOnShutdown`): a real run with four open streams stopped in 0.03 s.
- At most 3000 streams in all, and 300 per address behind a trusted proxy (`TRUST_PROXY=1`; without it every user may share the proxy's address, so only the overall limit applies).
- Leaving a page closes its stream; coming back reopens it.

**Tests**

- `internal/server/live_test.go`: the topic rules; streams outliving the server's time limits; bursts becoming one notice; shutdown and the 30-minute end closing streams; the per-address limit; and, against PostgreSQL with two branches, that a guest's order reaches only their table and branch staff, a kitchen action the whole branch, a refused request and a failed login no one, and nothing the other branch.
- Checked by breaking the code on purpose (guests noted branch-wide, refused requests notifying, topics ignored): each made a test fail.
- Real app, two minutes with four streams open: pings every 20 s, a table-1 order reached table 1 and the kitchen only, the accept reached all of Dhanmondi and none of Gulshan.
- Firefox, real app with its real security policy: the kitchen board makes no requests while idle and reloads once per notice; a guest's order status and bottom bar both reload once when the kitchen accepts; with the stream refused, the board polls every 3 s and the stream is retried once a minute, not after every poll.

**Later**

- Table-precise staff notices, if guest phones in big branches reload too often.
- With two or more app servers, notices would need Redis pub/sub or PostgreSQL LISTEN; until then the 60 s poll covers the other server's screens.
