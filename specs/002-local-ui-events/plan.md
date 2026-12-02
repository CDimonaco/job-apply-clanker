# Implementation Plan: local UI foundations and events

**Branch**: `002-local-ui-events` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/002-local-ui-events/spec.md`

## Summary

Add `clanker ui`, a loopback HTTP server with token-to-cookie auth and Host/Origin checks,
serving a minimal job list built from partial templates, a status change that writes the job
and a `status.changed` event under one lock, and live row updates over SSE driven by fsnotify.
Add `clanker events` with a cursor and `--wait`. Bring in the Node dev tooling (ESLint,
Prettier, `node --test`) through the Makefile and CI. Details in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.26 (`CGO_ENABLED=0`); browser JS as native ES modules; Node 25 for
dev tooling only

**Primary Dependencies**: Go: cobra, go.yaml.in/yaml/v3, fsnotify and go-chi/chi v5 (both new, on the approved list since constitution 1.3.0).
Browser: system.css 0.1.11 vendored. Dev: eslint, @eslint/js, globals, prettier (pinned)

**Storage**: workspace files: `.clanker/events.jsonl`, `.clanker/cursor`, `.clanker/server.json`

**Testing**: `go test -race` (httptest for the server, table tests), `node --test` for pure JS
modules

**Target Platform**: macOS and Linux; any current desktop browser

**Project Type**: CLI with an embedded local web UI

**Performance Goals**: page usable within 1 s with ~200 jobs; event to waiting agent within
1 s; CLI change visible in the page within 2 s

**Constraints**: loopback only; no Node at runtime; no bundler; every write through
`internal/workspace`

**Scale/Scope**: one person, one browser, one agent, hundreds of jobs

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Check | Result |
|-----------|-------|--------|
| I. Person approves submissions | No submit path | Pass |
| II. Deterministic binary | No network beyond loopback; events and cursor are plain files; `events` output is JSON lines; exit 2 documented | Pass |
| III. Plain files | Events append-only under the workspace lock; job write and event in one lock; server info and cursor written atomically | Pass |
| IV. Local-only | 127.0.0.1, token to HttpOnly SameSite=Strict cookie, Host and Origin checks, 0600 server.json, ids validated; every rule has an HTTP test ([contracts/http.md](contracts/http.md)) | Pass |
| V. Simplicity and frontend rules | Two new Go dependencies from the approved list (fsnotify, chi, R1); partial templates; ES modules by responsibility with pure modules tested; Node dev-only, pinned; system.css vendored with license and a written reason (R8) | Pass |
| Development Workflow | `make lint`/`fmt`/`test` gain the JS steps; CI installs Node and runs the same targets | Pass |
| Distribution | Embedded files served as committed; `go install` unaffected | Pass |

Post-design re-check: pass. One spec adjustment from research R2 (token valid for the server
lifetime) is recorded in the spec clarifications.

## Project Structure

### Documentation (this feature)

```text
specs/002-local-ui-events/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── http.md
│   └── cli.md
└── tasks.md             # /speckit-tasks
```

### Source Code (repository root)

```text
cmd/clanker/
├── ui.go                  # clanker ui: options, browser opener, signal handling
└── events.go              # clanker events: read, peek, wait loop, exit 2

internal/workspace/
├── events.go              # Event, AppendEvent (locked), ReadEvents, cursor
├── serverinfo.go          # ServerInfo write (0600), read, liveness, remove
└── workspace.go           # UpdateJobEmit; UpdateJob delegates to it

internal/server/
├── server.go              # New(Options), routes, Run/Shutdown
├── guard.go               # Host, session, Origin middleware; security headers
├── handlers.go            # page, rows, status change, auth
├── live.go                # fsnotify watcher, debounce, hub, SSE handler
├── render.go              # template set, row rendering
└── web/
    ├── web.go             # //go:embed templates static
    ├── templates/{layout,jobs,row,status_dialog}.html
    ├── static/app.css
    ├── static/js/{main,live,status,rows,note,order,patch}.js
    ├── static/vendor/system.css/   # css, svgs, fonts, LICENSE files
    └── test/{note,order,patch}.test.js

package.json, package-lock.json, .node-version, eslint.config.js, .prettierrc.json, .prettierignore
```

**Structure Decision**: `internal/server` is the package `docs/design.md` names; events go in
`internal/workspace` (R4) and `docs/design.md` is updated. Dependency direction:
`cmd/clanker` uses `server` and `workspace`; `server` uses `workspace` and `job`.

## Points for tasks and review

- Spec updated for the token lifetime (R2): FR-003, US5, clarifications.
- Update `docs/design.md`: events in `workspace`, token lifetime, CLI-made changes emit no
  events.
- Verify when vendoring: every `url()` in system.css resolves to a vendored file; font licenses
  allow redistribution.
- The status POST is JSON, so the Origin check is the CSRF defence together with SameSite;
  there is no form post.

## Complexity Tracking

No violations.
