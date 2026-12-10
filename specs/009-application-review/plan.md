# Implementation Plan: application review in the browser

**Branch**: `009-application-review` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/009-application-review/spec.md`

## Summary

The agent marks a prepared application ready with a new `clanker apply state` command and waits on `clanker events --wait`. The person opens a review page with the CV line diff, the printable CV in a sandboxed frame and the answers as a form; Approve or Request changes saves the edited answers, moves the `apply` state and appends an `apply.*` event under one lock. A CV page uploads the base CV, keeping the previous file. The list and the job page show the application state. Details in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.26 (`CGO_ENABLED=0`); browser JS as native ES modules; Node 25 for dev tooling only

**Primary Dependencies**: none new. Go stdlib (`archive/zip`, `crypto/sha256`, `mime/multipart`), cobra, chi, go.yaml.in/yaml/v3

**Storage**: job files (`apply` block), `applications/<id>/answers.yaml`, `cv/base.*`, `cv/previous/`, `.clanker/events.jsonl`

**Testing**: `go test -race` (table tests for transitions and answers rules, httptest for every route and refusal, CLI tests); `node --test` for `review-rules.js`

**Target Platform**: macOS and Linux; current desktop browsers

**Project Type**: CLI with an embedded local web UI

**Performance Goals**: decision to waiting agent within 2 s (the `--wait` poll is 250 ms)

**Constraints**: no AI in the binary (documents are not converted by clanker); no submission path; every write through `internal/workspace` under the lock; uploads bounded

**Scale/Scope**: one person, one application reviewed at a time

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Check | Result |
|-----------|-------|--------|
| I. Person approves submissions | Approve sends nothing; the person submits; APPLIED only when they say so. The old design step where the agent submits is removed from docs/design.md | Pass |
| II. Deterministic binary | Word and PDF stay unconverted by clanker; the agent converts. Diff and answer rules are deterministic | Pass |
| III. Plain files | State in the job file through `job.SetApplyState` and `Job.Append`; answers written atomically under the job lock with the event; previous base CV moved, never deleted | Pass |
| IV. Local-only and locked down | New routes under session and Origin guards; ids validated; only `cv.html` served from an application folder, sandboxed with its own CSP; `next` on `/auth` restricted to review paths; upload size, extension and content checked; the token only in the URL given to the person | Pass |
| V. Simplicity | No dependency; LCS diff marked `ponytail:`; one new package (`internal/answers`) for a format shared by CLI and server; pure rules module tested | Pass |
| Development Workflow | `make lint test`; fictional fixtures; skill drift test covers `apply state` | Pass |

Post-design re-check: pass. Spec FR-010 widened (research R2), recorded in the spec.

## Project Structure

### Documentation (this feature)

```text
specs/009-application-review/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── contracts/http.md, contracts/cli.md
└── tasks.md
```

### Source Code (repository root)

```text
internal/job/apply.go, apply_test.go        # SetApplyState, transitions (R1); Append sets submitted (R2) in job.go
internal/answers/answers.go, answers_test.go # R5
internal/workspace/events.go                 # Feedback, Kind, type constants (R11)
internal/workspace/cv.go, cv_test.go         # SaveBaseCV: previous, atomic write, event (R10)
cmd/clanker/apply.go, apply_test.go          # apply state (R3, R9 url)
internal/server/
├── diff.go, diff_test.go                    # R4
├── review.go                                # review page, decision POST, cv.html route (R6 to R8)
├── cv.go                                    # CV page and upload (R10)
├── guard.go                                 # /auth next (R9)
├── render.go                                # ApplyState on rows and job page (R12)
├── server.go                                # routes
└── web/
    ├── templates/review.html, cv.html, layout.html, row.html, job.html, jobs.html
    ├── static/js/review.js, review-rules.js, cv.js, main.js
    ├── static/app.css
    └── test/review-rules.test.js
skills/job-apply/SKILL.md                    # R13
docs/design.md, README.md                    # R14
```

**Structure Decision**: extend the existing packages; one new package for the answers format.

## Complexity Tracking

None.
