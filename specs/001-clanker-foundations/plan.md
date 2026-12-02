# Implementation Plan: clanker foundations

**Branch**: `001-clanker-foundations` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/001-clanker-foundations/spec.md`

## Summary

Build the `clanker` Go binary with the workspace commands (`init`, `import`, `validate`,
`job list|show|status|note`, `version`) over plain job files written atomically under a file
lock, plus the project tooling: Makefile used by CI on Linux and macOS, goreleaser release with
a Homebrew cask, and `go install` support. Details in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.26, `CGO_ENABLED=0`

**Primary Dependencies**: cobra, go.yaml.in/yaml/v3 (fsnotify and goldmark not needed yet)

**Storage**: plain files in the workspace (markdown with YAML frontmatter)

**Testing**: `go test -race`, table tests, golden files under `testdata/`

**Target Platform**: macOS and Linux, amd64 and arm64

**Project Type**: CLI

**Performance Goals**: import of ~200 rows under 5 s (SC-001); every other command interactive

**Constraints**: no cgo, no network, no generation step, stdlib first (constitution V)

**Scale/Scope**: hundreds of job files per workspace, one person, a few concurrent processes

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Check | Result |
|-----------|-------|--------|
| I. Person approves every submission | No submit path exists in this feature | Pass |
| II. Deterministic binary | No LLM, no network; clock injected so output is reproducible; `--json` everywhere the agent reads; exit codes documented ([contracts/cli.md](contracts/cli.md)) | Pass |
| III. Plain files | Files only; validator and golden files change together; history append-only; all writes through `internal/workspace` with flock and temp+rename; body copied verbatim | Pass |
| IV. Local-only | No server in this feature; ids validated before file access (FR-023) | Pass |
| V. Simplicity | Two dependencies from the approved list; one config struct built in `cmd/clanker`; slog only; no interfaces with one implementation | Pass |
| Technical Constraints | Go, macOS and Linux, `go install` works (no cgo, nothing generated); `docs/design.md` updated for `locations_raw` | Pass |
| Development Workflow | Makefile `lint`/`test`/`build`, CI calls them on both OSes | Pass |
| Distribution | goreleaser on tags, cask in `cdimonaco/homebrew-tap`, `version` from ldflags or build info | Pass, see note |

Note on Distribution: the constitution says "Homebrew formula". goreleaser 2.16 deprecates
`brews` (formula) in favour of `homebrew_casks` (R14). The plan uses a cask; the install command
for the person is the same. If the maintainer wants the constitution's wording to match, that is
a PATCH amendment.

Post-design re-check (after data model and contracts): no change, all pass.

## Project Structure

### Documentation (this feature)

```text
specs/001-clanker-foundations/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── cli.md
│   └── job-file.md
└── tasks.md             # /speckit-tasks
```

### Source Code (repository root)

```text
cmd/clanker/
├── main.go              # composition root: config, clock, root command, exit codes, version vars
├── config.go            # Config struct, workspace resolution and validation
├── init.go              # one file per command (init, import, validate, job, version)
├── import.go
├── validate.go
├── job.go
└── version.go

internal/
├── workspace/           # layout, Init, Lock, WriteFileAtomic, UpdateJob/ReadJob/ListJobs
├── job/                 # Job/Comp/HistoryEntry types, Parse/Encode, Validate, Slug
│   └── testdata/        # golden job files
└── importer/            # tracker table parser, location/range/ats mapping
    └── testdata/        # sample tracker and expected job files

.github/workflows/
├── ci.yml               # matrix ubuntu/macos: make lint test build
└── release.yml          # on v* tags: goreleaser

Makefile
.golangci.yml
.goreleaser.yaml
go.mod
README.md                # install (go install, brew), quickstart
```

**Structure Decision**: single Go module. Packages are the subset of `docs/design.md`'s list that
this feature needs (`workspace`, `job`, `importer`); the rest (`events`, `server`, `cv`, `ats`,
`skill`) arrive with their features. Commands live in `cmd/clanker` as the composition root.

Dependency direction: `cmd/clanker` uses `workspace`, `job`, `importer`; `workspace` uses `job`;
`importer` uses `job`. `job` depends on nothing internal.

## Points for tasks and review

- SC-002 (95% of rows without warning) cannot be met with the current tracker: 41 of 203
  rows have truncated (`e altri N`) or missing (`regione non specificata`) location text (R10).
  Proposal: reword SC-002 to "every row with complete location text maps without warning".
  Needs the maintainer's ok before `/speckit-tasks`.
- `docs/design.md` gets `locations_raw` and the cask wording in the same change as the code.
- Verify at implementation: golangci-lint action install-only input (R13), cask install on
  Linux Homebrew (R14).

## Complexity Tracking

No violations.
