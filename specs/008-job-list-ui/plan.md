# Implementation Plan: job list UI

**Branch**: `008-job-list-ui` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/008-job-list-ui/spec.md`

## Summary

Turn the 002 job list into the page where the person looks at their jobs: six columns, client-side filters (status, country with `--country` semantics, company, open only, discarded toggle) and a hand-written fuzzy search, view state in the query string, and a page per job with history, posting text and the names of the application files. Discarding from the UI requires a reason. Rows stay server-rendered and carry their filter data as attributes; one pure view function filters and orders them after every change. Nothing new is stored and no event type is added. Details in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.26 (`CGO_ENABLED=0`); browser JS as native ES modules; Node 25 for dev tooling only

**Primary Dependencies**: none new. Go: chi, fsnotify, html/template. Browser: system.css (vendored)

**Storage**: none new; reads `jobs/*.md` and lists `applications/<id>/`

**Testing**: `go test -race` (httptest handler tests, table tests, the `Expand`/`Covers` equivalence test); `node --test` for the pure modules `fuzzy.js`, `state.js`, `view.js`, `note.js`

**Target Platform**: macOS and Linux; current desktop browsers

**Project Type**: CLI with an embedded local web UI

**Performance Goals**: filter and keystroke to updated list under 100 ms with 250 jobs (SC-001); job page change visible within 2 s

**Constraints**: no framework, no bundler, no new dependency; every value escaped by html/template; same security guards as 002

**Scale/Scope**: one person, a few hundred jobs

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Check | Result |
|-----------|-------|--------|
| I. Person approves submissions | No submit path, no apply button | Pass |
| II. Deterministic binary | No network beyond loopback, no AI, no new output format for the agent | Pass |
| III. Plain files | Status change keeps the 002 write path (lock, atomic replace, history entry, event); nothing new stored; view state lives in the URL | Pass |
| IV. Local-only and locked down | New routes under the session guard; ids validated before file access; application folder listed by name only, regular files only, no content served; posting text rendered as escaped plain text; posting links `noopener noreferrer`; CSP unchanged | Pass |
| V. Simplicity | No new dependency; partial templates (`job.html`); one module per responsibility (`fuzzy`, `state`, `view` pure and tested; `filters`, `job` touch the DOM); `order.js` deleted | Pass |
| Development Workflow | `make lint test` cover the new Go and JS; fictional companies in fixtures | Pass |
| Distribution | Embedded files as committed | Pass |

Post-design re-check: pass.

## Project Structure

### Documentation (this feature)

```text
specs/008-job-list-ui/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── http.md
└── tasks.md            # /speckit-tasks
```

### Source Code (repository root)

```text
internal/place/
├── region.go           # + Expand(locations) []string
├── place.go            # + Countries() []Country (code, name) from the iso table
└── place_test.go       # + Expand equivalent to Covers for every pair
internal/workspace/
├── workspace.go        # + applicationsDir, ApplicationsPath()
└── init.go             # uses applicationsDir
internal/server/
├── server.go           # + GET /jobs/{id}, GET /jobs/{id}/view
├── render.go           # rowView gains the new fields; jobView; discarded rows kept
├── handlers.go         # job page handlers; reason required for DISCARDED
├── live.go             # discarded jobs patched as rows, not removed
├── handlers_test.go    # new cases (see tasks)
└── web/
    ├── templates/
    │   ├── layout.html         # switch between list and job page
    │   ├── jobs.html           # toolbar, six columns, empty notice, counter
    │   ├── row.html            # new cells and data attributes
    │   ├── job.html            # NEW: job-page, job-view
    │   └── status_dialog.html  # label set by status.js
    ├── static/app.css
    ├── static/js/
    │   ├── fuzzy.js    # NEW pure
    │   ├── state.js    # NEW pure
    │   ├── view.js     # NEW pure (replaces order.js)
    │   ├── filters.js  # NEW DOM: toolbar, apply view, URL sync
    │   ├── job.js      # NEW DOM: job page live refresh
    │   ├── note.js     # checkNote(text, required)
    │   ├── rows.js     # upsert without insertIndex
    │   ├── status.js   # data-label, callback
    │   ├── live.js     # calls back after patch and resync
    │   └── main.js     # picks list or job page
    └── test/           # fuzzy, state, view, note tests; order.test.js removed
docs/design.md, README.md
```

**Structure Decision**: extend the 002 server in place; no new package.

## Complexity Tracking

None.
