# Tasks: fetch postings from the ATS

**Input**: spec.md, plan.md, research.md, contracts/cli.md in `/specs/004-job-fetch/`

Tests come before the code they cover. Tick each checkbox in the commit that completes it.

## Phase 1: Foundational

- [x] T001 [P] Move the location names to internal/place with every ISO 3166 country and the aliases of R5, add `Parse` with table tests; the importer uses the table and its golden files do not change
- [x] T002 [P] Move `detectATS` to internal/ats/detect.go as `Detect`, returning the org too; the importer uses it
- [x] T003 [P] Move the range parser to internal/job/comp.go as `ParseComp`
- [x] T004 Add `agent_trap` to the job format (R7) with validation and golden files in internal/job
- [x] T005 Add `job.SetDescription` with tests: other headings byte-identical, `## ` inside a code fence, missing next heading, in internal/job/body.go
- [x] T006 Add `UpdateJobBody` and make `UpdateJobEmit` share its code, in internal/workspace/workspace.go

## Phase 2: User Story 1 - Fetch (P1)

- [ ] T007 [P] [US1] HTML to markdown per R3 with table tests, including hostile input (`## `, `---`, `javascript:` links, unclosed tags), in internal/posting/markdown.go
- [ ] T008 [US1] ATS client per R1 and R2 with httptest tests for each ATS: posting, closed, unknown board, 429, 5xx, timeout, oversized body, redirect refused, invalid org or ref never requested, board fetched once per run, in internal/ats
- [ ] T009 [US1] `clanker job fetch` per contracts/cli.md with tests for every scenario of US1 and every edge case of the spec, in cmd/clanker/job_fetch.go

## Phase 3: User Story 2 - AI traps (P1)

- [ ] T010 [US2] Trap detection per R4 with tests: each pattern, text in comments and attributes, product text about AI that must not match, limits, in internal/posting/trap.go; wire it into fetch
- [ ] T011 [US2] `closed` and `agent_trap` in `job list`, in cmd/clanker/job.go

## Phase 4: User Story 3 - Add (P2)

- [ ] T012 [US3] `clanker job add` per contracts/cli.md and R8 with tests, in cmd/clanker/job_add.go

## Phase 5: Polish

- [ ] T013 [P] Update skills/job-apply/SKILL.md: run `clanker job fetch <id>` before preparing, stop on `agent_trap`, keep the browser and raw HTML check for unsupported sites and for forms
- [ ] T014 [P] Update docs/design.md and README.md
- [ ] T015 Run `make lint test build`
