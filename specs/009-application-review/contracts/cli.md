# Contract: CLI changes in 009

## `clanker apply state <id> <drafting|ready|manual> [--reason TEXT] [--json]`

Sets the application state of a job (research R1, R3). Exit 0 on success; 1 when the job is unknown, the transition is refused, `ready` without a parseable `applications/<id>/answers.yaml`, a state other than `manual` for a job with `agent_trap`; 2 on usage errors (unknown state, `--reason` missing for manual or given for another state).

JSON:

```json
{"id": "cobalt-data-go-sdk", "state": "ready", "review_url": "http://127.0.0.1:52011/auth?token=...&next=/jobs/cobalt-data-go-sdk/review"}
```

`review_url` is `""` when no UI server is running. Human output: `cobalt-data-go-sdk: application ready` and, when known, `review: <url>`.

## `clanker job status <id> APPLIED`

Unchanged interface; also sets the application state to `submitted` when the job has an application in any state but `manual` (research R2).

## `clanker events`

Unchanged interface; prints the new types with their fields (data-model "Events").

## Skill job-apply

Research R13. The commands table lists `clanker apply state`.
