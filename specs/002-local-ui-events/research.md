# Research: local UI foundations and events

## R1. HTTP server and routing

- Decision: `net/http` server with `github.com/go-chi/chi/v5` as router (maintainer's choice,
  constitution 1.3.0). Routes are declared with route groups so each group carries its own
  middleware:
  - all routes: `middleware.Recoverer` from chi (a panic becomes a 500 instead of a dropped
    connection), the Host guard and the security headers;
  - `GET /auth`: no session;
  - session group: `GET /`, `GET /rows`, `GET /stream`, `/static/*`, and
    `POST /jobs/{id}/status` with the Origin guard added via `r.With`.
  Parameters via `chi.URLParam(r, "id")`. One `server.New(Options) (*Server, error)` builds
  the router; `cmd/clanker/ui.go` wires it.
- chi middlewares deliberately not used: `Logger` (slog is the logger), `RealIP` (loopback only,
  forwarded headers must be ignored), `Timeout` (would cut the SSE stream).
- Checked 2026-12-02: go-chi/chi active, v5.5.0 released 2026-10-14, last commit 2026-11-07.
- Alternatives: stdlib `ServeMux` with method patterns (enough for six routes, but groups are
  hand-made wrappers; the maintainer preferred chi for the routes the apply pipeline adds).

## R2. Authorization

- Decision: at start, two independent 32-byte random values from `crypto/rand`: the **token**
  (written to `server.json`, put in the URL `/auth?token=...`) and the **session secret** (kept
  in memory only, sent as the cookie). `/auth` compares the token in constant time, sets cookie
  `clanker_session` (HttpOnly, SameSite=Strict, Path=/, no Expires, so it ends with the
  browser session) and redirects with 303 to `/`. Every other route requires the cookie, compared
  in constant time.
- Change to the spec: the token stays valid for the server's lifetime instead of one use, so
  the person can reopen a closed tab with the printed address without restarting the server.
  The token is only in a 0600 file and in the browser history of the person who started the
  server. Recorded in the spec clarifications.
- Known limit: browsers do not isolate cookies by port, so a page served by another local
  server on 127.0.0.1 could receive the cookie if the person visits it. Accepted: such a server
  already runs on the person's machine; the Host and Origin checks still stop it from using
  the cookie against clanker through the browser.

## R3. Host and Origin checks

- Decision: middleware order: Host check, then auth (except `/auth`), then for non-GET methods
  an Origin check. Allowed Host values: `127.0.0.1:<port>`, `localhost:<port>`. Allowed Origin:
  `http://127.0.0.1:<port>`, `http://localhost:<port>`. A missing Origin on a write is refused.
  The port is the listener's actual port (port 0 resolves before serving).
- Rationale: blocks DNS rebinding (Host) and cross-site form posts (Origin and SameSite).

## R4. Events log, cursor and the combined write

- Decision: events live in the `workspace` package (`events.go`), because the constitution
  requires every write to go through it. `docs/design.md` lists a separate `events` package;
  it is updated in the same change.
- Append: under the workspace lock, read `.clanker/events.jsonl`, take the highest valid `seq`,
  open with `O_APPEND`, write one line (`\n` first if the file does not end with one, which
  closes a line cut by a crash), `fsync`. Lines are never rewritten.
- Combined write: `ws.UpdateJobEmit(id, fn func(*job.Job) (*Event, error))` runs the job update
  and the event append under one lock acquisition; `UpdateJob` becomes the special case with no
  event. If the job write fails, no event is appended.
- Read: `ws.ReadEvents(advance bool) ([]Event, error)` under the lock: cursor from
  `.clanker/cursor` (missing or unparsable: 0), events with `seq > cursor`, invalid lines
  skipped and reported; when `advance`, the cursor is written atomically with the last seq.
  The lock makes concurrent readers deliver each event once.
- Wait: `clanker events --wait` polls `ReadEvents` every 250 ms until events arrive or the
  timeout passes (exit 2). Polling meets SC-002 (1 s) and needs no watcher setup or teardown.
  `ponytail:` comment names fsnotify as the upgrade if latency matters.

## R5. Live updates

- Decision: `fsnotify` (approved dependency) watches `jobs/`. Events whose base name starts
  with `.` (temp files from the atomic write) are ignored. Changed ids are collected for 200 ms
  after the first event, then one patch is broadcast to every connected page.
- Patch format: SSE `event: patch`, `data: {"rows": {"<id>": "<tr ...>"}, "removed": ["<id>"], "skipped": N}`;
  rows are rendered server-side with the same `row` template as the full page. `skipped` is the
  number of unreadable job files.
