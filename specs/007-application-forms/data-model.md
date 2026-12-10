# Data model: read application forms

Nothing is stored: the job format and the workspace layout do not change. These are the shapes `job form`
prints and `internal/ats` returns.

## Form (internal/ats)

| Field | Type | Notes |
|---|---|---|
| Questions | []Question | in form order (research R3) |
| Texts | []string | every question text, help text and option label, for `posting.Traps` |
| Warnings | []string | unknown ATS types, empty form |

`Client.Form(ctx, name, org, ref) (Form, error)`: `ErrUnsupported` for Lever and others; same `partRE`
checks as `Fetch`. It does not decide closed: the command runs `Fetch` first.

## Question

| Field | JSON | Type | Notes |
|---|---|---|---|
| ID | `id` | string | Ashby `field.path`; Greenhouse first field `name` |
| Section | `section` | string | Ashby section title; `compliance`, `demographic`; else `""` |
| Text | `text` | string | never empty (falls back to the id) |
| Help | `help` | string | plain text, `""` when none |
| Kind | `kind` | string | `text`, `textarea`, `choice`, `multichoice`, `boolean`, `file` |
| ATSKind | `ats_kind` | string | the ATS's own type |
| Fields | `fields` | []string | Greenhouse field names; `[]` for Ashby |
| Options | `options` | []string | labels, `[]` when none, never truncated |
| Required | `required` | bool | |

Lists are never null in JSON.

## answers.yaml (skill file, not parsed by clanker)

`kind` gains `multichoice`; `answer` is then a list. `id` is the question `id` from `job form`.
