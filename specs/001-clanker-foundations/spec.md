# Feature Specification: clanker foundations

**Feature Branch**: `001-clanker-foundations`

**Created**: 2026-12-02

**Status**: Draft

**Input**: User description: "Foundations of clanker, as described in docs/design.md (sections Workspace, Job file format, CLI, Go project) and bound by the constitution. Scope: the Go module and cmd/clanker binary; `clanker init` (workspace layout and profile.md template); `clanker import <tracker.md>` turning the markdown tracker table into jobs/*.md once; `clanker validate` enforcing the job frontmatter contract; `clanker job list [--status] [--italy] [--company]`, `job show`, `job status <id> <STATUS> [--note]`, `job note`; `clanker version`; `--workspace`/CLANKER_WORKSPACE and `--json` on agent-facing output; the shared workspace package with flock and atomic writes, append-only history. Also the project tooling: Makefile (lint, test with -race, build) used by CI, GitHub Actions on Linux and macOS, goreleaser config with Homebrew formula, and `go install .../cmd/clanker@latest` working. Out of scope: web UI and server, events, apply pipeline, cv render, ATS fetch (job add/fetch), skill install, search routine."

## User Scenarios & Testing *(mandatory)*

Two actors use this feature: the **person** looking for a job, who owns the workspace, and the
**agent** (a coding agent running shell commands on the person's behalf). The **maintainer** of
clanker is a third actor for the tooling story.

### User Story 1 - Move the tracker into a workspace (Priority: P1)

The person has a markdown tracker (`remote-engineering-jobs-europa.md`, about 200 rows) and
wants one file per posting in a workspace folder, so the agent and, later, the UI can work on
single jobs. They run `clanker init` in an empty folder, then `clanker import` on the tracker,
and get a valid `jobs/<id>.md` for every row.

**Why this priority**: every other command and every later feature reads job files. Without
this, nothing else has data.

**Independent Test**: run `init` and `import` on a copy of the real tracker in a fresh folder,
then `clanker validate`: every row becomes a job file and validation reports zero errors.

**Acceptance Scenarios**:

1. **Given** an empty folder, **When** the person runs `clanker init`, **Then** the folder
   contains `profile.md` (template with the fields forms ask for), `cv/`, `jobs/`,
   `applications/` and `.clanker/`, and the command reports what it created.
2. **Given** a folder that already has a `profile.md` with content, **When** `clanker init`
   runs again, **Then** no existing file is modified and only missing pieces are created.
3. **Given** an initialized workspace and the tracker, **When** the person runs
   `clanker import tracker.md`, **Then** one job file per table row is created with company,
   title, url, ats, ats_ref, source, locations, italy, comp, status and history filled from the
   row, and the command prints how many jobs were created, skipped and warned about.
4. **Given** a row whose STATUS is empty, **When** imported, **Then** the job has
   `status: NOT_APPLIED` and one history entry "imported from tracker" dated today.
5. **Given** a row with STATUS `IN PROGRESS` and a Note `2026-11-20: recruiter call; 2026-11-27: take-home`,
   **When** imported, **Then** the job has `status: IN_PROGRESS` and its history keeps both
   note entries with their own dates, in order, followed by the "imported from tracker" entry.
6. **Given** a workspace where some jobs were already imported, **When** `clanker import` runs
   again on the same tracker, **Then** existing job files are left untouched and reported as
   skipped.

---

### User Story 2 - Agent reads and updates jobs from the CLI (Priority: P1)

The agent needs to find jobs and record what happens to them without editing YAML by hand. It
lists jobs with filters, reads one job, changes its status with a note, and adds notes. Every
change appends to the job's history.

**Why this priority**: this is the replacement for editing the tracker table, the core
day-to-day use, and the contract later features (UI, apply pipeline) build on.

**Independent Test**: on an imported workspace, run `job list --italy --json`, `job show`,
`job status <id> APPLIED --note "..."` and `job note`, then check the file: status changed,
two history entries appended, nothing else in the file changed.

**Acceptance Scenarios**:

1. **Given** an imported workspace, **When** the agent runs `clanker job list --status NOT_APPLIED --italy --json`,
   **Then** it gets a JSON array of only the jobs that match both filters, each with id,
   company, title, locations, italy, comp, status.
2. **Given** filters `--company cobalt-data`, **When** listing, **Then** company matching is
   case-insensitive on the whole company name.
3. **Given** a job, **When** the agent runs `clanker job show <id> --json`, **Then** it gets the
   full frontmatter and the body.
4. **Given** a job in `NOT_APPLIED`, **When** the agent runs `clanker job status <id> APPLIED --note "applied via Ashby"`,
   **Then** `status` becomes `APPLIED` and one history entry with today's date, the new status
   and the note is appended; earlier entries are byte-for-byte unchanged.
5. **Given** a job, **When** the agent runs `clanker job note <id> "recruiter replied"`,
   **Then** a history entry with today's date, the current status and the note is appended and
   status is unchanged.
6. **Given** a human-readable run without `--json`, **When** listing, **Then** output is an
   aligned table a person can read in a terminal.

---

### User Story 3 - Validate the workspace (Priority: P2)

The person or the agent edits a job file by hand (or a bug writes a bad one) and wants to know
before anything else reads it. `clanker validate` checks every job file against the contract
and reports every problem with file and field.

**Why this priority**: the frontmatter is the contract between CLI, agent and future UI; hand
edits are expected because the files are plain text.

**Independent Test**: break three files in three different ways (bad status, id not matching
file name, missing `## Description`), run `validate`: three errors, non-zero exit; fix them:
zero errors, exit 0.

**Acceptance Scenarios**:

1. **Given** a workspace with only valid job files, **When** `clanker validate` runs, **Then**
   it exits 0 and reports the number of files checked.
2. **Given** files with problems, **When** `clanker validate` runs, **Then** it reports every
   problem (not only the first), each naming the file and the field, and exits non-zero.
3. **Given** `--json`, **When** validate runs, **Then** problems are printed as a JSON array
   the agent can parse.

---

### User Story 4 - Install and release clanker (Priority: P2)

The person installs clanker with `go install .../cmd/clanker@latest` or with Homebrew. The
maintainer runs lint, tests and build through the same Makefile targets CI runs, and cuts a
release by pushing a tag; the release tooling builds archives for every supported platform,
checksums, and the Homebrew formula.

**Why this priority**: required by the constitution for every later feature, but the person
can use a locally built binary until the first release.

**Independent Test**: from a clean clone, `make lint test build` passes; `go install` of the
command path from a local module produces a binary whose `clanker version` prints a version;
a release dry run (snapshot) produces archives for macOS and Linux on amd64 and arm64 plus a
formula file.

**Acceptance Scenarios**:

1. **Given** a clean clone, **When** the maintainer runs `make lint`, `make test` and
   `make build`, **Then** each passes and CI runs the same targets on Linux and macOS.
2. **Given** a binary built by `go install`, **When** `clanker version` runs, **Then** it prints
   the module version and commit available from the build, never an empty string.
3. **Given** a binary built by the release tooling, **When** `clanker version` runs, **Then** it
   prints the tag, the commit and the build date.
4. **Given** a release snapshot, **When** it completes, **Then** it contains four archives
   (macOS and Linux, amd64 and arm64), a checksums file and a Homebrew formula pointing at
   those archives.

---

### Edge Cases

- A command runs outside a workspace (no `.clanker/` in the chosen folder): it fails with a
  message naming the folder and suggesting `clanker init`, exit non-zero, nothing written.
- `--workspace` and `CLANKER_WORKSPACE` both set: the flag wins.
- Two clanker processes write at the same time: writes are serialized; neither file ends up
  half-written or with a lost history entry.
- The process is killed mid-write: the job file is either the old version or the new one,
  never a partial file.
- Two tracker rows produce the same id (same company and title, as with several Tidewater or
  Elmworks roles in different countries): the second gets `-2`, the third `-3`.
- Company or title with characters outside `[a-z0-9-]` (accents, `&`, `/`, parentheses): they
  are transliterated or dropped and repeated dashes collapse, so the id stays readable.
- Tracker table malformed (row with a different number of cells than the header, missing
  required column): import stops before writing anything and names the line.
- Tracker STATUS value not in the allowed set: the row is imported as `NOT_APPLIED`, the
  original value goes into the import history note, and a warning names the row.
- Range text that cannot be parsed (empty, "Competitive", one currency for min and another for
  max): `comp.raw` keeps the text, min/max/currency stay null, no warning for empty.
- Range with only one number (`$230K`): it is stored as both min and max.
- Locations text truncated by the tracker (`Portugal e altri 6`), free text (`regione non specificata`,
  `Europe or US`, `Remote`) or cities (`London`, `Sofia`, `Madrid`): see FR-012.
- Tracker IT column says `sì` but no Italian location is in the text (truncated list): `IT` is
  added to locations and `italy: true`.
- `job status` with the status the job already has: refused with a message pointing to
  `job note`, nothing written.
- `job status` / `job show` / `job note` with an id that does not exist or does not match the id
  format: error naming the id, nothing touched outside `jobs/`.
- `job list` on an empty workspace: empty table (or `[]` with `--json`), exit 0.

## Clarifications

### Session 2026-12-02

- Q: Where does the original Dove text go, given that the tracker truncates lists and the job
  contract has no field for it? A: A new optional frontmatter field `locations_raw`, with
  `docs/design.md` and `validate` updated in this feature.
- Q: SC-002 asked for 95% of rows without warning, but 41 of 203 tracker rows have truncated or
  missing location text. A: Warnings on those rows are correct; SC-002 now covers only rows
  with complete location text.
- Q (during implementation): FR-014 put "imported from tracker" first, but note entries carry
  earlier dates and validate requires non-decreasing dates. A: The import entry goes last; note
  dates later than the import day are treated as undated text.

## Requirements *(mandatory)*

### Functional Requirements

**Workspace and global behaviour**

- **FR-001**: Every command MUST resolve the workspace from `--workspace`, else
  `CLANKER_WORKSPACE`, else the current directory, and fail with an actionable message when the
  folder is not a workspace (except `init` and `version`).
- **FR-002**: Every command whose output the agent reads (`job list`, `job show`, `validate`,
  `import`, `job status`, `job note`, `version`) MUST support `--json`, printing one JSON
  document on stdout; errors go to stderr.
- **FR-003**: Exit codes MUST be documented and stable: 0 success, 1 failure, and a distinct
  code for invalid usage (unknown flag, bad argument).
- **FR-004**: Every write to the workspace MUST happen under the workspace's exclusive lock and
  replace the target file atomically, so concurrent processes and crashes never leave a partial
  file or lose an entry.
- **FR-005**: `history` MUST be append-only: no command rewrites, reorders or removes an
  existing entry.
- **FR-006**: Commands MUST NOT modify any part of a job body except creating `## Description`
  on new files.

**init**

- **FR-007**: `clanker init` MUST create `profile.md`, `cv/`, `jobs/`, `applications/` and
  `.clanker/` in the target folder, and MUST NOT overwrite any existing file.
- **FR-008**: The `profile.md` template MUST contain the fields application forms ask
  repeatedly: full name, email, phone, city and country, LinkedIn, GitHub or portfolio, work
  authorization, notice period, salary expectation, preferred work setup, relocation,
  languages, how they heard about the role, demographic questions policy, roles or companies to
  skip.

**import**

- **FR-009**: `clanker import <file>` MUST read the first markdown table whose header has the
  columns `Azienda | Fonte | Ruolo | Dove | IT | Range | Link | STATUS | Note` and create one job
  file per row, validated against the contract before it is written.
- **FR-010**: Import MUST derive: `id` from company and title per the id rules (with numeric
  suffix on collision); `source` from Fonte (`ETT` to `ett`, `Extra` to `extra`); `ats` and
  `ats_ref` from the link host and path (Ashby, Greenhouse, Lever, Workday, else `other` with
  `ats_ref` empty); `remote: remote`; `first_seen` and `last_seen` as the import date;
  `closed: false`; `apply: null`.
- **FR-011**: Import MUST parse Range into `comp` (min, max, currency from `$ € £` and ISO
  codes, `K` multiplier, `period: year`) and always keep the original text in `comp.raw`.
- **FR-012**: Import MUST map Dove into `locations` as ISO 3166 alpha-2 codes (country names in
  English, including `UK`/`England` to `GB`, `Czechia`/`Czech Republic` to `CZ`, `The Netherlands`
  to `NL`), known cities to their country (`London` to `GB`, `Dublin` to `IE`, `Sofia` to `BG`,
  `Madrid` to `ES`, `Amsterdam` to `NL`), and `Europe` to `EU`, `EMEA` to `EMEA`, `Global`/`Remote`
  to `GLOBAL`. Tokens it cannot map and truncation markers (`e altri N`) produce a warning for
  the row. The original Dove text MUST be kept verbatim in a new optional frontmatter field
  `locations_raw` (string); `docs/design.md` is updated with the field in the same change.
- **FR-013**: Import MUST set `italy: true` when locations contain `IT` or the IT column is
  `sì`, adding `IT` to locations in the second case.
- **FR-014**: Import MUST map STATUS (empty to `NOT_APPLIED`, `IN PROGRESS` to `IN_PROGRESS`,
  the others unchanged) and turn the Note column into history entries: each `YYYY-MM-DD: text`
  segment becomes an entry with that date; text without a date becomes one entry dated the
  import day. Note entries are sorted by date and carry the row's status. The last entry is
  always "imported from tracker", dated the import day.
- **FR-015**: Import MUST skip rows whose id already exists as a job file and never modify an
  existing job file.
- **FR-016**: Import MUST be all-or-nothing on parse errors of the table itself: if the table
  is malformed, no job file is written.

**validate**

- **FR-017**: `clanker validate` MUST check every file in `jobs/` against the contract in
  `docs/design.md`: id format and equal to the file name; required fields present; `ats`,
  `source`, `remote`, `status` in their allowed sets; locations as alpha-2 codes or `EU`,
  `EMEA`, `GLOBAL`; `italy` consistent with locations; history entries each with date and
  status, in non-decreasing date order; body with a `## Description` heading; `apply` either
  null or with a known state; `locations_raw`, when present, a string.
- **FR-018**: `clanker validate` MUST report every problem found, each with file and field, and
  exit non-zero if any.

**job commands**

- **FR-019**: `clanker job list` MUST support `--status` (one of the allowed values),
  `--italy`, and `--company` (case-insensitive exact match), combined with AND, sorted by
  company then title.
- **FR-020**: `clanker job show <id>` MUST print the frontmatter fields and body.
- **FR-021**: `clanker job status <id> <STATUS> [--note]` MUST accept only the allowed statuses,
  refuse a no-op change, update `status` and append one history entry with date, new status and
  note.
- **FR-022**: `clanker job note <id> <text>` MUST append one history entry with date, current
  status and text, and leave status unchanged.
- **FR-023**: Job ids given on the command line MUST be validated against the id format before
  any file access.

**version, build and distribution**

- **FR-024**: `clanker version` MUST print version, commit and build date when set at release
  build time, and fall back to the module build information for `go install` builds.
- **FR-025**: The repository MUST provide Makefile targets `lint`, `test` (race detector on)
  and `build`; CI MUST run exactly these targets on Linux and macOS for every push and pull
  request.
- **FR-026**: `go install github.com/cdimonaco/job-apply-clanker/cmd/clanker@<version>` MUST
  build without cgo or any generation step.
- **FR-027**: The release configuration MUST build archives for macOS and Linux on amd64 and
  arm64, a checksums file, a changelog from conventional commits, and a Homebrew formula for
  the project's tap, triggered by a `vX.Y.Z` tag.

### Key Entities

- **Workspace**: the folder the person chooses; holds `profile.md`, `cv/`, `jobs/`,
  `applications/` and the internal `.clanker/` state (lock now; events, cursor and server info
  in later features).
- **Job**: one posting; frontmatter fields as in `docs/design.md` (id, company, title, url,
  ats, ats_ref, source, locations, remote, italy, comp, status, apply, history, first_seen,
  last_seen, closed, and the optional `locations_raw` added by this feature) plus a markdown
  body starting with `## Description`.
- **History entry**: date, status at that moment, optional note. Append-only.
- **Comp**: min, max, currency, period, raw text.
- **Tracker row**: one line of the source table; input to import only, never written back.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Importing the current tracker (about 200 rows) into an empty workspace takes
  under 5 seconds and produces one job file per row, with zero validation errors.
- **SC-002**: Every tracker row whose location text is complete (no truncation marker, no
  placeholder such as `regione non specificata`) imports with no warning; every row with a
  warning is named in the import report.
- **SC-003**: No tracker information is lost on import: for every row, status, notes, link,
  range text and location text can be found in the resulting job file.
- **SC-004**: 100 concurrent `job note` calls on the same job leave exactly 100 new history
  entries and a file that passes validation.
- **SC-005**: Every agent-facing command's `--json` output parses as JSON in 100% of tested
  cases, including errors reported by `validate`.
- **SC-006**: A new user goes from nothing to a listed, filterable set of jobs (install, init,
  import, list) in under 5 minutes following the README.
- **SC-007**: A release from a tag needs no manual step after pushing the tag, and the Homebrew
  formula and the GitHub release carry the same version.

## Assumptions

- The tracker format is the one in `remote-engineering-jobs-europa.md`: Italian column names,
  one table, Note entries written as `YYYY-MM-DD: text` separated by `; ` (as the job-apply
  skill prescribes).
- All imported jobs are `remote: remote`; the tracker only lists remote roles.
- Imported jobs have an empty `## Description`; filling it is `clanker job fetch`, out of scope.
- Dates in history are calendar dates in the local timezone; timestamps are not needed for
  status changes.
- The Homebrew tap repository is `cdimonaco/homebrew-tap`; this feature delivers the release
  configuration and a working snapshot, not the first published release, which happens later
  with the maintainer's consent.
- macOS and Linux only, as the constitution states.
- Out of scope: web UI and server, events, apply pipeline, CV render, ATS fetch (`job add`,
  `job fetch`), `skill install`, search routine.
