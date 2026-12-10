# Implementation Plan: start an application from the UI

**Branch**: `010-apply-from-ui` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

## Summary

An Apply button (list rows and job page) moves a job's application to `requested` with an optional note and an `apply.requested` event, accepting a SUGGESTED job on the way; a request can be withdrawn until the agent claims it. The job-apply skill gains a listening mode: the agent drains the queue (`clanker apply list --state requested`), then loops on `clanker events --wait`. `events --wait` refuses a second concurrent waiter and leaves a listener record that the UI turns into an "agent listening" line, pushed over SSE. Details in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.26; browser ES modules; Node 25 dev only

**Primary Dependencies**: none new

**Storage**: job `apply` block (`note` added, `requested` reachable), `.clanker/listener.json`, events

**Testing**: `go test -race` (transition tables, eligibility, endpoints, listener refusal and record, apply list), `node --test` where logic is pure; a real-browser QA pass before done (009 lesson)

**Target Platform**: macOS and Linux; desktop browsers

**Project Type**: CLI with embedded local web UI

**Performance Goals**: request to idle listening agent within 2 s; listener line updated within 5 s

**Constraints**: binary starts no agent and does no AI; writes under the workspace lock; no new dependency

## Constitution Check

| Principle | Check | Result |
|-----------|-------|--------|
| I. Person approves submissions | Apply only asks for a preparation; review and submission unchanged | Pass |
| II. Deterministic binary | No agent started by clanker; listener record is plain state | Pass |
| III. Plain files | Request, withdraw and acceptance in one job write with one event under the lock; listener file atomic under the lock | Pass |
| IV. Local-only | New POST routes under session and Origin guards; ids validated; note bounded and escaped | Pass |
| V. Simplicity | One state reused, one CLI subcommand, one record file; eligibility in one function shared by template and server | Pass |

## Project Structure

```text
internal/job/apply.go, job.go                 # R1, R2: RequestApply, WithdrawApply, CanRequestApply, none target, Apply.Note
internal/workspace/listener.go                 # R6: ClaimListener, ReleaseListener, ReadListener
cmd/clanker/events.go                          # R6: --wait claims and releases
cmd/clanker/apply.go                           # R5 apply list; none target
internal/server/apply.go                       # R3 endpoints
internal/server/live.go                        # R7 listener ticker and SSE event
internal/server/render.go, review.go           # R1 requested no longer hidden; R4 view fields; R7 line
internal/server/web/templates/row.html, job.html, jobs.html, layout.html, apply_dialog.html
internal/server/web/static/js/apply.js, live.js, main.js, app.css
skills/job-apply/SKILL.md                      # R8
docs/design.md, README.md                      # R9
```

## Complexity Tracking

None.
