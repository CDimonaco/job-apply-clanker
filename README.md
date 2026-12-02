# clanker

clanker helps one person apply to jobs with a coding agent (Claude Code, Codex, anything that runs shell commands). Each posting is a markdown file in a folder you choose. The agent reads and updates those files through the `clanker` CLI, and every change lands in the job's history.

clanker calls no AI service and needs no account or API key. Your agent session does the thinking; the binary only reads and writes files.

The design is in [docs/design.md](docs/design.md). The web UI, the apply pipeline and the posting fetcher are not built yet.

## Install

With Go 1.26 or later:

```sh
go install github.com/cdimonaco/job-apply-clanker/cmd/clanker@latest
```

With Homebrew, once the first release is out:

```sh
brew install cdimonaco/tap/clanker
```

macOS and Linux, amd64 and arm64.

## Quick start

```sh
mkdir ~/jobs && cd ~/jobs
clanker init                          # profile.md, cv/, jobs/, applications/
clanker import tracker.md             # one jobs/<id>.md per row of a markdown tracker
clanker job list --italy --status NOT_APPLIED
clanker job status cobalt-data-go-sdk APPLIED --note "applied via Ashby"
clanker job note cobalt-data-go-sdk "recruiter call on the 12th"
clanker validate
```

Every command takes `--workspace <dir>` (or `CLANKER_WORKSPACE`) and `--json`. With `--json`, stdout holds a single JSON document, and errors go to stderr as `{"error": "..."}`.

The tracker that `import` reads is a markdown table with the columns `Azienda | Fonte | Ruolo | Dove | IT | Range | Link | STATUS | Note`. Rows that already have a job file are skipped, so running the import twice is safe. When the tracker shortens a location list (for example "Portugal e altri 6"), the import prints a warning and keeps the original text in `locations_raw`.

Exit codes: 0 success, 1 failure (including validation problems), 64 invalid usage.

## Development

```sh
make lint test build    # same targets CI runs on Linux and macOS
make snapshot           # local release build with goreleaser
```

The specs, plans and task lists for each feature are in [specs/](specs/). The rules the project follows are in [.specify/memory/constitution.md](.specify/memory/constitution.md).
