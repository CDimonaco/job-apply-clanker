# Feature Specification: local UI foundations and events

**Feature Branch**: `002-local-ui-events`

**Created**: 2026-12-02

**Status**: Draft

**Input**: User description: "Local web UI and events, as described in docs/design.md (sections Events, Web UI, Security, CLI: `clanker ui`, `clanker events`) and bound by the constitution (principle IV and the frontend rules of principle V). Scope: `clanker ui [--port 0] [--no-open]` serving the embedded UI on 127.0.0.1 with the token-to-cookie exchange, Host and Origin checks, server.json with mode 0600; main window with the jobs table (company, role, locations, Italy flag, range, status, apply state), filters for status, Italy and company, sorting by column; status dropdown per row with an optional note dialog, writing through the same workspace package and emitting `status.changed`; Job window with posting text, history log and link; live updates over Server-Sent Events when files in jobs/ change (fsnotify); `.clanker/events.jsonl` append-only with seq numbers and `clanker events [--wait] [--timeout] [--peek]` with the cursor and exit code 2 on timeout; Go html/template partials, vanilla ES modules split by responsibility, system.css; Node dev tooling (package.json, ESLint, Prettier, node --test) wired into make lint/fmt/test and CI. Out of scope: Apply button and apply pipeline, Review window, base CV upload, cv render, ATS fetch, skill install."

## User Scenarios & Testing *(mandatory)*

Actors: the **person**, who uses the browser UI; the **agent**, which runs `clanker` commands
and reads the events the person's actions produce; any **other local process or web page**,
which must not be able to use the UI.

### User Story 1 - Open the UI and see my jobs (Priority: P1)

The person runs `clanker ui` in the workspace. A browser tab opens, already authorized, on a
page that lists every job with company, role and status. This page is deliberately minimal:
it exists to exercise the server, the templates, the live updates and the event log. Its real
layout (columns, filters, sorting, Job window) is a later UI spec.

**Why this priority**: every later UI feature sits on this server and page structure.

**Independent Test**: on a workspace imported from the sample tracker, start the UI with
`--no-open`, open the printed address: the page lists the same jobs as `clanker job list`.

**Acceptance Scenarios**:

1. **Given** a workspace, **When** the person runs `clanker ui`, **Then** the server starts on
   a random local port, the default browser opens the page already authorized, and the
   terminal prints the address and how to stop the server.
2. **Given** `--no-open`, **When** the UI starts, **Then** no browser opens and the full
   address to open is printed.
3. **Given** the page, **When** it loads, **Then** it lists every readable job with company,
   role and status, in the order of `clanker job list`.

---

### User Story 2 - Change a status from the UI and let the agent know (Priority: P1)

The person hears back from a company and changes that job's status from the row's dropdown.
A small dialog asks for an optional note. The change is written to the job file exactly as
`clanker job status` would, and an event is recorded so the agent learns about it.

**Why this priority**: status updates are the most frequent action, and the event log is the
channel every later feature (apply, review) uses to talk to the agent.

**Independent Test**: change a status in the UI with a note; the job file shows the new
status and one appended history entry; `clanker events` prints one `status.changed` event
with from, to and note.

**Acceptance Scenarios**:

1. **Given** a row with status `NOT_APPLIED`, **When** the person picks `APPLIED` and confirms
   the dialog with note "via referral", **Then** the job file has `status: APPLIED` and one new
   history entry with today's date and that note, and earlier entries are unchanged.
2. **Given** the dialog, **When** the person cancels, **Then** nothing is written, no event is
   recorded and the dropdown shows the previous status again.
3. **Given** a confirmed change, **When** the agent runs `clanker events`, **Then** it prints
   one line `{"seq": N, "at": ..., "type": "status.changed", "job": ..., "from": "NOT_APPLIED", "to": "APPLIED", "note": "via referral"}`
   and a second run prints nothing new.
