# Tasks: agentic job search

**Input**: spec.md, plan.md, research.md, contracts/cli.md in `/specs/005-agentic-search/`

Tests come before the code they cover. Tick each checkbox in the commit that completes it.

## Phase 1: Any trade, any country

- [x] T001 Remove the `italy` field and `--italy`, add `--country` (R4), regenerate golden files and review the diff, in internal/job, internal/importer, cmd/clanker
- [x] T002 Add `SUGGESTED` and `DISCARDED` (R2): job list, web page and live patch hide discarded jobs, in internal/job, internal/server, cmd/clanker
- [x] T003 Make the `profile.md` template fit any trade (licences and certificates, languages, driving licence, portfolio), in internal/workspace/init.go

## Phase 2: Saving what the agent finds

- [x] T004 `clanker job add --from` per contracts/cli.md and R3, with tests for every rule, hostile text included (`## ` and `---` lines, control characters, huge input, unknown fields), in cmd/clanker and internal

## Phase 3: Skill, presets, agent

- [x] T005 `embed.go`, `.claude-plugin/plugin.json`, and `clanker skill install` for two skills and the agent (R6), with tests
- [x] T006 skills/job-search/SKILL.md (US1 to US3, FR-001 to FR-005, FR-009, FR-010, R1, R5), under 250 lines
- [x] T007 The seven bundled presets (R5), each under 60 lines
- [x] T008 agents/job-scout.md (R1), under 40 lines
- [x] T009 Update skills/job-apply/SKILL.md for any trade, `--country`, the new statuses, and hand over to job-search for finding jobs
- [x] T010 Extend the skill content and drift tests to both skills, the agent and the presets

## Phase 4: Polish

- [x] T011 Update README.md and docs/design.md
- [x] T012 Run `make lint test build`

## Phase 5: Evals (done by the reviewer)

- [ ] T013 `make evals` and the cases of FR-012, in evals/
- [ ] T014 Run them, fix the skills until they pass, record the results in specs/005-agentic-search/evals.md
