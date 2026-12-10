# Data model: application review

## Job `apply` block (existing format, one new state)

| Field | Values | Set by |
|---|---|---|
| state | drafting, ready, approved, changes_requested, submitted, manual | `job.SetApplyState` (research R1), `Job.Append` for submitted (R2) |
| requested_at | RFC 3339 UTC | first move to drafting |
| feedback | text | changes_requested (the comment), manual (the reason); cleared on ready |
| cv, answers | unused | |

Transitions: the table in research R1.

## Answer (`applications/<id>/answers.yaml`, one entry per question)

| Field | Rule |
|---|---|
| id | unique in the file |
| question | text |
| kind | text, textarea, choice, multichoice, boolean, file |
| options | list; choice, multichoice and boolean answers must come from it when present |
| required | bool |
| answer | string; list of strings for multichoice; "" when empty |
| by | profile, cv, agent, person, or "" when empty |

Validation for approval: research R5 `Problem()`. A changed answer from the page gets `by: person`.

## Events (new types)

| Type | Fields |
|---|---|
| apply.approved | seq, at, type, job |
| apply.changes_requested | seq, at, type, job, feedback |
| cv.base_updated | seq, at, type, job "", kind (md, docx, pdf) |

## Base CV files

`cv/base.md` (source of truth), `cv/base.docx`, `cv/base.pdf`; replaced files go to `cv/previous/base-YYYYMMDD-HHMMSS.<ext>`.

## Decision request (page to server)

`decision` approve or changes; `version` hex sha256 of the answers file the page loaded; `answers` map from question id to string or list; `feedback` for changes (1 to 2000 characters after trim).