4. **Given** the job was changed on disk since the page loaded (by the agent), **When** the
   person confirms a change, **Then** the change applies to the current file (no lost history
   entry) and the event's `from` is the status that was on disk.

---

### User Story 3 - The agent waits for what the person does (Priority: P1)

The agent runs `clanker events --wait` and blocks until the person does something in the UI,
then gets the events as JSON lines. Events survive a crash or restart of either side.

**Why this priority**: without it the agent has to poll files or ask in chat; it is the
foundation of the apply pipeline.

**Independent Test**: start `clanker events --wait --timeout 1m` in one terminal, change a
status in the UI: the command prints the event and exits 0 within a second. With no action it
exits 2 when the timeout expires.

**Acceptance Scenarios**:

1. **Given** no unread events, **When** the agent runs `clanker events --wait --timeout 30s`,
   **Then** it blocks; when an event is recorded it prints it, advances the cursor and exits 0.
2. **Given** no events within the timeout, **When** the timeout expires, **Then** it prints
   nothing and exits 2.
3. **Given** three unread events, **When** the agent runs `clanker events --peek`, **Then** it
   prints all three and a later `clanker events` prints the same three.
4. **Given** the UI server is not running, **When** the agent runs `clanker events`, **Then**
   it still reads the log from disk.
5. **Given** events recorded while the agent was not running, **When** the agent starts and
   runs `clanker events`, **Then** it gets every event after its cursor, in order.

---

### User Story 4 - Changes made by the agent appear live (Priority: P2)

While the page is open, the agent edits jobs from the CLI (status, notes, imports). The list
updates without a reload.

**Why this priority**: the person and the agent work at the same time; a stale page leads to
wrong decisions, but a reload is an acceptable fallback.

**Independent Test**: with the page open, run `clanker job status <id> REJECTED` in a terminal:
the row's status changes in the page within 2 seconds; run `clanker import` on a new tracker:
new rows appear.

**Acceptance Scenarios**:

1. **Given** the page is open, **When** a job file changes on disk, **Then** its row updates
   within 2 seconds.
2. **Given** the page is open, **When** a job file is created or deleted, **Then** the row
   appears or disappears.
3. **Given** the connection drops (laptop sleep, server restart), **When** it comes back,
   **Then** the page resynchronizes without a manual reload, or shows that it is offline while
   the server is down.

---

### User Story 5 - Nobody else can use the UI (Priority: P1)

Only the person who started the server, through the browser tab it opened, can read or change
anything. Other local processes, other users on the machine, and web pages open in the same
browser cannot.

**Why this priority**: the workspace holds personal data and the UI can change it in the
person's name (constitution principle IV).

**Independent Test**: automated HTTP tests covering each rule below, and a manual check that
`curl` to the port without the cookie gets refused.

**Acceptance Scenarios**:

1. **Given** the server, **When** any request arrives without a valid session, **Then** it is
   refused, except the authorization link.
2. **Given** the authorization link, **When** the browser opens it, **Then** the session is
   granted and the browser is redirected to the page without the secret in the address bar.
3. **Given** a request whose Host is not the loopback address and port of this server,
   **When** it arrives, **Then** it is refused, also with a valid session.
4. **Given** a state-changing request whose Origin is missing or different, **When** it
   arrives, **Then** it is refused.
5. **Given** a request naming a job id that is not a valid id, **When** it arrives, **Then** it
   is refused before any file is read.
6. **Given** the server is running, **When** another user on the machine reads the
   server info file, **Then** they cannot (the file is readable only by its owner).

---

### User Story 6 - Frontend held to the same standard as the Go code (Priority: P2)

The maintainer changes the UI with the same confidence as the Go code: templates split into
partials, JavaScript split into small modules, lint, format check and tests run by the same
`make` targets locally and in CI.

**Why this priority**: required by the constitution (1.2.0) from the first JS file.

**Independent Test**: from a clean clone, `make lint test` runs ESLint, the Prettier check and
the JS tests next to the Go ones; a formatting error in a JS file fails `make lint`; a broken
sort function fails `make test`.

