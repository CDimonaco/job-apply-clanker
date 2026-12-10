# Tasks: job list UI

**Input**: spec.md, plan.md, research.md, data-model.md and contracts/http.md in `/specs/008-job-list-ui/`

Tests come before the code they cover. Tick each checkbox in the commit that completes it. Fixtures use fictional companies only. Every decision is in research.md (R1 to R13); a deviation goes in its "Deviations" section with the reason.

## Phase 1: Foundational

- [x] T001 [P] `place.Expand(locations []string) []string` in internal/place/region.go (research R2, data-model `Row.Covers`): each location, plus the members of region locations, deduplicated and sorted. Test in internal/place/place_test.go: for every location value (each ISO code, EU, EMEA, AMER, GLOBAL) and every filter value (same set), `slices.Contains(Expand([]string{L}), V) || slices.Contains(Expand([]string{L}), "GLOBAL")` equals `Covers(L, V)`; empty input gives an empty slice
- [x] T002 [P] `place.Countries() []Country{Code, Name}` from the iso table, sorted by name, in internal/place/place.go, with a test (count matches the table, a known pair present)
- [x] T003 [P] `applicationsDir` constant and `Workspace.ApplicationsPath()` in internal/workspace/workspace.go, used by internal/workspace/init.go (research R9)
- [x] T004 [P] Pure module internal/server/web/static/js/fuzzy.js (research R3): `normalize`, `matchScore(query, text)` returning a number or `null`; tests in internal/server/web/test/fuzzy.test.js: "tidwtr" matches "Tidewater", "sam call" matches a text holding "recruiter call with Sam", accents ignored ("zurich" matches "Zürich"), a missing token gives `null`, adjacent and word-start matches score higher than scattered ones, empty query matches everything
- [x] T005 [P] Pure module internal/server/web/static/js/state.js (research R4, data-model "View state"): `parseState(searchParams)` and `serializeState(state)`; tests in internal/server/web/test/state.test.js: defaults omitted from the output, round trip of a full state, unknown keys and invalid values (bad status, bad sort, `open=x`) fall back to defaults, DISCARDED never enters `statuses`
- [x] T006 [P] Pure module internal/server/web/static/js/view.js (research R5, data-model "Visibility rule"): `computeView(rows, state)` returning ordered visible ids; tests in internal/server/web/test/view.test.js covering each visibility clause alone and combined, every sort column in both directions, empty pay and empty updated last in both directions, score order when `q` is set with ties by company/title/id. Delete static/js/order.js and test/order.test.js
- [x] T007 [P] `checkNote(text, required)` in internal/server/web/static/js/note.js (research R7) with tests in internal/server/web/test/note.test.js: empty required note gives the reason error, whitespace-only counts as empty, optional unchanged

## Phase 2: User Story 1 - See the jobs at a glance (P1)

**Independent test**: handler tests render the fictional rows with every cell and attribute of contracts/http.md.

- [x] T008 [US1] Handler tests first in internal/server/handlers_test.go: `GET /` renders the six column headers and, for fictional jobs, "IT, DE +3" with the full `title`, a region location as is, pay text unchanged, empty pay, Updated date, `class="closed"` and the closed label, the posting link with `target="_blank" rel="noopener noreferrer"` and no link when the URL is empty, the role link to `/jobs/<id>`, `data-covers` for an EU job, `data-search` containing a history note; a note holding `<script>` appears escaped
- [x] T009 [US1] `rowView` fields of data-model `Row` (LocationShort, LocationFull, Covers, Pay, Updated, Closed, Reason, Search, URL) in internal/server/render.go; templates internal/server/web/templates/row.html and jobs.html (six columns, research R11); CSS in internal/server/web/static/app.css (closed rows greyed, ellipsis cells, label, reason)
- [x] T010 [US1] Status select carries `data-label`; internal/server/web/static/js/status.js builds the dialog title from it, restores with `select.status[data-id=...]`, and takes an `onChanged(html)` callback (research R10); rows.js `upsertRow` replaces or appends without ordering; live.js calls back after a patch and after resync; main.js wires the list page. Column headers sort through the view (click toggles direction), stored in state

