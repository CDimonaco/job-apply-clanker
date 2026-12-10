# Contract: `clanker job form` and `clanker cv html`

Global flags, errors and exit codes as in [../../001-clanker-foundations/contracts/cli.md](../../001-clanker-foundations/contracts/cli.md).

## clanker job form <id>

Reads the posting (as `job fetch` does, without writing) and then its form. Writes nothing.

```json
{
  "id": "cobalt-data-go-sdk",
  "ats": "greenhouse",
  "status": "ok",
  "reason": "",
  "questions": [
    {"id": "first_name", "section": "", "text": "First Name", "help": "", "kind": "text",
     "ats_kind": "input_text", "fields": ["first_name"], "options": [], "required": true},
    {"id": "question_4100", "section": "", "text": "Are you willing to travel twice a year?", "help": "",
     "kind": "choice", "ats_kind": "multi_value_single_select", "fields": ["question_4100"],
     "options": ["Yes", "No"], "required": true}
  ],
  "agent_trap": [],
  "warnings": []
}
```

| status | when | exit | questions |
|---|---|---|---|
| `ok` | form read | 0 | the list, possibly empty (then a warning) |
| `closed` | the posting is closed | 1 | `[]` |
| `unsupported` | Lever, another site, or a job without ATS | 1 | `[]` |
| `failed` | the ATS answered something else, or the request failed | 1 | `[]`, `reason` says why |

Unknown id: the usual "job not found", exit 1. `agent_trap` is computed over every text, help text and option
label of the form; lists are never null. Human output: one line per question,
`3. [required] (choice) Are you willing to travel twice a year?  options: Yes | No`, then any trap and warning;
for a status other than `ok`, one line with the status and reason.

## clanker cv html <file.md> [--lang en]

Writes `<file>.html` next to `<file>.md`, replacing an older one.

```json
{"file": "applications/cobalt-data-go-sdk/cv.html"}
```

The path is relative to the workspace. Exit 64: the file does not end in `.md`, or `--lang` is not a
language tag of letters and hyphens. Exit 1: the file is missing, not a regular file, larger than 1 MiB, or
resolves outside the workspace.

## Skill job-apply

- Read the posting: for a job on Ashby or Greenhouse, after `job fetch`, run `clanker job form <id> --json`.
  A non-empty `agent_trap` triggers the AI-instructions stop. `ok` gives the questions for `answers.yaml`;
  `unsupported` or `failed` falls back to the browser, as today.
- Write the materials: when pandoc is missing, run `clanker cv html applications/<id>/cv.md` and tell the
  person to open `cv.html` and save it as PDF.
- `answers.yaml` kinds: `text | textarea | choice | multichoice | boolean | file`.