**Acceptance Scenarios**:

1. **Given** a clean clone with Node installed, **When** the maintainer runs `make lint test
   build`, **Then** Go and JS checks all run and pass, and CI runs the same.
2. **Given** a release build or `go install`, **When** it runs, **Then** it serves the UI with
   no Node installed and no build step.

---

### Edge Cases

- `clanker ui` when another clanker UI for the same workspace is running: it refuses to start
  and prints the address of the running one; a server info file left by a crashed server
  (process gone) is replaced.
- `--port` given and already in use: clear error naming the port, exit 1.
- The browser cannot be opened (no desktop, SSH session): the address is printed and the server
  keeps running.
- Ctrl-C or SIGTERM: the server stops, open pages show offline, the server info file is
  removed.
- Status change for a job deleted since the page loaded: the person sees "job not found", the
  row disappears.
- Status change to the current status (two tabs): refused with the same message as the CLI,
  nothing written, no event.
- Note text with newlines or very long text: stored as one line (newlines become spaces), at
  most 500 characters, rejected beyond.
- Job values containing HTML or scripts (company, role, note): shown as text, never executed.
- A job file that does not parse: left out of the page; the server logs which file and the
  page shows how many files were skipped.
- `events.jsonl` with a corrupted last line (crash mid-write): readers skip it and report it on
  stderr; the next event still gets the next seq.
- Cursor file missing: treated as 0 (all events unread). Cursor pointing beyond the last
  event: treated as up to date.
- Two `clanker events` readers at once: each event is delivered once; the cursor never moves
  backwards.
- Jobs folder with hundreds of files changing at once (an import): the page receives the
  changes in batches, not one refresh per file.
- Node missing on the maintainer's machine: `make lint` and `make test` fail with a message
  saying Node is required for the frontend checks; `make build` still works.

## Clarifications

### Session 2026-12-02

- Q: Should this spec decide the UI's features or only its foundations? A: Foundations only
  (server, security, events, live updates, frontend structure and tooling) plus a minimal page
  that exercises them: a job list and the status change. Layout, filters, sorting and the Job
  window move to a later UI spec, discussed before it is written.
- Q (planning): one-time authorization link or valid for the server's lifetime? A: Valid for
  the server's lifetime, so a closed tab can be reopened from the printed address; the secret
  is only in an owner-only file and the person's own browser.

## Requirements *(mandatory)*

### Functional Requirements

**Server and security**

- **FR-001**: `clanker ui` MUST serve on the loopback interface only, on a random free port, or
  on `--port` when given.
- **FR-002**: At start it MUST create a new random secret, record port, process id and secret
  in the workspace's server info file readable only by its owner, and open the browser on the
  authorization address unless `--no-open`.
- **FR-003**: The authorization address MUST exchange the secret for a session cookie that is
  not readable by scripts and not sent cross-site, then redirect to the page without the
  secret. The secret stays valid while the server runs, so the printed address reopens a
  closed tab.
- **FR-004**: Every other request MUST carry a valid session; every request MUST have a Host
  equal to the loopback address or `localhost` with the server's port; every state-changing
  request MUST have an Origin equal to the server's own origin.
- **FR-005**: Job ids in requests MUST be validated against the id format before any file
  access.
- **FR-006**: At shutdown the server MUST remove its server info file; at start it MUST refuse
  to run when the file names a live process, and replace it otherwise.
- **FR-007**: The page MUST NOT execute content from job files: every value is escaped.

**Main page**

- **FR-008**: The page MUST list every readable job with company, role and status, in the
  order of `clanker job list`, and show how many job files could not be read.

**Status change**

- **FR-011**: Each row MUST offer the allowed statuses; picking a different one MUST open a
  dialog with an optional note (one line, at most 500 characters) and Confirm/Cancel.
