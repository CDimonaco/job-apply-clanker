---
description: "Task list for local UI foundations and events"
---

# Tasks: local UI foundations and events

**Input**: Design documents from `/specs/002-local-ui-events/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/http.md, contracts/cli.md, quickstart.md

**Tests**: required by the constitution: Go table tests, HTTP tests for every security rule, `node --test` for pure JS modules. Test tasks come before the code they cover.

**Traceability**: tick each checkbox in the commit that completes the task.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on unfinished tasks)
- **[Story]**: US1 to US6 from spec.md

---

## Phase 1: Setup (delivers US6, frontend tooling)

**Purpose**: dependencies and the Node dev tooling the constitution requires from the first JS file (research R9)

- [x] T001 Add github.com/go-chi/chi/v5 and github.com/fsnotify/fsnotify to go.mod
- [x] T002 [P] Create package.json (private, devDependencies pinned exactly: eslint 10.16.0, @eslint/js 10.0.1, globals 17.15.0, prettier 3.10.1; scripts lint, fmt, test per research R9), run `npm install` to produce package-lock.json, and add .node-version with 25.9.0, in package.json
- [x] T003 [P] Create ESLint flat config (recommended rules, browser globals for internal/server/web/static/js, node globals for internal/server/web/test, ignore vendor/) in eslint.config.js
- [x] T004 [P] Create Prettier config and ignore file (ignore internal/server/web/static/vendor/, node_modules/, specs/) in .prettierrc.json and .prettierignore
- [x] T005 Extend Makefile: `node_modules` target from package-lock.json running `npm ci`, a check that fails with "Node is required for the frontend checks" when npm is missing, `lint` runs `npm run lint` after golangci-lint, `fmt` runs `npm run fmt`, `test` runs `npm test` after go test; `build` unchanged, in Makefile
- [x] T006 Add actions/setup-node with node-version-file .node-version and npm cache before `make lint test build` in .github/workflows/ci.yml
- [x] T007 Add node_modules/ to .gitignore

---

## Phase 2: Foundational

**Purpose**: event log, combined write, server info, template set and router skeleton

**⚠️ CRITICAL**: no story work starts before this phase is done

- [x] T008 [P] Write tests for events: append assigns data-model.md Event.seq 1, 2, 3 under concurrency (50 goroutines, no gaps, no duplicates); Event.at is RFC 3339 UTC; a cut last line is closed and skipped by readers, next seq continues; ReadEvents with and without advance; Cursor missing, garbage, beyond last; concurrent readers deliver each event once (SC-005), in internal/workspace/events_test.go
- [x] T009 Implement Event (data-model.md Event.seq, Event.at, Event.type, Event.job, Event.from, Event.to, Event.note with omitempty), appendEventLocked, ReadEvents(advance) and the Cursor file per research R4 in internal/workspace/events.go
- [x] T010 Add `UpdateJobEmit(id, fn func(*job.Job) (*Event, error))` running the job write and the event append under one lock; `UpdateJob` delegates to it; test that a failed job write appends no event, in internal/workspace/workspace.go and internal/workspace/workspace_test.go
- [x] T011 [P] Write tests and implement server info per data-model.md ServerInfo.port, ServerInfo.pid, ServerInfo.token, ServerInfo.started_at: write with mode 0600 (temp file created 0600 then renamed), read, `Live()` via signal 0, remove, in internal/workspace/serverinfo.go and internal/workspace/serverinfo_test.go
- [x] T012 [P] Vendor system.css 0.1.11 with its LICENSE, the files its url() references (button.svg, button-default.svg, ChicagoFLF and ChiKareGo2 woff/woff2) and the font licenses; check every url() resolves, in internal/server/web/static/vendor/system.css/
- [x] T013 Create the embed and template set: layout, jobs page, `row` and `status-dialog` partials per research R8, in internal/server/web/web.go and internal/server/web/templates/
- [x] T014 Implement `server.New(Options{Workspace, Port, Log, Now})` with the chi router, Recoverer, route groups per research R1 (handlers stubbed with 501), listener on 127.0.0.1, `Run(ctx)` with graceful shutdown, in internal/server/server.go
- [x] T015 Implement row rendering helpers (job to row view, sort key per data-model.md Job row) in internal/server/render.go

**Checkpoint**: events and server info tested; the router starts and serves 501 behind no guards yet.

---

## Phase 3: User Story 5 - Nobody else can use the UI (Priority: P1)

**Goal**: every rule of contracts/http.md enforced before any real route exists.

**Independent Test**: `go test ./internal/server -run Guard` covers each rule; quickstart section 3.

- [x] T016 [P] [US5] Write HTTP table tests: missing or wrong cookie (401), `/auth` with wrong token (401) and right token (303 to `/`, cookie HttpOnly, SameSite=Strict, Path=/, no token in Location), wrong Host with valid cookie (400), POST without or with foreign Origin (403), invalid job id (400 before any file access, checked with a missing workspace dir), security headers present on every response, in internal/server/guard_test.go
- [x] T017 [US5] Implement Host guard, session guard (constant-time compare), Origin guard and security headers per research R2 and R3 and contracts/http.md, and the `/auth` handler, in internal/server/guard.go

**Checkpoint**: every rule of contracts/http.md has a passing test.

---

## Phase 4: User Story 1 - Open the UI and see my jobs (Priority: P1) 🎯 MVP

**Goal**: `clanker ui` starts, opens the browser, the page lists every readable job.

**Independent Test**: quickstart section 2.

- [x] T018 [P] [US1] Write tests: `GET /` lists every job of a seeded workspace in `clanker job list` order with company, role, status; HTML in values is escaped; an unreadable job file is left out and counted in the notice; `GET /rows` returns the tbody, in internal/server/handlers_test.go
- [x] T019 [US1] Implement `GET /` and `GET /rows` and the static file handler with `Cache-Control: no-cache`, logging unreadable files at warn, in internal/server/handlers.go
- [x] T020 [P] [US1] Write the page styles on top of system.css in internal/server/web/static/app.css
- [x] T021 [P] [US1] Write tests for `clanker ui`: refuses outside a workspace; refuses when server.json names a live process and prints its address; replaces a stale server.json; `--port` in use exits 1 naming the port; `--json` prints url, port and pid; context cancel removes server.json, in cmd/clanker/ui_test.go
- [x] T022 [US1] Implement `clanker ui [--port] [--no-open]`: build the server, write server.json, print the address per contracts/cli.md, open the browser with `open`/`xdg-open` (failure logged, server keeps running), stop on SIGINT/SIGTERM via signal.NotifyContext and remove server.json, in cmd/clanker/ui.go
- [x] T023 [US1] Inject a slog text handler on stderr from the composition root and pass it to the server (research R11) in cmd/clanker/main.go

**Checkpoint**: quickstart section 2 passes.

---

## Phase 5: User Story 2 - Change a status from the UI and let the agent know (Priority: P1)

**Goal**: dropdown, note dialog, job write and `status.changed` event in one lock.

**Independent Test**: quickstart section 4 (without `--wait`).

- [x] T024 [P] [US2] Write `node --test` tests for note normalization (newlines and tabs to spaces, collapsed runs, trimmed, 500-character limit) in internal/server/web/test/note.test.js
- [x] T025 [P] [US2] Implement the pure note module per research R10 in internal/server/web/static/js/note.js
- [x] T026 [P] [US2] Write tests for `POST /jobs/{id}/status`: 200 with the updated row and file and one event with data-model.md Event.from, Event.to, Event.note; same status 409 with the CLI message and no write, no event; unknown status, note over 500 characters, bad JSON 400; missing job 404; job changed on disk since page load uses the on-disk status as `from`, in internal/server/handlers_test.go
- [x] T027 [US2] Implement the status handler with server-side normalization of data-model.md Status change request.note and validation of Status change request.status, using `UpdateJobEmit`, in internal/server/handlers.go
- [x] T028 [US2] Implement the dialog flow (open on select change, Cancel restores the previous value, Confirm POSTs JSON, errors shown in the dialog, row replaced with the response) in internal/server/web/static/js/status.js
- [x] T029 [US2] Implement the entry module wiring status.js and live.js in internal/server/web/static/js/main.js

**Checkpoint**: a UI status change writes the file and one event.

---

## Phase 6: User Story 3 - The agent waits for what the person does (Priority: P1)

**Goal**: `clanker events` with cursor, `--peek`, `--wait`, exit 2.

**Independent Test**: quickstart section 4 with `--wait`.

- [x] T030 [P] [US3] Write tests: prints unread events as JSON lines and advances; second run prints nothing; `--peek` does not advance; `--wait` returns as soon as an event is appended from another goroutine (under 1 s, SC-002); `--wait --timeout 300ms` exits 2 with empty stdout; works without a server, in cmd/clanker/events_test.go
- [x] T031 [US3] Implement `clanker events [--wait] [--timeout] [--peek]` with the 250 ms polling loop and its `ponytail:` comment (research R4), exit code 2 on timeout, invalid lines reported on stderr, in cmd/clanker/events.go and cmd/clanker/main.go

**Checkpoint**: quickstart section 4 passes.

---

## Phase 7: User Story 4 - Changes made by the agent appear live (Priority: P2)

**Goal**: fsnotify to SSE patches, coalesced, with resync after reconnect.

**Independent Test**: quickstart section 5.

- [x] T032 [P] [US4] Write `node --test` tests for patch handling (patch JSON to a list of replace, insert, remove operations; unknown fields ignored) and insert order from sort keys, in internal/server/web/test/patch.test.js and internal/server/web/test/order.test.js
- [x] T033 [P] [US4] Implement the pure patch and order modules in internal/server/web/static/js/patch.js and internal/server/web/static/js/order.js
- [x] T034 [P] [US4] Write tests for the watcher and hub: a CLI write produces one patch with the row; 50 writes within 200 ms produce one patch; temp files ignored; a deleted file appears in `removed`; an unreadable file is in `removed` and counted in `skipped`; a slow client is dropped without blocking others; `GET /stream` sends `event: patch` frames and pings, in internal/server/live_test.go
- [x] T035 [US4] Implement the fsnotify watcher with 200 ms coalescing, the hub and the SSE handler per research R5, in internal/server/live.go
- [x] T036 [US4] Implement applying patches to the table in internal/server/web/static/js/rows.js
- [x] T037 [US4] Implement the EventSource client with offline state and resync via `GET /rows` on reconnect in internal/server/web/static/js/live.js

**Checkpoint**: quickstart section 5 passes.

---

## Phase 8: Polish & Cross-Cutting Concerns

- [ ] T038 [P] Update docs/design.md: events in the workspace package, token valid for the server lifetime, CLI changes emit no events, chi, exit codes of `events`, in docs/design.md
- [ ] T039 [P] Add `clanker ui` and `clanker events` to the README with the agent loop example in README.md
- [ ] T040 Run every section of quickstart.md and record results in specs/002-local-ui-events/quickstart.md
- [ ] T041 Run `make lint test build`; check that a formatting error in a JS file fails `make lint` and a broken order function fails `make test` (US6), then restore (Makefile)

---

## Dependencies & Execution Order

- Setup (Phase 1): T001 first; T002 to T004 in parallel; T005 needs T002; T006 needs T002.
- Foundational (Phase 2): after Setup. T009 after T008; T010 after T009; T013 needs T012 for the CSS links; T014 needs T013.
- US5 (Phase 3): after Foundational; every later story's routes sit behind its guards.
- US1 (Phase 4): after US5.
- US2 (Phase 5): after US1 (the dialog lives on the page).
- US3 (Phase 6): after Foundational only (needs the event log; tests append events directly), so it can run in parallel with US5, US1, US2.
- US4 (Phase 7): after US1.
- Polish: after all stories.

### Parallel Opportunities

- T002, T003, T004 together; T008, T011, T012 together.
- US3 alongside US5/US1/US2.
- Within US2: T024 to T026 together. Within US4: T032 to T034 together.

---

## Parallel Example: User Story 4

```bash
Task: "Write node --test tests for patch and order in internal/server/web/test/"
Task: "Implement patch.js and order.js in internal/server/web/static/js/"
Task: "Write watcher and hub tests in internal/server/live_test.go"
```

---

## Implementation Strategy

### MVP

Setup, Foundational, US5, US1: a secure page listing the jobs. Then US2 and US3 together give the person-to-agent channel, which is the point of the feature. US4 last.

### Incremental Delivery

Commit and push at each checkpoint; CI runs Go and JS checks from Phase 1 on.
