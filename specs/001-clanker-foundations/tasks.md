---
description: "Task list for clanker foundations"
---

# Tasks: clanker foundations

**Input**: Design documents from `/specs/001-clanker-foundations/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/cli.md, contracts/job-file.md, quickstart.md

**Tests**: required by the constitution (Development Workflow): table tests per package, golden
files for the job format and the importer, `go test -race`. Test tasks come before the code
they cover.

**Traceability**: tick each checkbox in the commit that completes the task (constitution 1.2.0).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on unfinished tasks)
- **[Story]**: US1 to US4 from spec.md

---

## Phase 1: Setup

**Purpose**: module, tooling and CI skeleton (research R1, R13)

- [x] T001 Create `go.mod` (module `github.com/cdimonaco/job-apply-clanker`, `go 1.26`) and add cobra and go.yaml.in/yaml/v3 in go.mod
- [x] T002 [P] Create Makefile with targets `lint` (golangci-lint run), `fmt`, `test` (`go test -race ./...`), `build` (`CGO_ENABLED=0 go build -o bin/clanker ./cmd/clanker`), `snapshot` (`goreleaser release --snapshot --clean`) in Makefile; Go only, Node targets come with the UI feature (plan.md)
- [x] T003 [P] Create golangci-lint v2 config with default linters plus gofmt and goimports formatters in .golangci.yml
- [x] T004 [P] Create CI workflow on push and pull_request, matrix ubuntu-latest and macos-latest, setup-go from go.mod, golangci-lint action in install-only mode pinned to v2.15.0 (verify the input name), then `make lint test build` in .github/workflows/ci.yml
- [x] T005 [P] Add `bin/` and `dist/` to .gitignore

---

## Phase 2: Foundational

**Purpose**: job types, encoding, workspace and CLI root that every story uses

**⚠️ CRITICAL**: no user story work starts before this phase is done

- [x] T006 [P] Write golden tests for parse and encode round trip (canonical file stays byte-identical, hand-formatted file normalizes, unknown key rejected, body copied verbatim) with fixtures in internal/job/job_test.go and internal/job/testdata/
- [x] T007 Define `Job`, `Comp`, `HistoryEntry`, `Apply` and the enum constants per data-model.md (Job.id, Job.company, Job.title, Job.url, Job.ats, Job.ats_ref, Job.source, Job.locations, Job.locations_raw, Job.remote, Job.italy, Job.comp, Job.status, Job.apply, Job.history, Job.first_seen, Job.last_seen, Job.closed; Comp.min, Comp.max, Comp.currency, Comp.period, Comp.raw; HistoryEntry.at, HistoryEntry.status, HistoryEntry.note) with field order as in contracts/job-file.md, `locations_raw` omitempty, in internal/job/job.go
- [x] T008 Implement `Parse([]byte) (Job, body string, error)` (split on `---` lines, strict decode with KnownFields) and `Encode(Job, body) []byte` with flow-style `MarshalYAML` for `HistoryEntry` and `Comp` (research R4) in internal/job/codec.go
- [x] T009 [P] Write table tests for slug and id rules (accents, `&`, `/`, parentheses, repeated dashes, collision suffixes) in internal/job/slug_test.go
- [x] T010 [P] Implement `Slug(s)` with the accent table and `ponytail:` comment (research R8), `ID(company, title)`, and `ValidID` for data-model.md Job.id in internal/job/slug.go
- [x] T011 [P] Write tests for atomic write (target never partial, mode 0644, temp file cleaned on error) and lock (100 goroutines each appending a history entry through `UpdateJob` leave 100 entries, SC-004) in internal/workspace/workspace_test.go
- [x] T012 Implement `Open(dir)` (fails when `.clanker/` is missing, FR-001), `Lock()` with `syscall.Flock` on `.clanker/lock` (R2), `WriteFileAtomic` (R3), `ReadJob`, `ListJobs`, `CreateJob` (fails if the file exists) and `UpdateJob(id, func(*job.Job) error)` under the lock, all validating ids first (FR-023) in internal/workspace/workspace.go
- [x] T013 Implement `Config` (workspace from `--workspace`, then `CLANKER_WORKSPACE`, then cwd, made absolute; `JSON` flag) with validation in cmd/clanker/config.go
- [x] T014 Implement the composition root: root command with persistent `--workspace` and `--json`, injected clock `func() time.Time`, slog handler on stderr, output helper that prints one JSON document or human text, error mapping to exit 1 and usage errors to 64 (contracts/cli.md) in cmd/clanker/main.go
- [x] T015 [P] Write a test running the root command with an unknown flag (exit 64) and on a non-workspace folder (exit 1, message suggests `clanker init`) in cmd/clanker/main_test.go

**Checkpoint**: job files round-trip, workspace writes are atomic and locked, CLI skeleton runs.

---

## Phase 3: User Story 1 - Move the tracker into a workspace (Priority: P1) 🎯 MVP

**Goal**: `clanker init` and `clanker import` turn the tracker into valid job files.

**Independent Test**: quickstart.md section 2 on a copy of the real tracker.

### Tests for User Story 1

- [x] T016 [P] [US1] Write tests for `Init` (creates layout, second run touches no existing file, profile.md content unchanged) in internal/workspace/init_test.go
- [x] T017 [P] [US1] Write table tests for the tracker table parser (finds the table by header, malformed row reports the line, missing column) in internal/importer/table_test.go
- [x] T018 [P] [US1] Write table tests for location mapping (countries, `UK`/`England` to GB, cities, Europe/EMEA/Global/Remote, ` or `/` and ` separators, `e altri N` and unknown tokens warn, IT column `sì` adds IT) in internal/importer/locations_test.go
- [x] T019 [P] [US1] Write table tests for range parsing (two amounts with `–`, `K` multiplier, single amount as min and max, mixed currencies, empty, text) in internal/importer/comp_test.go
- [x] T020 [P] [US1] Write table tests for ats detection from links (ashby, greenhouse both hosts, lever, workday, elmwood as other) and STATUS/Note mapping to status and history in internal/importer/row_test.go
- [x] T021 [P] [US1] Create a sample tracker of about 15 rows covering every case above plus duplicate company/title, and golden job files for it, then a golden test that imports it into a temp workspace and compares every file in internal/importer/importer_test.go and internal/importer/testdata/

### Implementation for User Story 1

- [x] T022 [US1] Implement `Init(dir)` creating profile.md (fields of FR-008), cv/, jobs/, applications/, .clanker/ without overwriting, returning the created paths, in internal/workspace/init.go
- [x] T023 [US1] Implement `init` command (works without an existing workspace, output per contracts/cli.md) in cmd/clanker/init.go
- [x] T024 [P] [US1] Implement the markdown table parser for the nine-column header (research R9, FR-009, FR-016) in internal/importer/table.go
- [x] T025 [P] [US1] Implement location mapping into data-model.md Job.locations and Job.locations_raw (verbatim Dove text) and Job.italy with the IT column rule (FR-012, FR-013, research R10) in internal/importer/locations.go
- [x] T026 [P] [US1] Implement range parsing into data-model.md Comp.min, Comp.max, Comp.currency, Comp.period (always `year`) and Comp.raw (FR-011, research R11) in internal/importer/comp.go
- [x] T027 [US1] Implement row mapping: Job.id with collision suffixes, Job.source, Job.ats and Job.ats_ref per the host table in data-model.md, Job.remote `remote`, Job.status and Job.history per FR-014 (first entry "imported from tracker", note segments with their dates), Job.first_seen and Job.last_seen as today, Job.closed false, Job.apply null, body `## Description` in internal/importer/row.go
- [x] T028 [US1] Implement `Import(ws, path, now)` returning created, skipped and warnings: parse everything first, stop with no writes on table errors, encode each job (T038 adds validation), `CreateJob` for new ids, skip existing (FR-015) in internal/importer/importer.go
- [x] T029 [US1] Implement `import` command with report output per contracts/cli.md in cmd/clanker/import.go
- [x] T030 [US1] Add `locations_raw` to the job file format section of docs/design.md

