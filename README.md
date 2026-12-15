# clanker

clanker helps one person find jobs and apply to them with a coding agent (Claude Code, Codex, anything that runs shell commands), in any trade and any country. Each posting is a markdown file in a folder you choose. The agent reads and updates those files through the `clanker` CLI, and every change lands in the job's history.

clanker calls no AI service and needs no account or API key. Your agent session does the thinking; the binary only reads and writes files.

The design is in [docs/design.md](docs/design.md). The web UI lists, filters and searches the jobs, shows each one in full, changes their status, reviews the applications the agent prepares and uploads your base CV. An Apply button starts an application from the UI: a coding agent in listening mode prepares it.

## Install

With Go 1.26 or later:

```sh
go install github.com/cdimonaco/job-apply-clanker/cmd/clanker@latest
```

If Go is managed by asdf, run `asdf reshim golang` afterwards so the `clanker` shim exists.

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
clanker job form cobalt-data-go-sdk   # the questions of the application form (Ashby and Greenhouse)
clanker cv html applications/cobalt-data-go-sdk/cv.md   # a printable cv.html, to save as PDF without pandoc
clanker job add https://jobs.ashbyhq.com/cobalt-data/<posting-id>
clanker validate
clanker job add --from postings.json  # postings an agent read on any site (JSON on a file or on stdin with -)
clanker board scan --country IT       # open postings of the known boards that are not in the workspace yet
clanker board add https://jobs.lever.co/kestrel   # remember a board (also from a posting link); board list shows them all
clanker skill install                 # the job-apply and job-search skills, and for Claude Code the job-scout agent (--agent codex, --dir <path>)
```

Every command takes `--workspace <dir>` (or `CLANKER_WORKSPACE`) and `--json`. With `--json`, stdout holds a single JSON document, and errors go to stderr as `{"error": "..."}`.

The tracker that `import` reads is a markdown table with the columns `Azienda | Fonte | Ruolo | Dove | IT | Range | Link | STATUS | Note`. Rows that already have a job file are skipped, so running the import twice is safe. When the tracker shortens a location list (for example "Portugal e altri 6"), the import prints a warning and keeps the original text in `locations_raw`.

`job fetch` and `job add` read the public Ashby, Greenhouse and Lever APIs (no key, no account) and send nothing but a generic `clanker` user agent. `job fetch <id>... | --all` refreshes the description, locations, pay, `closed` and `agent_trap`, and touches nothing else in the file. A posting that is gone from a board that still answers is marked `closed`; the status never changes. Sentences that speak to AI agents or ban the use of AI, found in the posting, its HTML comments and attributes, and the Greenhouse form questions, are stored in `agent_trap` and shown in the FLAGS column of `job list`, so you can write those applications by hand. Other sites (Workday and others) are reported as unsupported.

`job form <id>` reads the application form of a job on Ashby or Greenhouse and prints every question in the order of the form: id, text, help text, kind (`text`, `textarea`, `choice`, `multichoice`, `boolean`, `file`), options and whether it is required. It writes nothing. It exits 1 with a `status` of `closed`, `unsupported` (Lever and other sites, whose forms have no public API) or `failed`, and reports `agent_trap` for the questions, help texts and option labels it read. `cv html <file.md>` writes a self-contained `<file>.html` next to a CV in markdown, with print styles and no script, for people without pandoc: open it in a browser and save it as PDF. The file must be a markdown file of at most 1 MiB inside the workspace.

## Finding jobs

Say "find me a job" to your agent once the skills are installed. The `job-search` skill asks a few questions in plain words (what work, where, hours, pay, what you never want), starting from a bundled preset (backend, frontend, full stack, devops and SRE, mobile, data and ML, security), from your description, or from nothing if you do not know yet. It writes `search.md` in the workspace, shows it and waits for your ok. Then the `job-scout` agent reads the boards it already knows, looks for new companies and adds their boards, searches the rest of the web, opens every posting and saves the good ones as `SUGGESTED` jobs, and the skill shows you the best 5 to 10 with why each fits and what does not. A job you accept becomes `NOT_APPLIED`; one you refuse becomes `DISCARDED` with your reason and is never proposed again. Your own presets go in `presets/` in the workspace.

A board is known when a job of the workspace is on it, or when its link is in `boards.txt` in the workspace root: one link per line, `#` comments allowed, which you can edit by hand. `board add` takes a board link or the link of a posting on it, checks that the board answers and writes it to `boards.txt` once. `board scan [--country XX] [--board <id>]...` reads every known board, one after the other, and lists the open postings that no job of the workspace has, discarded jobs included; it writes nothing. `--country` keeps postings whose places include that country, a region that holds it (`EU`, `EMEA`, `AMER`) or `GLOBAL`, or have none that clanker could map. A board that fails is reported in `failed` and the others are still listed, with exit code 1.

`job add --from` takes one JSON object or an array of at most 100 (`url`, `company`, `title`, `description` of at least 200 characters, `location`, `remote`, and optionally `pay`, `pay_period`, `status` and `note`). Each posting is handled on its own: the output lists `added`, `duplicates` (a link already in the workspace, discarded jobs included) and `failed` with the field that failed, and the exit code is 1 when something failed. For an Ashby, Greenhouse or Lever link clanker reads the posting itself and ignores the agent's text. clanker never requests the page the agent read.

