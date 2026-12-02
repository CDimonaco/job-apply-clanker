# Research: clanker foundations

No open NEEDS CLARIFICATION came from the spec. These are the decisions the plan rests on.

## R1. Go version and module

- Decision: Go 1.26 (`go 1.26` in go.mod), module `github.com/cdimonaco/job-apply-clanker`,
  binary at `cmd/clanker`. `CGO_ENABLED=0` everywhere.
- Rationale: the installed toolchain is 1.26.3 (`.tool-versions`). No cgo keeps `go install`
  and cross-compiling trivial (constitution, Technical Constraints).
- Alternatives: pinning an older Go for wider `go install` reach; no reason to, the only user
  is on 1.26.

## R2. File lock

- Decision: `syscall.Flock(fd, LOCK_EX)` on `.clanker/lock`, opened per operation, released on
  close.
- Rationale: stdlib, works on macOS and Linux, and a lock per open file description also
  serializes goroutines in one process, so SC-004 can be tested in-process.
- Alternatives: `golang.org/x/sys/unix` (new dependency for the same call), `fcntl` locks
  (released when any fd of the process closes the file, a known footgun).

## R3. Atomic write

- Decision: `os.CreateTemp` in the target's directory, write, `Sync`, `Chmod` to 0644,
  `Rename` over the target, then `Sync` the directory.
- Rationale: rename within a directory is atomic on POSIX; the directory sync makes the rename
  durable across a crash.
- Alternatives: writing in place (partial files on crash), a temp dir elsewhere (rename across
  filesystems is not atomic).

## R4. YAML encoding and append-only history

- Decision: `go.yaml.in/yaml/v3`. The frontmatter decodes into a typed `Job` struct with
  `KnownFields(true)`; encoding is from the struct, so field order is fixed and output is
  canonical. `HistoryEntry` and `Comp` implement `MarshalYAML` returning a flow-style node, which
  produces the `- {at: ..., status: ..., note: ...}` lines of `docs/design.md`.
- Rationale: canonical output means re-encoding a file clanker wrote reproduces earlier history
  lines byte for byte (spec US2 scenario 4). Strict decoding turns a hand-added unknown field into
  a `validate` error instead of being silently dropped on the next write.
- Alternatives: editing a `yaml.Node` tree in place (keeps comments and hand formatting, but
  twice the code for every command and still reformats on encode).
- Consequence: a hand-formatted file is normalized on its first write by clanker. Documented in
  the job file contract.

## R5. Dates

- Decision: `at`, `first_seen` and `last_seen` are strings in `YYYY-MM-DD`, checked with
  `time.Parse("2006-01-02", ...)` by `validate`. "Today" comes from an injected clock
  (`func() time.Time`) in local time.
- Rationale: matches the spec assumption (calendar dates, local timezone) and makes golden tests
  deterministic.

## R6. CLI framework and exit codes

- Decision: cobra. Exit 0 success, 1 failure, 64 invalid usage (`EX_USAGE` from sysexits).
- Rationale: cobra is on the approved list. Exit code 2 is reserved for `events --wait` timeout
  in `docs/design.md`, so usage errors cannot take it.
- Alternatives: `flag` from stdlib (subcommand trees and help by hand).

## R7. Configuration

- Decision: one `config.Config{Workspace string; JSON bool}` built in `cmd/clanker` from
  `--workspace`, `CLANKER_WORKSPACE`, then the working directory; the path is made absolute and
  checked for `.clanker/` (except `init` and `version`). Packages receive what they need as
  arguments.
- Rationale: constitution principle V.

## R8. Id slugs without new dependencies

- Decision: lowercase, map common Latin accented letters through a small table (à to a, ß to ss,
  ...), replace any other non `[a-z0-9]` run with `-`, trim dashes, then `<company>-<title>`.
  Collisions get `-2`, `-3` in tracker order.
- Rationale: `golang.org/x/text` normalization is a new dependency for about thirty runes in
  practice. `ponytail:` comment marks the table as the upgrade point.

