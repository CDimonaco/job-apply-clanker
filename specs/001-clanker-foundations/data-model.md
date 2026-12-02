# Data model: clanker foundations

The authoritative on-disk format is [contracts/job-file.md](contracts/job-file.md). This file
lists the types and their rules.

## Workspace

| Path | Created by | Notes |
|------|-----------|-------|
| `profile.md` | init | template, never overwritten |
| `cv/` | init | empty |
| `jobs/` | init | one `<id>.md` per job |
| `applications/` | init | empty, used by later features |
| `.clanker/` | init | marks the folder as a workspace |
| `.clanker/lock` | first write | flock target, empty file |

A folder is a workspace if and only if `.clanker/` exists.

## Job

| Field | Type | Required | Rule |
|-------|------|----------|------|
| id | string | yes | `^[a-z0-9]+(-[a-z0-9]+)*$`, equal to file name without `.md` |
| company | string | yes | non-empty |
| title | string | yes | non-empty |
| url | string | yes | absolute http(s) URL |
| ats | enum | yes | ashby, greenhouse, lever, workday, other |
| ats_ref | string | yes | may be empty only when ats is other |
| source | enum | yes | ett, extra, manual, search |
| locations | []string | yes | each alpha-2 (`^[A-Z]{2}$`) or EU, EMEA, GLOBAL; may be empty |
| locations_raw | string | no | free text, as found in the source |
| remote | enum | yes | remote, hybrid, onsite |
| italy | bool | yes | true iff locations contains IT |
| comp | Comp | yes | see below |
| status | enum | yes | NOT_APPLIED, APPLIED, IN_PROGRESS, OFFER, REJECTED, DECLINED |
| apply | object or null | yes | null in this feature; if set, `state` in requested, drafting, ready, approved, changes_requested, submitted |
| history | []HistoryEntry | yes | at least one entry; dates non-decreasing |
| first_seen | date | yes | YYYY-MM-DD |
| last_seen | date | yes | YYYY-MM-DD, not before first_seen |
| closed | bool | yes | |

Body: markdown after the frontmatter; must contain a line `## Description`.

Note on FR-013: import adds `IT` to locations when the tracker's IT column says `sì`, so the
`italy iff IT in locations` rule holds for every imported job.

## Comp

| Field | Type | Rule |
|-------|------|------|
| min | number or null | >= 0 |
| max | number or null | >= min when both set |
| currency | string or null | ISO 4217 (USD, EUR, GBP, ...) ; required when min or max set |
| period | enum | year, month, hour |
| raw | string | original text, may be empty |

## HistoryEntry

| Field | Type | Rule |
|-------|------|------|
| at | date | YYYY-MM-DD |
| status | enum | same set as Job.status; the status after this entry |
| note | string | optional |

Append-only. The last entry's status equals `Job.status` (checked by validate).

## State transitions

Any status can move to any other status (the person reports what happened; clanker does not
police the order). Each change appends one entry. Setting the current status again is refused
(`job note` is the way to add a note without a change).

## Tracker row (import input only)

| Column | Maps to |
|--------|---------|
| Azienda | company, id |
| Fonte | source (ETT to ett, Extra to extra; else error for the row) |
| Ruolo | title, id |
| Dove | locations, locations_raw |
| IT | italy (with Dove) |
| Range | comp |
| Link | url, ats, ats_ref |
| STATUS | status (empty to NOT_APPLIED, `IN PROGRESS` to IN_PROGRESS) |
| Note | history entries after "imported from tracker" |

ats from the Link host: `jobs.ashbyhq.com` ashby (ref: last path segment),
`job-boards.greenhouse.io` / `boards.greenhouse.io` greenhouse (ref: id after `/jobs/`),
`jobs.lever.co` lever (ref: last path segment), `*.myworkdayjobs.com` workday (ref: last path
segment), anything else other (ref empty). The current tracker has 4 `careers.elmwood.example` links,
which import as other.
