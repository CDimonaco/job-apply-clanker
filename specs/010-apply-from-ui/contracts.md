# Contracts: start an application from the UI

## HTTP (002 rules apply: session, Host, Origin on POST, id validation)

| Method and path | Response |
|---|---|
| `POST /jobs/{id}/apply` | JSON `{"note": "..."}` (at most 8 KiB body, note at most 500 characters after normalizing). 200 row HTML; 400 bad body or note too long; 404 unknown job; 409 not eligible, with the `CanRequestApply` reason. Nothing written on error |
| `POST /jobs/{id}/apply/withdraw` | 200 row HTML; 404 unknown job; 409 "the application is <state>, it cannot be withdrawn" when not requested |
| `GET /stream` | adds `event: listener` with `{"state": "listening"\|"between"\|"none", "text": "..."}` when the text changes |

## Events

| Type | Fields |
|---|---|
| `apply.requested` | seq, at, type, job, note (omitted when empty) |
| `apply.withdrawn` | seq, at, type, job |

## CLI

- `clanker apply list [--state STATE] [--json]`: research R5. Exit 64 for an unknown state.
- `clanker apply state <id> none`: from requested or drafting only (exit 1 otherwise); no `--reason`.
- `clanker events --wait`: exit 1 with "another agent is already waiting for events (pid N); stop it or stop waiting here" when another live process waits; otherwise as before, plus the listener record (research R6).

## Job file

`apply.state` may be `requested`; `apply.note` holds the request note.

## Listener record

`.clanker/listener.json`: `{"pid": 123, "started_at": "RFC 3339", "ended_at": "RFC 3339 or empty"}`.
