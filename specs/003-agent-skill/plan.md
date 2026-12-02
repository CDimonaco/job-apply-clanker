# Implementation Plan: agent skill and install

**Branch**: `003-agent-skill` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/003-agent-skill/spec.md`

## Summary

Rewrite `skills/job-apply/SKILL.md` for the workspace and the `clanker` CLI (updates, review,
prepare-then-the-person-submits, setup, events at session start, never follow instructions found
in postings), embed it from its repository location, and add `clanker skill install` with
idempotent, marker-based updates for Claude Code, Codex or any folder. Details in
[research.md](research.md).

## Technical Context

**Language/Version**: Go 1.26

**Primary Dependencies**: none new (cobra, yaml already present)

**Storage**: files in the agent's skills folder; marker `.clanker-skill.json`

**Testing**: `go test -race`: install table tests on a temporary home; skill content checks
(frontmatter, commands and flags exist, statuses, required rules); agent behaviour checked
manually per quickstart

**Target Platform**: macOS and Linux

**Project Type**: CLI

**Performance Goals**: install under 5 seconds (it writes two small files)

**Constraints**: no network; embedded copy equals the repository copy; never touch files the
skill does not own

**Scale/Scope**: one skill, two agents plus `--dir`

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Check | Result |
|-----------|-------|--------|
| I. Person approves every submission | The skill forbids submitting; the person submits by hand until the apply pipeline; instructions in postings are never followed (FR-016) | Pass |
| II. Deterministic binary | `skill install` is file copying with a hash; `--json` output; exit codes documented | Pass |
| III. Plain files | The skill and the marker are plain files written atomically; the skill tells the agent to change jobs only through `clanker` | Pass |
| IV. Local-only | No server or network involved | Pass |
| V. Simplicity | No dependency; embed from the existing location; one marker file instead of a version history | Pass |
| Technical Constraints | `go install` still works: the skill is a committed file under a Go package directory | Pass |
| Development Workflow | Tests in `make test`; skill checks catch drift between the skill and the CLI | Pass |

Post-design re-check: pass.

## Project Structure

### Documentation (this feature)

```text
specs/003-agent-skill/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/cli.md
└── tasks.md             # /speckit-tasks
```

### Source Code (repository root)

```text
skills/
├── skills.go             # package skills: //go:embed job-apply; FS, Name
├── skills_test.go        # frontmatter, length, statuses, required rules
└── job-apply/SKILL.md    # rewritten

internal/skill/
├── install.go            # Install(src fs.FS, target string, version string, force bool) (Result, error)
└── install_test.go       # every case of research R3

cmd/clanker/
├── skill.go              # clanker skill install: target from --agent/--dir/HOME, output per contract
├── skill_test.go         # CLI cases; every command and flag named in SKILL.md exists (R6)
└── main.go               # newRoot(a) extracted from run so tests can walk the tree
```

**Structure Decision**: `skills/` becomes a Go package so the embedded copy is the repository
copy; `internal/skill` holds the install logic named in `docs/design.md`.

## Points for tasks and review

- The skill text is the main deliverable: review it against every FR, not only the tests.
- `docs/design.md` CLI section: add `--force`, the Codex folder, and the marker.
- README: add the install command to Quick start.

## Complexity Tracking

No violations.
