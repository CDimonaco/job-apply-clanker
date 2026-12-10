# Research: application review in the browser

Every decision below is closed. The implementer follows them; a deviation found necessary is recorded at the end with its reason.

## R1. Application state lives in the existing `apply` block

**Decision**: use `job.Apply` (state, requested_at, feedback). `ApplyStates` gains `manual` (the design already lists it). `cv` and `answers` stay unused (the paths are fixed by convention). Allowed transitions, enforced in one function `job.SetApplyState(j *Job, to string, at time.Time, reason string) error` in a new file internal/job/apply.go:

| From \ to | drafting | ready | manual | approved | changes_requested | submitted |
|---|---|---|---|---|---|---|
| none | agent | no | agent | no | no | no |
| drafting | no (same) | agent | agent | no | no | no |
| ready | agent | no (same) | agent | UI | UI | no |
| changes_requested | agent | agent | agent | no | no | no |
| approved | agent | no | agent | no | no | no |
| manual | agent | no | no (same) | no | no | no |
| submitted | no | no | no | no | no | no |

`submitted` is never set through `SetApplyState`; see R2. `requested_at` is set (RFC 3339, UTC) when the state goes from none to drafting. `feedback` is set by changes_requested and cleared when the state becomes ready. `manual` takes a reason, stored in `feedback`. A refused transition returns an error naming both states, used verbatim by CLI and server.

## R2. APPLIED marks the application submitted, wherever it is recorded

**Decision**: `Job.Append` (the only way history changes) sets `Apply.State = "submitted"` when `status == Applied` and `Apply != nil` and the state is not `manual`. One place, so the CLI and the UI dropdown both do it. This widens spec FR-010 from "approved" to any state but manual: an application reviewed in the chat stays `ready` and would otherwise show "ready for review" forever. The spec text is updated with this plan.

## R3. `clanker apply state <id> <state>`

**Decision**: a new `apply` command group with one subcommand: `clanker apply state <id> <drafting|ready|manual> [--reason TEXT] [--json]`. `--reason` is required for `manual`, refused otherwise. It refuses `ready` when `applications/<id>/answers.yaml` is missing or does not parse (R5), and refuses any state but `manual` for a job with non-empty `agent_trap` (FR-018). No event (CLI changes emit none, 002). JSON output: `{"id", "state", "review_url"}`; `review_url` is set when a UI server is running (R9), else empty. Human output: the state and, when known, the URL.

## R4. Line diff in Go

**Decision**: `internal/server/diff.go`: `lineDiff(a, b []string) []diffLine{Op: ' '|'+'|'-', Text}` by LCS over lines (O(n·m), marked `ponytail:`; CVs are a few hundred lines). Lines compared after trimming trailing whitespace; CRLF normalized. Rendered as a table with one row per line and classes `add`, `del`, `same`. Missing base CV: notice "No base CV in markdown to compare with". No word-level diff.

**Alternatives**: a diff library (new dependency); diff in JS (the server already has both files).

## R5. answers.yaml model

**Decision**: new package `internal/answers` with

```go
type Question struct {
    ID       string   `yaml:"id"`
    Question string   `yaml:"question"`
    Kind     string   `yaml:"kind"`
    Options  []string `yaml:"options,omitempty,flow"`
    Required bool     `yaml:"required"`
    Answer   any      `yaml:"answer"`   // string, or []string for multichoice
    By       string   `yaml:"by"`
}
func Parse([]byte) ([]Question, error)
func Encode([]Question) ([]byte, error)
func Version([]byte) string               // hex sha256 of the file bytes
func (q Question) Problem() string        // "" when valid for approval
```

`Parse` normalizes `Answer`: YAML scalars become strings (`true` becomes "Yes", `false` "No" for kind boolean), sequences of scalars `[]string`, null "". Unknown keys are refused (`KnownFields`), so a typo by the agent is caught at `apply state ready`. `Problem` returns: "required answer missing" (empty string or empty list on a required question), "answer is not one of the options" (choice and boolean with options: the answer must be one of them; multichoice: every element), "a list is not a valid answer to a single choice" (a list for any kind but multichoice). File questions never have a problem. Encoding keeps the question order and writes the `options` in flow style.

## R6. Saving a decision

**Decision**: `POST /jobs/{id}/review` with JSON `{"decision": "approve"|"changes", "version": "<hex>", "answers": {"<question id>": "text" | ["a","b"]}, "feedback": "..."}`, body limit 256 KiB. Under `UpdateJobEmit`:

