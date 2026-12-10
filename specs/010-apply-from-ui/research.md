# Research: start an application from the UI

Every decision is closed. A deviation found necessary goes in "Deviations" with its reason.

## R1. States and moves

**Decision**: `requested` becomes a real state; the 009 shortcut that read `requested` as "no state" (internal/job/apply.go `checkMove`, internal/server/review.go `applyState`) is removed. The `apply` block gains `note` (`yaml:"note,omitempty"`), the request note. "No state" means `Apply == nil` or `Apply.State == ""`; moving to none sets `Apply = nil`.

Moves, added to the 009 table:

| From | Who | To |
|---|---|---|
| none | person (Apply) | requested (sets `requested_at`, `note`) |
| requested | person (withdraw) | none |
| requested | agent | drafting, manual, none |
| drafting | agent | none (posting closed), plus the 009 moves |

New functions in internal/job/apply.go: `RequestApply(j *Job, note string, at time.Time) error` checks eligibility (R2) and the move; `WithdrawApply(j *Job) error` allows requested only. `SetApplyState` gains the target `none` for the agent (from requested and drafting only). `requested_at` keeps the request time when the agent moves to drafting (009 sets it only when empty).

## R2. Eligibility

`job.CanRequestApply(j Job) (reason string)` returns "" or the reason shown in the tooltip and in the 409 message: "the job is <STATUS>" (status not NOT_APPLIED or SUGGESTED), "the posting is closed", "this posting has instructions for AI agents: apply by hand", "the application is <state>" (any state). One function used by the template (button disabled and title) and by the server.

## R3. Request and withdraw endpoints

- `POST /jobs/{id}/apply` JSON `{"note": "..."}`, body at most 8 KiB, note normalized like status notes (002 `normalizeNote`, at most 500 characters). Under `UpdateJobEmit`: `CanRequestApply` (409 with the reason), then for SUGGESTED `j.Append(today, NotApplied, "accepted to apply from the UI")`, then `RequestApply`, event `apply.requested` with `note`. One event only; the status change of a SUGGESTED job shows in its history. 200 with the row HTML.
- `POST /jobs/{id}/apply/withdraw`, empty body. `WithdrawApply` (409 otherwise), event `apply.withdrawn`. 200 with the row HTML.
- Both under the Origin guard; ids validated. Event gains no field: `note` reuses `Event.Note`.

## R4. Apply control in the page

A button "Apply" after the status select in each row and in the job page facts; when `CanRequestApply` gives a reason, the button is `disabled` with `title` set to the reason. When the state is requested, the button is replaced by "Withdraw". `apply.js` (DOM) opens a dialog (new template `apply_dialog.html`, same structure as the status dialog: note textarea with counter, Confirm, Cancel, error line, the no-listener warning from R7 when the page says nobody listens), POSTs, and hands the row HTML to the same `onChanged` callback the status dialog uses (list: upsert and view; job page: refresh). The dialog form prevents native submit. The label for `requested` is "waiting for the agent" (009 R12 table). `data-apply` carries `requested`.

## R5. `clanker apply list`

`clanker apply list [--state STATE] [--json]`: every job with an application state, sorted by `requested_at` then id (empty `requested_at` last), as `[{"id","company","title","state","requested_at","note","feedback"}]` (never null). `--state` filters to one state, validated against `ApplyStates`. Human output: one line per job, `<state> <id> <company> <title>`. The agent uses `apply list --state requested --json` for the queue.

## R6. One waiting agent at a time

**Decision**: `clanker events --wait` takes the workspace lock, reads `.clanker/listener.json`; when it names a live process (signal 0, as `ServerInfo.Live`) other than itself, it exits 1 with "another agent is already waiting for events (pid N); stop it or stop waiting here". Otherwise it writes `{"pid", "started_at", "ended_at": ""}` atomically, releases the lock, waits, and on any exit (event delivered, timeout, context cancelled) rewrites the file with `ended_at` set, under the lock, only when the file still names its own pid. `--peek --wait` follows the same rule. Without `--wait`, nothing changes.