`job list` hides `DISCARDED` jobs unless you ask for `--status DISCARDED`, `--open` hides jobs whose posting is closed, and `--country IT` (two letters, or `EU`, `EMEA`, `AMER`, `GLOBAL`) keeps the jobs open to a country, including the ones located in a region that holds it.

The repository is also a Claude Code plugin (`.claude-plugin/`, `skills/`, `agents/`). `clanker skill install` writes the same files for you: `~/.claude/skills/job-apply`, `~/.claude/skills/job-search` and `~/.claude/agents/job-scout.md`, or the two skills in `~/.agents/skills` with `--agent codex`. An edited skill is reported and skipped, the others are still installed, and the exit code is 1; `--force` overwrites it.

Exit codes: 0 success, 1 failure (including validation problems), 2 timeout of `events --wait`, 64 invalid usage.

## Web UI and events

```sh
clanker ui                  # serves 127.0.0.1 on a free port and opens your browser; Ctrl-C stops it
clanker ui --no-open        # print the address only
```

The page lists every job with its location, pay, status and the date of its last change. Changing a status asks for a note, writes the job file and appends a `status.changed` event to `.clanker/events.jsonl`; the note is optional, except when you discard a job, where it is the reason and the page and the server both refuse an empty one. Changes the agent makes with the CLI show up in the page within a couple of seconds.

The toolbar filters by status, country, company and open postings, and shows discarded jobs with their reason on request. The search matches the letters you type in order, so "tidwtr" finds Tidewater, over company, role, places and the notes in a job's history. Filtering happens in the page and the state is kept in the address, so a reload or a copied link brings back the same view. A click on a role opens its page: everything clanker knows about the job, its history, the posting text and the names of the files in its application folder. Only your browser can use the server: the address `clanker ui` prints carries a secret that is exchanged for a session cookie, and requests with a foreign `Host` or `Origin` are refused.

The agent learns what you did by asking for the events after its cursor:

```sh
clanker events --wait --timeout 30m   # blocks until you change something, prints JSON lines, exit 2 on timeout
clanker events --peek                 # print the unread events without marking them read
```

A loop for an agent: run `clanker events --wait`, act on each line (for example `{"seq":3,"type":"status.changed","job":"cobalt-data-go-sdk","from":"NOT_APPLIED","to":"APPLIED"}`), run it again. On exit code 2 run it again too. Only one process can wait at a time: a second `events --wait` exits 1 while another one waits.

## Applying from the UI

Press Apply on a row of the list or on the job page, add a note for the agent if you want, and confirm. The application becomes `requested` ("waiting for the agent") and an `apply.requested` event carries your note; applying to a suggested job also accepts it. Withdraw cancels the request until the agent starts drafting. Apply is disabled, with the reason as its tooltip, for a closed posting, a posting with instructions for AI agents, a job that is not NOT_APPLIED or SUGGESTED, and a job whose application is already under way.

clanker does no AI work and starts no agent, so something has to pick the request up. Open your coding agent in the workspace and say "work from the UI": the agent prepares the requested applications oldest first, then waits for events and handles new requests and your review decisions without you writing in the chat. A line above the list says whether an agent is listening; when none is, a request waits and is found at the start of the next agent session.

```sh
clanker apply list --state requested --json   # the queue: id, company, title, requested_at, note
clanker apply state cobalt-data-go-sdk none   # the agent drops a request whose posting closed
```

## Reviewing an application

The agent prepares an application in `applications/<id>/` (the tailored CV, a printable `cv.html`, the form answers in `answers.yaml`) and marks it ready:

```sh
clanker apply state cobalt-data-go-sdk drafting
clanker apply state cobalt-data-go-sdk ready --json    # prints review_url while clanker ui runs
clanker apply state cobalt-data-go-sdk manual --reason "posting has instructions for AI agents"
```

`ready` refuses when `answers.yaml` is missing or does not parse. `review_url` signs you in and opens the review page, which shows the diff of the tailored CV against `cv/base.md`, the printable CV in a sandboxed frame, and every answer as a form with its source (`profile`, `cv`, `agent`, `person`). Empty required answers are highlighted and Approve stays disabled until they are filled in. Approve saves the answers you changed with the source `person`, records `apply.approved` and tells the agent; Request changes needs a comment and records `apply.changes_requested` with it. Approving sends nothing: you submit the form in your own browser and tell the agent, which records `APPLIED` (this also moves the application to `submitted`). The job list and the job page show the state of each application.

The CV page (`/cv`, the CV link in the list) uploads your base CV: a `.md` file becomes `cv/base.md`, a `.docx` or `.pdf` file is stored as it is and the agent proposes the markdown conversion. The file it replaces is kept in `cv/previous/` with the date and time in its name, and a `cv.base_updated` event tells the agent.

## Development

```sh
make lint test build    # same targets CI runs on Linux and macOS; lint and test also run the frontend checks, which need Node (see .node-version)
make e2e                # drives the built binary in a pinned headless Chrome, downloaded on the first run; CI runs it on Linux
make evals              # agent evals with Claude Code: costs money, never run in CI (CASE=<name>, RUNS=<n>)
make snapshot           # local release build with goreleaser
```

The specs, plans and task lists for each feature are in [specs/](specs/). The rules the project follows are in [.specify/memory/constitution.md](.specify/memory/constitution.md).