**Checkpoint**: quickstart.md section 2 passes on the real tracker.

---

## Phase 4: User Story 2 - Agent reads and updates jobs (Priority: P1)

**Goal**: `job list|show|status|note` with filters, JSON output and append-only history.

**Independent Test**: quickstart.md section 3.

### Tests for User Story 2

- [x] T031 [P] [US2] Write command tests against a temp workspace seeded from internal/job/testdata: list filters combined with AND and sorted (FR-019), `--company` case-insensitive, empty workspace gives `[]`, show prints frontmatter and body, status appends one entry and keeps earlier lines byte-identical, no-op status exits 1 pointing to `job note`, note keeps status, unknown or invalid id exits 1, in cmd/clanker/job_test.go

### Implementation for User Story 2

- [x] T032 [US2] Implement `job list` with `--status` (values of data-model.md Job.status), `--italy`, `--company`, JSON array and aligned human table per contracts/cli.md in cmd/clanker/job.go
- [x] T033 [US2] Implement `job show` (JSON with all fields plus `body`; human output is the file) in cmd/clanker/job.go
- [x] T034 [US2] Implement `job status <id> <STATUS> [--note]` via `UpdateJob`, appending a data-model.md HistoryEntry (HistoryEntry.at today, HistoryEntry.status new status, HistoryEntry.note) and refusing the same status (FR-021) in cmd/clanker/job.go
- [x] T035 [US2] Implement `job note <id> <text>` via `UpdateJob`, appending a HistoryEntry with the current status (FR-022) in cmd/clanker/job.go

**Checkpoint**: quickstart.md section 3 passes.

---

## Phase 5: User Story 3 - Validate the workspace (Priority: P2)

**Goal**: `clanker validate` reports every contract problem with file and field.

**Independent Test**: quickstart.md section 4.

### Tests for User Story 3

- [x] T036 [P] [US3] Write table tests with one invalid fixture per rule (every constrained field of data-model.md Job, Comp and HistoryEntry, id not equal to file name, missing `## Description`, last history status different from Job.status, dates out of order, unknown key) checking that all problems are reported; cases mutate the canonical fixture in code instead of one file each, in internal/job/validate_test.go

