# Tasks: scan company job boards

**Input**: spec.md and research.md in `/specs/006-board-scan/`

Tests come before the code they cover. Tick each checkbox in the commit that completes it.

- [x] T001 Location text wins over the address (R4), with a test built on the shape of the WunderGraph case (location "EMEA", address in Germany), in internal/ats
- [x] T002 Board ids, board links in `ats.Detect`, and `boards.txt` read and write through the workspace package (R2), with tests
- [ ] T003 Board list readers for the three ATS (R1) with httptest tests: list, missing list is an error, 404 unknown board, case of org names
- [ ] T004 `clanker board add|list|scan` (spec FR-001 to FR-003, R2, R3) with tests, including `--country`, failures, and postings already in the workspace at any status
- [ ] T005 Update skills/job-search/SKILL.md and agents/job-scout.md (R5), and the drift tests
- [ ] T006 Update README.md and docs/design.md
- [ ] T007 Run `make lint test build`
- [ ] T008 (reviewer) Eval case for scanning known boards first; run `make evals`