- **FR-012**: Confirm MUST apply the change through the same workspace writes as the CLI
  (lock, atomic replace, appended history entry) and, in the same operation, append a
  `status.changed` event with `from`, `to` and `note`.
- **FR-013**: Changing to the current status MUST be refused with the CLI's message; nothing
  is written and no event is recorded.

**Live updates**

- **FR-015**: When files in `jobs/` are created, changed or deleted, open pages MUST update the
  affected rows within 2 seconds; bursts of changes MUST be coalesced.
- **FR-016**: After a lost connection the page MUST resynchronize automatically and show an
  offline state while the server is unreachable.

**Events**

- **FR-017**: Events MUST be appended to `.clanker/events.jsonl` under the workspace lock, one
  JSON object per line with `seq` (1, 2, 3, ... never reused), `at` (UTC timestamp), `type`
  and `job`, plus type-specific fields. Existing lines are never rewritten.
- **FR-018**: This feature emits `status.changed` only, and only for changes made in the UI;
  CLI commands do not emit events (the agent already knows what it did).
- **FR-019**: `clanker events` MUST print the events after the cursor as JSON lines, in seq
  order, and advance the cursor to the last printed seq; `--peek` prints without advancing.
- **FR-020**: `--wait` MUST block until at least one event is after the cursor or `--timeout`
  (default 30 minutes) expires; on timeout it prints nothing and exits 2.
- **FR-021**: Reading events MUST NOT need the UI server; concurrent readers MUST NOT deliver
  an event twice or move the cursor backwards.

**Frontend code and tooling**

- **FR-022**: Pages MUST be built from partial templates: a layout, one file per window, and
  the row fragment reused for full renders and live updates.
- **FR-023**: Browser code MUST be ES modules with one responsibility each (live updates,
  status dialog, row rendering, ...); logic without DOM access lives in its own modules and
  has tests.
- **FR-024**: `make lint` MUST run ESLint and a Prettier check on JS and CSS, `make fmt` MUST
  apply Prettier, `make test` MUST run the JS tests, with versions pinned in the lock file; CI
  MUST install Node and run the same targets.
- **FR-025**: The binary MUST serve the embedded files as they are in the repository; no step
  generates or bundles them.

### Key Entities

- **Server info**: port, process id, secret, start time of the running UI; one per workspace;
  owner-only.
- **Session**: browser authorization granted by the authorization address; lives as long as the
  server process.
- **Event**: seq, at, type, job, plus type fields (`status.changed`: from, to, note).
  Append-only log per workspace.
- **Cursor**: the seq of the last event the agent consumed; one per workspace.
- **Job row**: the projection of a job shown on the page (id, company, role, status).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: With the 203 jobs of the real tracker, the page is usable within 1 second of
  opening.
- **SC-002**: A status changed in the UI reaches an agent blocked on `clanker events --wait`
  within 1 second.
- **SC-003**: A change made from the CLI shows up in an open page within 2 seconds, in 100% of
  tested cases (status, note, import of new jobs, deleted file).
- **SC-004**: 100% of requests that break a security rule (no session, wrong Host, wrong or
  missing Origin on writes, invalid id) are refused in the automated tests.
- **SC-005**: No event is lost or delivered twice across 100 UI status changes interleaved with
  agent reads, and seq numbers have no gaps.

## Assumptions

- Single person, single browser, one agent reading events per workspace.
- The server runs only while the person wants it; there is no background service.
- system.css is vendored as a single file with its license, per the constitution rule on
  third-party browser files.
- Node is needed only by the maintainer for lint, format and tests; users of the binary never
  need it.
- macOS and Linux; the browser is opened with the platform's default opener.
- Out of scope, for a later UI spec to be discussed first: the real page layout and columns
  (locations, Italy flag, range, apply state), filters, sorting, the Job window with posting
  text and history.
- Out of scope, for later features: Apply button and apply pipeline, Review window, base CV
  upload, CV render, ATS fetch, skill install, events other than `status.changed`.
