# Tasks: application review in the browser

**Input**: spec.md, plan.md, research.md (R1 to R14), data-model.md, contracts/http.md and contracts/cli.md in `/specs/009-application-review/`

Tests come before the code they cover. Tick each checkbox in the commit that completes it. Fixtures use fictional companies and people only. A deviation from research goes in its "Deviations" section with the reason.

## Phase 1: Foundational

- [x] T001 [P] Application state (research R1, R2; data-model "Job apply block"): add `manual` to `ApplyStates` in internal/job/job.go; `SetApplyState` in new internal/job/apply.go; `Append` sets `submitted` on APPLIED. Table test in internal/job/apply_test.go covering every cell of the R1 table, `requested_at` set only on the first drafting, feedback set and cleared, manual reason required; tests in internal/job/job_test.go for APPLIED with no apply block, with ready, approved and manual
- [x] T002 [P] Package internal/answers (research R5; data-model "Answer"): `Parse`, `Encode`, `Version`, `Problem`; tests: round trip keeps order, a boolean `true` normalized to "Yes", null to "", unknown key refused, each `Problem` message (required empty string, required empty list, choice outside options, list for a choice, multichoice element outside options, file never), `Version` changes with any byte
- [x] T003 [P] Events (research R11): `Feedback` and `Kind` fields and the three type constants in internal/workspace/events.go; a test that the new fields round-trip through `ReadEvents` and are omitted when empty
- [x] T004 [P] `Workspace.SaveBaseCV(kind string, data []byte, now time.Time) (Event, error)` in new internal/workspace/cv.go (research R10, storage part): lock, move the previous `cv/base.<kind>` to `cv/previous/base-<YYYYMMDD-HHMMSS>.<kind>` with `-2`, `-3` on collision, atomic write, append `cv.base_updated` with kind. Tests in internal/workspace/cv_test.go: first upload, replacement keeps the old bytes in previous, two uploads in the same second, the other kinds untouched, unknown kind refused
- [x] T005 [P] Line diff (research R4) in internal/server/diff.go with tests in internal/server/diff_test.go: identical, added, removed, changed lines, CRLF and trailing spaces ignored, empty base

## Phase 2: User Story 2 agent side - `apply state` (P1)

- [x] T006 [US2] CLI tests first in cmd/clanker/apply_test.go (contracts/cli.md): each allowed transition, refused transition exit 1 with the R1 message, `ready` without or with an unparseable answers.yaml exit 1, `agent_trap` job refused except manual, usage errors exit 2 (unknown state, approved, manual without reason, reason with ready), JSON with empty `review_url`, JSON with the URL when a fake live server info file exists (use the current process PID); `job status APPLIED` sets `submitted`
- [x] T007 [US2] `clanker apply state` in new cmd/clanker/apply.go (research R3, R9 URL part), registered in cmd/clanker/main.go

## Phase 3: User Story 1 - Review page (P1)

- [x] T008 [US1] Server tests first in new internal/server/review_test.go: review page for a ready fictional application shows the diff rows, an iframe with `sandbox` and the cv.html route, every question with its source and kind-specific inputs, the empty required question flagged, the list-for-a-choice warning; not-ready states and no application folder show the R7 texts and no decision bar; unparseable answers.yaml shows the error and no form; `GET /jobs/{id}/review/cv.html` returns the file with the R8 CSP, 404 for missing, a symlink, a folder, and a file over 2 MiB; values with `<script>` are escaped; the routes refuse without a session
- [x] T009 [US1] `/auth` `next` (research R9) in internal/server/guard.go, with tests in internal/server/guard_test.go: valid review path redirects there, `https://example.com`, `//example.com`, `/jobs/../x/review`, `/jobs/BAD ID/review` and `/` all redirect to `/`, a wrong token still 401
- [x] T010 [US1] Review page: routes in internal/server/server.go, handlers in new internal/server/review.go, template internal/server/web/templates/review.html, layout switch, CSS (research R7, R8)

## Phase 4: User Story 2 - Decisions (P1)

- [x] T011 [P] [US2] Pure module internal/server/web/static/js/review-rules.js with tests in internal/server/web/test/review-rules.test.js: same rules as R5 `Problem` on the values collected from the form, missing count, feedback check (trim, 1 to 2000 characters)
- [x] T012 [US2] Server tests first in internal/server/review_test.go for `POST /jobs/{id}/review` (contracts/http.md): approve writes only changed answers with `by: person`, sets approved, one `apply.approved` event; changes writes the answers, sets changes_requested with feedback, one event with feedback; refusals with nothing written and no event: not ready, version mismatch, unknown question id, approval problems (message lists ids), empty and 2001-character feedback, body over 256 KiB, missing answers.yaml; file question values ignored; Origin check enforced
- [x] T013 [US2] Decision handler in internal/server/review.go (research R6) and DOM module internal/server/web/static/js/review.js (R7: Approve and Request changes enabling, POST, errors keep the form, reload on success, reload notice on an SSE patch for this job); main.js picks it up on the review page

## Phase 5: User Story 3 - Base CV upload (P2)

- [x] T014 [US3] Server tests first in new internal/server/cv_test.go: `GET /cv` lists base files with dates, shows base.md escaped, warns when base.md is missing or older than docx or pdf; `POST /cv` with a .md, a fictional .docx (zip with word/document.xml built in the test) and a .pdf succeeds with 303 and the event; refusals with nothing written: no file, `.txt`, `.md` with invalid UTF-8 or NUL, `.docx` that is not a zip or lacks word/document.xml, `.pdf` without the signature, over 10 MiB (413); Origin check enforced; the uploaded file name never reaches the path (a name like `../../x.md` still writes cv/base.md)
- [x] T015 [US3] CV page and upload in new internal/server/cv.go, template internal/server/web/templates/cv.html, drag and drop in internal/server/web/static/js/cv.js, "CV" links in jobs.html and job.html (research R10)

## Phase 6: User Story 4 - Application state in the list (P2)

- [x] T016 [US4] Tests first in internal/server/handlers_test.go: rows and the job page show each R12 label, ready links to the review page, submitted shows none, `data-apply` set; a patch after `apply state ready` carries the label
- [x] T017 [US4] `ApplyState` on `rowView` and the job page (internal/server/render.go, row.html, job.html, app.css) per research R12

## Phase 7: Skill and docs

- [x] T018 Skill skills/job-apply/SKILL.md per research R13; the drift test in cmd/clanker/skill_test.go passes with `apply state` in the commands table
- [x] T019 [P] docs/design.md and README.md per research R14
- [ ] T020 Run `make lint test build`
- [ ] T021 (reviewer) Quickstart checks 1 to 10 in a throwaway workspace; mutation checks on the R1 table, the R2 submitted rule, the version check, the approval problems, the `next` filter, the CV content checks and the previous-file move; result in research.md

## Dependencies

T001 to T005 are independent. US2 agent side (T006, T007) needs T001 and T002. US1 (T008 to T010) needs T002 and T005. Decisions (T011 to T013) need US1, T001, T003. US3 needs T004. US4 needs T001. Skill and docs last.

## Implementation strategy

Phases 1 to 4 make the review loop work end to end; push after each phase once `make lint test` passes. US3 and US4 follow.
