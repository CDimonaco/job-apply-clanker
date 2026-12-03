# job-apply-clanker Constitution

## Core Principles

### I. The Person Approves Every Submission (NON-NEGOTIABLE)

- No application form is submitted without an explicit Approve action by the person in the
  web UI for that specific application. One approval covers one submission.
- The system MUST NOT contain an automatic submit path, a batch submit, or a flag that skips
  review.
- Answers the agent cannot derive from the base CV or `profile.md` MUST be left empty for the
  person; the agent MUST NOT invent facts about the person.
- Every answer records its origin (`by: profile | cv | agent | person`) so the person can see
  what to check.

Rationale: an application goes out under the person's name and cannot be withdrawn. Review in
the UI is the consent boundary.

### II. Deterministic Binary, Agent Is the Only AI

- `clanker` MUST NOT call any LLM, require API keys, accounts, or a hosted service.
- Given the same workspace and inputs, every `clanker` command MUST produce the same result.
  Judgment work (tailoring the CV, drafting answers) belongs to the agent session.
- Every output the agent consumes MUST be available as machine-readable JSON (`--json`), and
  exit codes MUST be documented and stable (for example, exit 2 on `events --wait` timeout).

Rationale: the binary stays testable and free, and any coding agent that runs shell commands
can drive it.

### III. Plain Files Are the Source of Truth

- All state lives in the workspace folder as plain, git-friendly files (markdown with YAML
  frontmatter, YAML, JSON lines). No database, no state that exists only in memory.
- The job frontmatter is a contract enforced by `clanker validate`; format changes MUST update
  the validator and its golden files in the same change.
- `history` and `.clanker/events.jsonl` are append-only. Nothing rewrites past entries.
- Every write, from the CLI or the server, MUST go through the shared workspace package under
  the exclusive lock and use write-to-temp-and-rename.
- clanker MUST NOT modify body headings other than `## Description`.

Rationale: the person can read, diff and version their data with ordinary tools, and either
side can crash and recover from disk.

### IV. Local-Only and Locked Down

- The UI server binds to `127.0.0.1` only, on a random port.
- Every API call requires the session cookie obtained from the per-start random token;
  `server.json` is written with mode 0600.
- The `Host` header MUST be checked on every request and `Origin` on every state-changing one.
- Identifiers and paths from requests MUST be validated (id regex, fixed upload names, size
  limits) before touching the filesystem.
- Any change to these rules requires an HTTP test proving the rule still holds.

Rationale: the workspace holds personal data and the server can trigger actions in the
person's name; other local processes and web pages must not reach it.

### V. Simplicity and Explicit Wiring

- Standard library first. A new dependency needs a written reason in the plan; the approved
  set is cobra, go.yaml.in/yaml/v3, fsnotify, goldmark and go-chi/chi (HTTP routing and
  route groups for the UI server, so middleware per group stays declarative as routes grow).
- The web UI uses no framework and no build step: Go `html/template` with partial templates
  (one file per page and per reusable fragment), CSS, and vanilla JS as native ES modules, all
  embedded with `go:embed` and served exactly as they are in the repository. No bundler, no
  transpiler, no generated assets, so `go install` keeps working.
- JS is split into small modules with one responsibility each; logic that does not touch the
  DOM (sorting, filtering, form rules, event parsing) lives in modules with no DOM access so it
  can be tested directly. A single catch-all script is not allowed.
- Node is a development-only tool: ESLint for linting, Prettier for formatting, and the
  built-in `node --test` runner for tests, pinned in `package.json` and `package-lock.json`.
  No npm package is shipped or loaded at runtime; a third-party browser library, if ever
  needed, is vendored as a single file with a written reason in the plan.
- Configuration enters once, through one validated struct built in `cmd/clanker`, and is
  injected into packages. No env reads elsewhere, no package-level singletons, no silent
  defaults for invalid config.
- Logging uses `log/slog` only.
- No speculative abstractions: no interface with one implementation, no config for values that
  never change. Features listed under "Later" in `docs/design.md` are not built until specified.

Rationale: one person maintains this; every layer that is not needed today is a layer to debug.

## Technical Constraints

- Language: Go. Module `github.com/cdimonaco/job-apply-clanker`, binary in `cmd/clanker`,
  packages under `internal/`.
- Platforms: macOS and Linux, amd64 and arm64. Windows is out of scope.
- `go install github.com/cdimonaco/job-apply-clanker/cmd/clanker@latest` MUST produce a
  working binary: no cgo, no generated files missing from the repository, every embedded asset
  (UI, stylesheets, skill) committed.
- PDF rendering uses headless Chrome or Chromium found on the system or via `CLANKER_CHROME`;
  when none is found clanker writes the HTML and fails with an actionable message.
- clanker itself reads postings only from public ATS endpoints (Ashby, Greenhouse, Lever) and
  never logs in anywhere. The agent can add postings it read on any page, also in the person's
  own logged-in browser when the person asked for it. It never types credentials, never applies
  from there, and warns first that the site may forbid automated access.
- `docs/design.md` is the reference design. A feature that contradicts it updates the design
  in the same change.

## Development Workflow

- The Makefile is the single entry point for development tasks: at least `make lint`
  (golangci-lint, ESLint, Prettier check), `make fmt`, `make test` (`go test -race ./...` and
  `node --test`) and `make build`. CI MUST call the same
  targets, so local runs and CI never diverge.
- Tests: table tests per package, golden files for the job format and the importer, HTTP tests
  for the server security rules and for the rendered templates, `node --test` for JS modules.
- Skills and agents have evals. They call a model, so they run only by hand (`make evals`), never
  in CI or in `make test`. A change to a skill or agent is run against its evals before release.
- `make lint` and `make test` MUST pass locally before a push.
- Changes are pushed directly to `main`; there are no pull requests. Traceability lives in the
  repository instead: every feature has its directory under `specs/` (spec, plan, tasks), each
  commit belongs to one task or one documented decision, `tasks.md` checkboxes are ticked in the
  commit that completes the task, and decisions taken during a feature are recorded in its spec
  (Clarifications) or plan before the code that depends on them.
- Commits follow Conventional Commits (`type(scope): description`). Version bumps and
  breaking-change markers are decided by the maintainer, not by the agent.

## Distribution

- Releases are cut from a git tag (`vX.Y.Z`) and built only by goreleaser: archives for every
  supported platform, checksums, and a changelog from the conventional commits.
- The same goreleaser run publishes the Homebrew cask to the project's tap, so
  `brew install` and the GitHub release always carry the same version.
- The two supported install paths are `go install` (see Technical Constraints) and Homebrew.
  No other installer is maintained.
- `clanker version` reports the version, commit and build date injected by goreleaser, and a
  sensible value for `go install` builds (from `runtime/debug.ReadBuildInfo`).

## Governance

This constitution supersedes other practices in this repository. Every spec, plan and review
MUST check compliance with the Core Principles; a plan that needs an exception records it in its
Complexity Tracking table with the reason and the simpler alternative rejected.

Amendments are made through `/speckit-constitution`, approved by the maintainer, and recorded
with a new version:

- MAJOR: a principle is removed or redefined in a backward-incompatible way.
- MINOR: a principle or section is added or materially expanded.
- PATCH: wording and clarifications with no change in meaning.

Runtime guidance for agents lives in `docs/design.md` and `skills/job-apply/SKILL.md`.

**Version**: 1.4.0 | **Ratified**: 2026-12-02 | **Last Amended**: 2026-12-03
