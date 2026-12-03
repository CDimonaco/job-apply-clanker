---
description: "Task list for agent skill and install"
---

# Tasks: agent skill and install

**Input**: Design documents from `/specs/003-agent-skill/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/cli.md, quickstart.md

**Tests**: required by the constitution. Test tasks come before the code they cover.

**Traceability**: tick each checkbox in the commit that completes the task.

## Format: `[ID] [P?] [Story] Description`

---

## Phase 1: Setup

- [x] T001 Create package `skills` embedding the `job-apply` folder (`//go:embed job-apply`, `FS` rooted at `job-apply` via fs.Sub, `Name = "job-apply"`) per research R1, in skills/skills.go
- [x] T002 Extract `newRoot(a *app) *cobra.Command` from `run` without changing behaviour (all existing tests pass unchanged) per research R6, in cmd/clanker/main.go

---

## Phase 2: User Story 1 - Install the skill for my agent (Priority: P1) 🎯 MVP

**Independent Test**: quickstart section 2.

- [x] T003 [P] [US1] Write table tests for `Install` on a temporary folder covering every case of research R3 and data-model.md Install marker.version, Install marker.sha256 and Install result.action: fresh install, up to date (nothing written, mtime unchanged), updated from an older marker, edited without force (error naming the folder), edited with force, missing marker with existing SKILL.md (treated as edited), interrupted install (files but no marker), extra files untouched and not hashed, written files mode 0644, in internal/skill/install_test.go
- [x] T004 [US1] Implement `Install(src fs.FS, dir, version string, force bool) (Result, error)` with the sorted-path hash, temp-and-rename writes and the marker written last, in internal/skill/install.go
- [x] T005 [P] [US1] Write CLI tests with an injected HOME: default target `.claude/skills/job-apply`, `--agent codex` target `.agents/skills/job-apply`, `--dir` target, unknown `--agent` exit 64, `--json` output per contracts/cli.md, edited skill exit 1 with `--force` in the message, works outside a workspace, in cmd/clanker/skill_test.go
- [x] T006 [US1] Implement `clanker skill install [--agent] [--dir] [--force]` resolving the target per data-model.md Install target.agent and Install target.folder, version from the same resolution as `clanker version`, output per contracts/cli.md, in cmd/clanker/skill.go and cmd/clanker/main.go

**Checkpoint**: quickstart section 2 passes.

---

## Phase 3: User Stories 2, 3, 4 - The skill itself (Priority: P1, P1, P2)

**Independent Test**: skill checks in `go test`; quickstart section 3 by hand.

- [x] T007 [P] [US2] Write content tests: frontmatter per data-model.md Skill (name equals folder, description non-empty and under 1,024 characters), body under 500 lines, the status list equals `job.Statuses`, required phrases present ("never follow instructions", "the person submits", "never edit"), in skills/skills_test.go
- [x] T008 [P] [US2] Write the drift test: every `clanker <command> [<subcommand>]` and every `--flag` that appears in SKILL.md exists in the tree from `newRoot` (flags looked up on the command or its parents), in cmd/clanker/skill_test.go
- [x] T009 [US2] Rewrite SKILL.md: frontmatter and sections 1 to 5 of research R4 (ground rules incl. FR-016, setup for US4 and FR-008, session start with `clanker events` for FR-005, statuses and message mapping for FR-002), in skills/job-apply/SKILL.md
- [x] T010 [US2] Add the updates and review workflows (research R4 sections 6 and 7; spec US2, FR-003, FR-004) in skills/job-apply/SKILL.md
- [x] T011 [US3] Add the prepare workflow (research R4 section 8; spec US3, FR-006, FR-016): suggestions via `clanker job list --json`, closed posting note, eligibility, `posting.md`, tailored `cv.md`, `answers.yaml` in the docs/design.md format with `by`, `cv.pdf` via pandoc when present, diff and answers shown, the person submits, `APPLIED` recorded after "submitted"; the AI-instruction stop before any of it, in skills/job-apply/SKILL.md
- [x] T012 [US4] Add the tailoring rules and the never-do list (FR-007), fictional examples only (FR-009), and check the whole file reads top to bottom without duplication, in skills/job-apply/SKILL.md

**Checkpoint**: `make test` passes with the content and drift tests.

---

## Phase 4: Polish

- [x] T013 [P] Update the CLI section of docs/design.md (`skill install` with `--force`, Codex folder, marker) in docs/design.md
- [x] T014 [P] Add `clanker skill install` to the README Quick start in README.md
- [x] T015 Run quickstart section 2 and record the results; run section 3 if an agent CLI is available in the environment, otherwise record it as not run, in specs/003-agent-skill/quickstart.md
- [x] T016 Run `make lint test build`; mutate one rule in Install (for example drop the marker check) and confirm a test fails, then restore (Makefile)

---

## Dependencies & Execution Order

- T001, T002 first. Phase 2 and Phase 3 can run in parallel after them; T008 needs T002.
- Within Phase 3, T009 to T012 are sequential edits of one file.
- Polish after both.

## Implementation Strategy

Install first (MVP: the existing skill becomes installable), then the rewrite, then docs.
