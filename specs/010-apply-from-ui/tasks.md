# Tasks: start an application from the UI

**Input**: spec.md, plan.md, research.md (R1 to R9), contracts.md in `/specs/010-apply-from-ui/`

Tests come before the code they cover. Tick each checkbox in the commit that completes it. Fictional fixtures only.

## Phase 1: Foundational

- [x] T001 [P] States (R1, R2) in internal/job/apply.go and job.go: `Apply.Note`, `RequestApply`, `WithdrawApply`, `CanRequestApply`, target `none` in `SetApplyState`, `requested` no longer read as none. Table tests in internal/job/apply_test.go for every new move and refusal, each eligibility reason, `requested_at` kept on drafting
- [x] T002 [P] Listener record (R6) in new internal/workspace/listener.go with tests: claim on empty, claim over a dead pid, refusal over a live other pid (use the test process's parent or a started `sleep` process), release only of its own record, `ended_at` set on release, read of a missing or broken file
- [x] T003 [US2] `events --wait` claims and releases (R6) in cmd/clanker/events.go; tests in cmd/clanker/events_test.go: a second waiter exits 1 with the contract message while a first one waits, the record has `ended_at` after a timeout and after an event, `--peek --wait` also claims, plain `events` does not touch the record
- [x] T004 [US2] `clanker apply list` and the `none` target (R5, contracts.md) in cmd/clanker/apply.go with tests: order by `requested_at` then id, empty `requested_at` last, `--state` filter, unknown state exit 64, empty list prints `[]`

## Phase 2: User Story 1 - Apply request (P1)

- [x] T005 [US1] Server tests first in new internal/server/apply_test.go: request on NOT_APPLIED writes requested, note, `requested_at` and one `apply.requested` event with the note; on SUGGESTED also status NOT_APPLIED with the history note, still one event; 409 with the reason for each ineligible case (status, closed, agent_trap, any state) with nothing written; second request 409; note over 500 characters 400; withdraw from requested clears the block and records `apply.withdrawn`; withdraw otherwise 409; Origin check enforced; rows render the Apply button enabled or disabled with the reason as `title`, Withdraw for requested, label "waiting for the agent"
- [ ] T006 [US1] Endpoints in new internal/server/apply.go, routes in server.go, view fields in render.go, buttons in row.html and job.html, `applyState` in review.go no longer hides requested (R1, R3, R4)
- [ ] T007 [US1] Dialog template internal/server/web/templates/apply_dialog.html in layout.html, internal/server/web/static/js/apply.js wired from main.js on the list and the job page, CSS (R4); the dialog form prevents native submit; any checkbox or radio added follows the sibling-label markup

## Phase 3: User Story 3 - Listener sign (P2)

- [ ] T008 [US3] Tests first: `listenerState` for listening, between (ended 1 minute ago), none (ended 3 minutes ago, dead pid without `ended_at`, missing file); the page renders the line with the right text and the "preparing" suffix for a drafting job; a test with a short ticker that the stream sends `event: listener` once when the state changes and not again while it stays
- [ ] T009 [US3] `listenerState` and the ticker in internal/server/live.go, `#listener` line in jobs.html and job.html, live.js handler, the warning in the apply dialog when nobody listens (R7)

## Phase 4: User Story 2 - Skill (P1)

- [ ] T010 [US2] skills/job-apply/SKILL.md per R8; the drift test passes with `apply list` and `apply state ... none`

## Phase 5: Polish

- [ ] T011 [P] docs/design.md and README.md per R9
- [ ] T012 Run `make lint test build`
- [ ] T013 (reviewer) mutation checks on R1, R2, R6; real-browser QA pass of the Apply dialog, withdraw, labels, listener line live changes, SUGGESTED acceptance; results in research.md
