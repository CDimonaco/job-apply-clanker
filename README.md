# clanker

clanker helps one person apply to jobs with a coding agent (Claude Code, Codex, anything that runs shell commands). Each posting is a markdown file in a folder you choose. The agent reads and updates those files through the `clanker` CLI, and every change lands in the job's history.

clanker calls no AI service and needs no account or API key. Your agent session does the thinking; the binary only reads and writes files.

The design is in [docs/design.md](docs/design.md). The apply pipeline is not built yet; the web UI so far lists the jobs and changes their status.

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
clanker job list --country IT --status NOT_APPLIED
clanker job status cobalt-data-go-sdk APPLIED --note "applied via Ashby"
clanker job note cobalt-data-go-sdk "recruiter call on the 12th"
clanker job fetch --all               # posting text, full locations, pay and closed flag from the ATS
clanker job add https://jobs.ashbyhq.com/cobalt-data/<posting-id>
clanker validate
clanker skill install                 # the job-apply skill for Claude Code (--agent codex, --dir <path>)
```

Every command takes `--workspace <dir>` (or `CLANKER_WORKSPACE`) and `--json`. With `--json`, stdout holds a single JSON document, and errors go to stderr as `{"error": "..."}`.

The tracker that `import` reads is a markdown table with the columns `Azienda | Fonte | Ruolo | Dove | IT | Range | Link | STATUS | Note`. Rows that already have a job file are skipped, so running the import twice is safe. When the tracker shortens a location list (for example "Portugal e altri 6"), the import prints a warning and keeps the original text in `locations_raw`.

`job fetch` and `job add` read the public Ashby, Greenhouse and Lever APIs (no key, no account) and send nothing but a generic `clanker` user agent. `job fetch <id>... | --all` refreshes the description, locations, pay, `closed` and `agent_trap`, and touches nothing else in the file. A posting that is gone from a board that still answers is marked `closed`; the status never changes. Sentences that speak to AI agents or ban the use of AI, found in the posting, its HTML comments and attributes, and the Greenhouse form questions, are stored in `agent_trap` and shown in the FLAGS column of `job list`, so you can write those applications by hand. Other sites (Workday and others) are reported as unsupported.

Exit codes: 0 success, 1 failure (including validation problems), 2 timeout of `events --wait`, 64 invalid usage.

## Web UI and events

```sh
clanker ui                  # serves 127.0.0.1 on a free port and opens your browser; Ctrl-C stops it
clanker ui --no-open        # print the address only
```

The page lists every job. Changing a status asks for an optional note, writes the job file and appends a `status.changed` event to `.clanker/events.jsonl`. Changes the agent makes with the CLI show up in the page within a couple of seconds. Only your browser can use the server: the address `clanker ui` prints carries a secret that is exchanged for a session cookie, and requests with a foreign `Host` or `Origin` are refused.

The agent learns what you did by asking for the events after its cursor:

```sh
clanker events --wait --timeout 30m   # blocks until you change something, prints JSON lines, exit 2 on timeout
clanker events --peek                 # print the unread events without marking them read
```

A loop for an agent: run `clanker events --wait`, act on each line (for example `{"seq":3,"type":"status.changed","job":"cobalt-data-go-sdk","from":"NOT_APPLIED","to":"APPLIED"}`), run it again. On exit code 2 run it again too.

## Development

```sh
make lint test build    # same targets CI runs on Linux and macOS; lint and test also run the frontend checks, which need Node (see .node-version)
make snapshot           # local release build with goreleaser
```

The specs, plans and task lists for each feature are in [specs/](specs/). The rules the project follows are in [.specify/memory/constitution.md](.specify/memory/constitution.md).