## R9. Tracker parsing

- Decision: a line-based parser for the first markdown table whose header matches the nine
  columns: split on `|`, trim cells, require the same cell count on every row. No markdown
  library.
- Rationale: the tracker is generated with a fixed shape and the job-apply skill forbids `|`
  inside cells. goldmark is for rendering CVs later, not needed here.

## R10. Location mapping

- Decision: an embedded map of English country names (European countries plus US, Canada) and a
  short list of cities seen in the tracker (London, Dublin, Sofia, Madrid, Amsterdam, Berlin,
  Lisbon, Paris, Warsaw) to alpha-2; `Europe` to `EU`, `EMEA` to `EMEA`, `Global` and `Remote`
  to `GLOBAL`. Separators: `,`, ` or `, ` and `. `e altri N` and unknown tokens raise a warning.
  The original text goes to `locations_raw` (spec clarification, 2026-12-02).
- Rationale: the tracker uses about 50 distinct tokens; a full ISO table is unneeded. Survey of
  the current tracker: `regione non specificata` (9 rows) and truncated lists are the main
  warning sources, 41 of 203 rows (20%), well above the 5% SC-002 allows.
- SC-002 was reworded on 2026-12-02 to cover only rows with complete location text.

## R11. Range parsing

- Decision: regex on `([$€£]|USD|EUR|GBP)?\s*([\d.,]+)\s*([Kk])?` for one or two amounts split
  on `–`, `-` or `to`. Currency from symbol or code; mismatched currencies or no number leave
  min/max null. Always keep `raw`.

## R12. Version information

- Decision: `var version, commit, date string` in `main`, set by goreleaser `-ldflags -X`. When
  empty, read `debug.ReadBuildInfo()`: `Main.Version` (the tag for `go install ...@vX.Y.Z`,
  `(devel)` for local builds) and the `vcs.revision` / `vcs.time` settings.

## R13. Makefile and CI

- Decision: Makefile targets `lint` (`golangci-lint run`), `test` (`go test -race ./...`),
  `build` (`CGO_ENABLED=0 go build -o bin/clanker ./cmd/clanker`), and `snapshot`
  (`goreleaser release --snapshot --clean`). CI (`.github/workflows/ci.yml`) runs on push and PR
  with a matrix of `ubuntu-latest` and `macos-latest`: `actions/setup-go` with
  `go-version-file: go.mod`, the golangci-lint action in install-only mode pinned to v2.15.0,
  then `make lint test build`.
- Rationale: constitution requires CI to call the same targets. Verify the action's install-only
  input when writing the workflow.
- `.golangci.yml`: version 2 config, default linters plus `gofmt`/`goimports` formatters.

## R14. Release and Homebrew

- Decision: goreleaser v2 config with `homebrew_casks` (not `brews`), tap
  `cdimonaco/homebrew-tap`, token from `HOMEBREW_TAP_TOKEN`. A `post.install` hook removes the
  quarantine attribute on macOS since binaries are not notarized. Release workflow
  (`.github/workflows/release.yml`) runs goreleaser on `v*` tags.
- Rationale: `goreleaser check` with v2.16.0 reports `brews` as deprecated (checked locally on
  2026-12-02). The user asked for a "formula"; with current goreleaser the supported output is a
  cask in the same tap, installed with the same `brew install cdimonaco/tap/clanker`.
- Linux (checked 2026-12-02): the Homebrew Cask Cookbook (docs.brew.sh/Cask-Cookbook) says a
  `binary` artifact "works on either operating system" and supported OSes come from `depends_on`,
  so a binary-only cask installs on Linux Homebrew. The goreleaser snapshot generates `on_linux`
  blocks for amd64 and arm64. Not yet tried on a real Linux brew; first release will tell.
- The quarantine hook follows the goreleaser docs for unsigned binaries; it only runs on macOS.
- Alternatives: keep deprecated `brews` (works today, will be removed), hand-written formula
  (manual step per release, against SC-007).