**Rationale**: the event cursor is shared, so two waiters already split the events between them; refusing the second is the only safe behaviour and it gives the spec's "no request prepared twice" for free. The file is kept after exit so the UI can tell "between two waits" from "nobody" (R7).

## R7. Listener sign in the UI

`listenerState(ws, now)` in internal/server: `listening` when the pid is live and `ended_at` is empty; `between` when `ended_at` is less than 2 minutes old; `none` otherwise or when the file is missing or unreadable. The page shows one line in the list toolbar and the job page header:

- listening or between: "Agent listening";
- otherwise "No agent listening. Open your agent in this workspace and ask it to work from the UI; requests wait until then."

When an application is drafting, the line adds "preparing <company>, <title>" (first drafting job by `requested_at`).

The server checks the state every 2 seconds in the watch loop (a ticker next to the coalesce timer) and broadcasts `event: listener` with `{"state": "...", "text": "..."}` when the text changes; `live.js` updates `#listener` on that event and after a resync. The initial text is server-rendered.

## R8. Skill job-apply

- Commands table: `apply list`, `apply state ... none`.
- Session start: after `clanker events`, run `clanker apply list --state requested --json`; when not empty, list them and offer to prepare them now or to work from the UI.
- New section "Working from the UI" (listening mode), started when the person asks ("lavora dalla UI", "work from the UI", "listen"):
  1. Prepare every requested application, oldest first, one at a time: `clanker apply state <id> drafting` first (claims it; a refusal means it was withdrawn, skip), then the prepare workflow with the request `note` as guidance, ending with `apply state <id> ready`. A closed posting: `clanker apply state <id> none` and `clanker job note <id> "posting closed"`. AI instructions: manual, as today. Say in one line which job is ready, with the review link when known.
  2. Then run `clanker events --wait --timeout 30m` in the background and handle each event: `apply.requested` (queue it, then step 1), `apply.withdrawn` (drop it from the queue), `apply.approved` and `apply.changes_requested` (as 009), `status.changed` and `cv.base_updated` (as at session start). After handling, wait again. On timeout, wait again while the person keeps listening mode on.
  3. If `events --wait` says another agent is waiting, tell the person and leave listening mode.
  4. Stop when the person asks or leaves.
- The 009 single-application wait ("Hand over for review" step 2) becomes: if listening mode is on, go back to the loop; otherwise as in 009.

## R9. Documentation

docs/design.md Apply pipeline: the Apply button, listening mode and the listener sign; README: Apply, `apply list`, listening mode.

## Deviations

- R7: a `GET /listener` route (session guard, JSON `{"state","text"}`) was added. A page that reconnects after the server was away has missed `event: listener` messages, and the stream sends nothing at connect time (the 002 stream tests expect only the greeting), so `live.js` fetches the line after a resync, as it does for the rows.
- R7: the ticker's last announced text is set when the server is built, so a change between `New` and the first tick is announced.

## Review (2026-12-10)

- `make lint test build` green.
- Mutation checks, 15 of 15 killed: the requested and drafting rows of the move table, each `CanRequestApply` reason, withdraw only from requested, the note stored and carried by the event, the SUGGESTED acceptance, the listener refusal over a live waiter, `Waiting` needing no `ended_at`, release only of its own record, the two-minute window, the release on exit of `events --wait`.
- Real-browser pass in headless Chrome over CDP on a throwaway workspace: 10 of 10 scenarios passed (Apply and Withdraw on rows and the job page, disabled reasons, note counter and limit, SUGGESTED acceptance, one event on a double click and across two tabs, live listener line with listening, between and none, the second waiter refused, agent moves shown live, 008 and 009 regressions, security spot checks). No exception or CSP violation.
- Fixed after the pass: the request note is shown (label tooltip, job page), and "preparing" is no longer added when nobody listens. The skill's listening section moved after the prepare workflow it builds on.
- Left: a request body over 8 KiB says "not valid JSON"; unknown JSON fields are ignored; the "ready for review" label can be cut by the role column width.