### Implementation for User Story 3

- [x] T037 [US3] Implement `Validate(fileName, Job, body) []Problem` covering data-model.md Job.id (format and equal to file name), Job.company, Job.title, Job.url, Job.ats, Job.ats_ref, Job.source, Job.locations, Job.locations_raw, Job.remote, Job.italy, Job.comp, Job.status, Job.apply, Job.history, Job.first_seen, Job.last_seen, Job.closed, Comp.min, Comp.max, Comp.currency, Comp.period, Comp.raw, HistoryEntry.at, HistoryEntry.status, HistoryEntry.note, the body heading, and the last-entry status rule (FR-017) in internal/job/validate.go
- [x] T038 [US3] Make `importer.Import` call `job.Validate` before writing each job in internal/importer/importer.go
- [x] T039 [US3] Implement `validate` command over all files in jobs/, parse errors reported as problems, exit 1 when any (FR-018), output per contracts/cli.md in cmd/clanker/validate.go

**Checkpoint**: quickstart.md section 4 passes; the import golden test still passes with validation on.

---

## Phase 6: User Story 4 - Install and release clanker (Priority: P2)

**Goal**: `clanker version`, `go install`, goreleaser with Homebrew cask, release workflow.

**Independent Test**: quickstart.md sections 1 and 6.

### Tests for User Story 4

- [x] T040 [P] [US4] Write tests for version resolution: ldflags values win, fallback to build info, missing values become `unknown`, never empty, in cmd/clanker/version_test.go

### Implementation for User Story 4

- [x] T041 [US4] Implement `version` with `version`, `commit`, `date` vars and the `debug.ReadBuildInfo` fallback (research R12, FR-024) in cmd/clanker/version.go
- [x] T042 [P] [US4] Create goreleaser v2 config: builds for darwin and linux on amd64 and arm64 with `CGO_ENABLED=0` and ldflags for version, commit, date; archives; checksums; changelog from conventional commits; `homebrew_casks` for `cdimonaco/homebrew-tap` with `HOMEBREW_TAP_TOKEN` and a post-install hook removing the macOS quarantine attribute (research R14); must pass `goreleaser check` with no deprecation, in .goreleaser.yaml
- [x] T043 [P] [US4] Create the release workflow on `v*` tags running goreleaser with `GITHUB_TOKEN` and `HOMEBREW_TAP_TOKEN` in .github/workflows/release.yml
- [x] T044 [US4] Check whether Homebrew casks install on Linux; record the result in research.md R14 and, if unsupported, say so in the README install section in specs/001-clanker-foundations/research.md

**Checkpoint**: `make snapshot` produces four archives, checksums and the cask.

---

## Phase 7: Polish & Cross-Cutting Concerns

- [ ] T045 [P] Write README with install (`go install`, `brew install cdimonaco/tap/clanker`), the init/import/list flow and exit codes in README.md
- [ ] T046 Update docs/design.md for the cask wording and the exit code 64 for usage errors in docs/design.md
- [ ] T047 Run every section of quickstart.md on the real tracker and record timings for SC-001 in specs/001-clanker-foundations/quickstart.md
- [ ] T048 Run `make lint test build` and `goreleaser check`; all clean before the push to main (Makefile)

---

## Dependencies & Execution Order

### Phase Dependencies

- Setup (Phase 1): none.
- Foundational (Phase 2): after Setup; blocks every story. T007 before T008; T012 needs T008 and T010; T014 needs T013.
- US1 (Phase 3): after Foundational.
- US2 (Phase 4): after Foundational; its tests seed from internal/job/testdata, so it does not need US1.
- US3 (Phase 5): after Foundational; T038 touches the importer, so it follows T028.
- US4 (Phase 6): after Setup and T014; independent of US1 to US3.
- Polish (Phase 7): after all stories.

### Within Each Story

Tests first and failing, then pure functions, then the command that wires them.

### Parallel Opportunities

- Phase 1: T002 to T005 together after T001.
- Phase 2: T006, T009, T011 (tests) together; T010 alongside T007/T008.
- US1: T016 to T021 together; then T024, T025, T026 together.
- US4 can run in parallel with US1 to US3 (different files).

---

## Parallel Example: User Story 1

```bash
Task: "Write table tests for the tracker table parser in internal/importer/table_test.go"
Task: "Write table tests for location mapping in internal/importer/locations_test.go"
Task: "Write table tests for range parsing in internal/importer/comp_test.go"
Task: "Write table tests for ats detection and STATUS/Note mapping in internal/importer/row_test.go"

Task: "Implement the markdown table parser in internal/importer/table.go"
Task: "Implement location mapping in internal/importer/locations.go"
Task: "Implement range parsing in internal/importer/comp.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 only)

1. Phase 1 and Phase 2.
2. Phase 3: init and import.
3. Stop and validate with quickstart.md section 2 on the real tracker.

### Incremental Delivery

1. Setup + Foundational, commit and push.
2. US1 (MVP): the tracker becomes a workspace.
3. US2: the agent can stop editing the table by hand.
4. US3: hand edits are checked.
5. US4: first release possible (the tag itself needs the maintainer's ok).