- Stream: `GET /stream`, `text/event-stream`, a comment line every 15 s as heartbeat, write
  deadline cleared per request with `http.ResponseController`. A hub keeps one buffered channel
  per client and drops a client whose buffer is full (it resyncs on reconnect).
- Resync: on reconnect the page calls `GET /rows`, which returns the full `<tbody>` and
  replaces it. Offline state shown while `EventSource` reports an error.

## R6. Server info file

- Decision: `.clanker/server.json` `{"port", "pid", "token", "started_at"}` written by a
  `workspace` function with mode 0600 (temp file created 0600, then rename). Liveness check
  with `syscall.Kill(pid, 0)`: live means refuse to start and print the existing address; dead
  means overwrite. Removed on shutdown, which `signal.NotifyContext` (SIGINT, SIGTERM) triggers,
  then `http.Server.Shutdown` with a 5 s grace.

## R7. Opening the browser

- Decision: `open` on darwin, `xdg-open` on linux, via `exec.Command` with the URL as a single
  argument. Failure is logged and the address printed; the server keeps running.

## R8. Templates and static files

- Decision: `internal/server/web/` embedded with `//go:embed templates static`:
  - `templates/layout.html` (document shell, CSS and JS includes),
  - `templates/jobs.html` (page body: list, skipped notice, status dialog),
  - `templates/row.html` (`{{define "row"}}`, one `<tr>` with `id="job-<id>"`, a
    `data-sort` key `company\x00title` lowercased, and the status `<select>`),
  - `templates/status_dialog.html` (`{{define "status-dialog"}}`, a `<dialog>` with note field).
  - `static/vendor/system.css/` (system.css 0.1.11 MIT with its LICENSE and the two button SVGs
    it references; no fonts, see below), `static/app.css`, `static/js/*.js`.
- JS modules: `main.js` (wiring), `live.js` (EventSource, reconnect, resync), `status.js` (dialog
  flow and POST), `rows.js` (apply a patch to the table), and pure modules `note.js` (normalize
  and check a note), `order.js` (insert position from sort keys), `patch.js` (turn a patch into
  operations). Pure modules have tests in `internal/server/web/test/*.test.js`, outside
  `static/` so they are not embedded.
- Fonts (checked while vendoring): the package ships ChicagoFLF ("All Rights Reserved" in the
  font's name table), ChiKareGo2 and FindersKeepers (author only, no license stated) and Monaco
  (CC BY-SA 3.0, share-alike). None clearly allows redistribution under this repository's
  license, so none is vendored. The four `@font-face` rules are removed from the vendored
  `system.css` (so no `url()` is left unresolved) and `app.css` maps the family names system.css
  uses (`Chicago`, `Chicago_12`, `Geneva_9`, `Monaco`) to local system fonts with `local()`.
- Row ordering attributes: `data-sort` with a NUL separator cannot survive `html/template`
  (NUL in an attribute becomes U+FFFD, which sorts after letters). Rows carry `data-company` and
  `data-title` (lowercased) instead, and `order.js` compares company, title, then id.
- Status POST: `fetch` with JSON `{"status", "note"}`; the response is the updated row HTML.
  Errors come back as JSON `{"error"}` with 400, 404 or 409 and are shown in the dialog.

## R9. Node tooling

- Decision: `package.json` (private, no runtime deps) with devDependencies pinned exactly:
  eslint 10.16.0, @eslint/js 10.0.1, globals 17.15.0, prettier 3.10.1; `package-lock.json`
  committed; `.node-version` `25.9.0` read by `actions/setup-node`. Scripts: `lint` (ESLint and
  `prettier --check` on `internal/server/web/**/*.{js,css}` minus `vendor/`), `fmt`
  (`prettier --write`), `test` (`node --test "internal/server/web/test/*.test.js"`: Node 25 treats a bare directory argument as a
  module path, so the glob is needed).
- Makefile: `node_modules` target depending on `package-lock.json` runs `npm ci`; `lint` and
  `test` depend on it and fail with "Node is required for the frontend checks" when `npm` is
  missing; `build` does not depend on Node.
- CI: add `actions/setup-node` with `node-version-file: .node-version` and npm cache before
  `make lint test build`.

## R10. Note normalization

- Decision: newlines and tabs become spaces, runs of spaces collapse, trimmed; more than 500
  characters is rejected (400) on the server; the dialog applies the same rule live (`note.js`)
  so the person sees it before sending. The server is the authority.

## R11. Logging

- Decision: `slog` text handler on stderr, injected from `main`; the server logs start, stop,
  refused requests at debug level, unreadable job files at warn level. No request bodies or
  tokens are logged.