1. state must be `ready`, else 409 with the R1 message;
2. read `answers.yaml`; `Version` must equal `version`, else 409 "The answers changed since you opened the page. Reload to see the new version; your edits are still in the form.";
3. for each submitted id that exists and whose value differs from the stored answer (after normalizing whitespace at the ends), set `Answer` and `By = "person"`; unknown ids are refused (400); file questions ignore submitted values;
4. approve: every question's `Problem()` must be empty, else 400 listing the ids and problems; changes: `feedback` normalized (trim, at most 2000 characters, newlines kept) must be non-empty, else 400;
5. write `answers.yaml` atomically (only when something changed), set the state (R1), return the event: `apply.approved`, or `apply.changes_requested` with `feedback`.

Response 200 `{"state": "..."}`; errors JSON `{"error": "..."}` as in 002. The page keeps the typed values on any error.

## R7. Review page

**Decision**: `GET /jobs/{id}/review`, template `review.html` in the layout (`{{if .Review}}`). Sections: header (company, title, state label, link to the job page), CV diff (R4), CV preview (R8), answers form, decision bar (Approve, comment textarea, Request changes). The form is server-rendered: one fieldset per question, `data-qid`, `data-kind`, `data-required`; text uses `<input>`, textarea `<textarea>`, choice and boolean radio buttons (boolean without options gets Yes/No), multichoice checkboxes, file a read-only line "Upload: <answer>". An answer outside the options is shown as a warning line above the inputs with the stored value. The source is a small label (`profile`, `cv`, `agent`, `person`, "empty").

`review.js` (DOM) and the pure `review-rules.js` (tested): collect values, compute missing required and invalid answers with the same rules as R5, keep Approve disabled while any, show the count, enable Request changes only with a non-empty comment, POST, show errors, and on success reload the page. When an SSE patch names this job, show a notice "The agent changed this application. Reload to see it." with a Reload button, without touching the form.

Not ready states: the page shows the state ("The agent is still drafting", "Approved, you can submit it", "Changes requested: <feedback>", "Applied by hand: <reason>", "Submitted") with the diff, preview and answers read-only, and no decision bar. No application folder: "No application prepared for this job".

## R8. CV preview isolated

**Decision**: `GET /jobs/{id}/review/cv.html` reads `applications/<id>/cv.html` (Lstat: regular file, at most 2 MiB) and serves it with `Content-Type: text/html; charset=utf-8` and its own CSP replacing the global one for this route only: `default-src 'none'; style-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'; sandbox`. The review page embeds it in `<iframe sandbox src="...">` (no allow flags). The global CSP keeps `frame-ancestors 'none'` everywhere else; `frame-src` falls under `default-src 'self'`. Missing file: the section says "No printable CV yet" and, when `cv.pdf` exists, "Open applications/<id>/cv.pdf to check it". No other file of the folder is served.

## R9. Review link with sign-in

**Decision**: `GET /auth` accepts `next`, used only when it matches `^/jobs/[a-z0-9-]+/review$` and the id is valid; otherwise it redirects to `/` as today. `apply state --json` builds `review_url` as `http://127.0.0.1:<port>/auth?token=<token>&next=/jobs/<id>/review` from `ReadServerInfo` when `ServerInfo.Live()` is true. The token is already printed by `clanker ui`; the skill gives the URL to the person only, never puts it in a file.

## R10. Base CV upload

**Decision**: `GET /cv` page and `POST /cv` multipart (field `file`, `http.MaxBytesReader` 10 MiB plus 64 KiB, `ParseMultipartForm` with a 10 MiB memory limit). The extension comes from the uploaded name, lowercased, and must be `.md`, `.docx` or `.pdf`; the name is not used otherwise. Content checks: md valid UTF-8 without NUL; docx `zip.NewReader` succeeds and holds `word/document.xml`; pdf starts with `%PDF-`. Under the workspace lock: when `cv/base.<ext>` exists, rename it to `cv/previous/base-<YYYYMMDD-HHMMSS>.<ext>` (create `cv/previous/` 0755; add `-2`, `-3` on collision), then `WriteFileAtomic`, then append `cv.base_updated` with `kind` set to `md`, `docx` or `pdf`. Response: 303 to `/cv` for the form post (no JS needed), with the page showing a one-time notice from the query (`?uploaded=md`).

The page lists the base files with modification times, shows `base.md` in `<pre>`, and warns when `base.md` is missing or older than `base.docx`/`base.pdf` ("Ask the agent to convert the new file into cv/base.md"). Drag and drop through `cv.js` sets the dropped file on the file input and submits the form. A link "CV" in the list toolbar and on the job page leads to it.

## R11. Events

