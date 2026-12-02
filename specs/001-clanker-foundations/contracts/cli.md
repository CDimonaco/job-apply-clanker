# Contract: clanker CLI

Global flags on every command: `--workspace <dir>` (else `CLANKER_WORKSPACE`, else the current
directory) and `--json`.

With `--json`, stdout carries exactly one JSON document and nothing else. Errors go to stderr;
with `--json` they are `{"error": "<message>"}` on stderr.

Exit codes: `0` success, `1` failure (including validation problems), `64` invalid usage.
Code `2` is reserved for `events --wait` timeout (later feature).

## clanker init

Creates the layout in the workspace folder (created if missing). Never overwrites.

```json
{"workspace": "/abs/path", "created": ["profile.md", "cv/", "jobs/", "applications/", ".clanker/"]}
```

## clanker import <tracker.md>

```json
{
  "created": ["tidewater-senior-backend-engineer", "..."],
  "skipped": ["cobalt-data-go-sdk"],
  "warnings": [{"line": 42, "id": "elmworks-full-stack-engineer", "message": "locations truncated: \"Sofia e altri 10\""}]
}
```

Malformed table: exit 1, `{"error": "tracker.md:17: row has 8 cells, header has 9"}`, no file
written.

## clanker validate

Exit 0 with `{"checked": 203, "problems": []}`; exit 1 with:

```json
{"checked": 203, "problems": [{"file": "jobs/x.md", "field": "status", "message": "unknown status \"DONE\""}]}
```

Human output: one line per problem, `jobs/x.md: status: unknown status "DONE"`, then a count.

## clanker job list [--status S] [--italy] [--company C]

Array sorted by company, then title:

```json
[{"id": "...", "company": "...", "title": "...", "locations": ["GB"], "italy": false,
  "comp": {"min": 181500, "max": 340000, "currency": "USD", "period": "year", "raw": "..."},
  "status": "NOT_APPLIED"}]
```

Human output: aligned columns ID, COMPANY, TITLE, LOCATIONS, IT, RANGE (raw), STATUS.

## clanker job show <id>

The full job: every frontmatter field with the names of the job file, plus `"body": "..."`.
Human output: the file as it is on disk.

## clanker job status <id> <STATUS> [--note text]

Output: the updated job, as `job show`. Same status as current: exit 1,
`status is already APPLIED; use "clanker job note" to add a note`.

## clanker job note <id> <text>

Output: the updated job, as `job show`.

## clanker version

```json
{"version": "v0.1.0", "commit": "b60ec73", "date": "2026-12-02T10:00:00Z"}
```

Fields the build does not know are `"unknown"`; never empty.