## Phase 3: User Story 2 - Find a job (P1)

**Independent test**: the pure tests of T004 to T006 plus a handler test for the toolbar.

- [x] T011 [US2] Handler test: `GET /` renders the toolbar (search, status checkboxes without DISCARDED, country select with Any, the four regions and the ISO countries by name, Open only checked, Show discarded unchecked, Clear filters), the empty notice hidden, and the counter
- [x] T012 [US2] Toolbar in internal/server/web/templates/jobs.html (research R12) with the country options from `place.Countries()` passed by internal/server/render.go
- [x] T013 [US2] DOM module internal/server/web/static/js/filters.js: read the rows' data attributes, fill the company select from distinct companies, read state from `location.search`, apply `computeView` (hide and reorder rows, counter "N of M jobs", empty notice), write state with `history.replaceState` on every change, Clear filters resets to defaults; main.js calls it on load and from the live and status callbacks

## Phase 4: User Story 3 - Discarded jobs and why (P2)

- [ ] T014 [US3] Tests first: `GET /` and `GET /rows` include DISCARDED rows with "Discarded: <last DISCARDED note>" and "Discarded: no reason recorded"; a patch for a job that becomes DISCARDED carries it in `rows`, not `removed` (internal/server/live_test.go); `POST /jobs/{id}/status` to DISCARDED with an empty or whitespace note returns 400 with the contract message, writes nothing and appends no event; with a note it succeeds as before
- [ ] T015 [US3] Keep DISCARDED jobs in `loadRows` (internal/server/render.go) and `buildPatch` (internal/server/live.go); `Reason` from the last DISCARDED history entry; the reason check in `handleStatus` (internal/server/handlers.go)
- [ ] T016 [US3] status.js: when the target is DISCARDED, the label reads "Reason (required, up to 500 characters)" and `checkNote(text, true)` drives Confirm; otherwise the 002 label and optional note

## Phase 5: User Story 4 - One job in full (P2)

- [ ] T017 [US4] Tests first in internal/server/handlers_test.go: `GET /jobs/{id}` shows company, title, all locations, pay, posting link, closed label, agent_trap sentences, history oldest first, posting body escaped inside `<pre>` (a body with `<script>` and a markdown link stays text), the status select; application folder cases: missing ("No application prepared yet"), two files listed sorted, a subfolder and a symlink not listed, no file content in the response; unknown id 404 page with link to `/`; unreadable file 500 page; invalid id 400; `GET /jobs/{id}/view` returns only the fragment; both routes refuse without a session (401) and with a foreign Host (400)
- [ ] T018 [US4] Routes in internal/server/server.go, handlers in internal/server/handlers.go, `jobView` in internal/server/render.go (data-model "Job page"), new template internal/server/web/templates/job.html (`job-page`, `job-view`), layout switch in layout.html (research R8, R9)
- [ ] T019 [US4] DOM module internal/server/web/static/js/job.js: refresh `#job-view` from `/jobs/{id}/view` when a patch names the page's id and after a status change; 404 shows the "No job with this id" notice; back link per research R8; main.js picks list or job page by the presence of `#job-view`

## Phase 6: Polish

- [ ] T020 [P] docs/design.md and README.md per research R13
- [ ] T021 Run `make lint test build`
- [ ] T022 (reviewer) Quickstart checks 1 to 9 in a throwaway workspace; SC-001 measured with 250 fictional jobs (time of `computeView` plus DOM update per keystroke), result written in research.md; mutation checks on `Expand`, the visibility rule, the DISCARDED reason check and the application file filter

## Dependencies

T001 to T007 are independent. US1 (T008 to T010) needs T001 and T006. US2 needs US1 and T002, T004, T005. US3 needs T007 and US1. US4 needs T003 and T010. Polish last.

## Implementation strategy

US1 plus US2 is the MVP: the list becomes usable. US3 and US4 follow on the same branch. Push to main at each phase checkpoint after `make lint test` passes.