**Decision**: `workspace.Event` gains `Feedback string json:"feedback,omitempty"` and `Kind string json:"kind,omitempty"`. New type constants `ApplyApproved = "apply.approved"`, `ApplyChangesRequested = "apply.changes_requested"`, `CVBaseUpdated = "cv.base_updated"`. `cv.base_updated` has no job; `Job` stays empty (`omitempty` is not added to `job`, so it prints `""`, as consumers already accept).

## R12. Application state in the list and the job page

**Decision**: `rowView` gains `ApplyState` and the role cell shows a label after the closed label: "drafting", "ready for review" (link to the review page), "approved", "changes requested", "manual" (title attribute with the reason). `submitted` shows nothing (the status says APPLIED). `data-apply` carries the state; no new filter. The job page shows "Application: <label>" with a link to the review page whenever an application folder exists.

## R13. Skill job-apply

**Decision**: in "Write the materials" the agent runs `clanker apply state <id> drafting` before writing files. "Show and stop" becomes: run `clanker apply state <id> ready --json`; if `review_url` is set, give it to the person with one line on what they will see, then run `clanker events --wait --timeout 30m` in the background and act on events for this job: `apply.approved` (tell them to submit with the files and that they say "inviata" when done), `apply.changes_requested` (read `feedback`, edit the files, `apply state ready`, wait again); other events are handled as at session start; on timeout (exit 2) wait again unless the person moved on. If `review_url` is empty, show the review in the chat as today and offer `clanker ui`. A job stopped by the AI-instructions rule gets `clanker apply state <id> manual --reason "posting has instructions for AI agents"`. Session start: a `cv.base_updated` event with kind docx or pdf triggers the faithful conversion proposal. The commands table gains `apply state`. The drift test keeps every command in the skill real.

## R14. Documentation

`docs/design.md` Apply pipeline: rewritten to this flow (agent starts, review page, person submits; the old step where the agent submits is removed, consistent with constitution I and the 2026-12-03 decision). README: the review page, `apply state`, base CV upload.

## Deviations

- Usage errors of `clanker apply state` exit 64, the repo's `exitUsage`, not 2 as contracts/cli.md says: 2 is the timeout code of `events --wait`, and every other command already uses 64.
- R1: the person's two moves (approved, changes_requested, only from ready) live in `job.SetApplyStateByPerson`, next to `SetApplyState` in internal/job/apply.go, so the agent function cannot be called with a UI state. The table is unchanged. An old `requested` state is treated as no state.
- R5: `answers.Parse` also refuses an empty or repeated question id and an unknown kind, so `apply state ready` catches those agent mistakes too.
- R6: a decision body over 256 KiB answers 400 with the other body errors, not 413. The page sends only the answers the person touched, so an answer the page cannot show as a control (a list given to a single choice) is never rewritten by an untouched save. A submitted list for a non-multichoice question, or a string for a multichoice, is refused with 400.
- R10: an empty upload is refused (400), so a mistaken click cannot replace the base CV with nothing.

## Review (2026-12-10)

- `make lint test build` green; CI green on every push.
- Mutation checks, 23 of 23 killed: three cells of the R1 table (ready to approved by the agent, approved from drafting by the person, manual to ready); the R2 manual exception; the answers version check; the approval problems; the empty-comment check; `by: person` on changed answers; the unchanged-answer skip; the preview CSP header; `O_NOFOLLOW` on application files; the `next` id check and its `^` anchor; the md NUL check, the docx `word/document.xml` check, the pdf signature; the move of the previous base CV and the collision suffix; choice outside options and list for a single choice in `Problem`; the `agent_trap` refusal, the answers parse before ready and the live check of `apply state`.
- `review.js` and `cv.js` read by hand (buttons are `type="button"`, only touched answers are sent, the form keeps its values on error); not exercised in a browser by the implementer or the reviewer.

## Browser QA (2026-12-10)

A pass in headless Chrome driven over the DevTools protocol, on a throwaway workspace, found four bugs the handler tests could not see, fixed in one commit: every CV upload from the page was refused (with `Referrer-Policy: no-referrer` a form POST sends `Origin: null`; the policy is now `same-origin`, links to other sites keep `noreferrer`); radios and checkboxes were invisible (system.css draws them only on a sibling label, in the review form and in the 008 filters; a test now checks the markup); Enter in a lone text input submitted the review form natively; the patch that follows the person's own decision raised the stale notice (it now needs a different application state). A second pass confirmed all four fixed. Accepted: `answers.yaml` is rewritten in full on a decision, so an untouched boolean `false` becomes `"No"`. Open: the preview iframe looked blank in some headless screenshots while its document was loaded and readable; to be checked in a normal browser.
