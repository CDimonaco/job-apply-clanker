# Data model: local UI foundations and events

## Event (`.clanker/events.jsonl`, one JSON object per line)

| Field | Type | Rule |
|-------|------|------|
| seq | integer | starts at 1, +1 per event, never reused |
| at | string | RFC 3339 UTC timestamp with seconds |
| type | string | `status.changed` in this feature |
| job | string | a valid job id |
| from | string | `status.changed`: status before the change |
| to | string | `status.changed`: status after the change |
| note | string | `status.changed`: normalized note, omitted when empty |

Append-only. A line that does not parse is skipped by readers and reported on stderr.

## Cursor (`.clanker/cursor`)

One decimal integer and a newline: the seq of the last event delivered by `clanker events`
without `--peek`. Missing or unparsable means 0. Never decreases: it is written only under the
lock and only with a value greater than the current one.

## Server info (`.clanker/server.json`, mode 0600)

| Field | Type | Rule |
|-------|------|------|
| port | integer | listener port |
| pid | integer | server process id |
| token | string | 64 hex characters |
| started_at | string | RFC 3339 UTC |

Exists only while the server runs.

## Session (memory only)

One 32-byte secret per server process, sent as the `clanker_session` cookie after `/auth`.

## Job row (rendered, not stored)

id, company, title, status, sort key (`lower(company) + "\x00" + lower(title)`, then id).

## Status change request

| Field | Rule |
|-------|------|
| status | one of the job statuses, different from the current one |
| note | optional; normalized (whitespace collapsed, trimmed), at most 500 characters |

Effect: the job update of `clanker job status` plus one `status.changed` event, under one lock.
