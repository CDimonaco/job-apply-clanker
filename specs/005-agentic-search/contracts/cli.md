# Contract: changes to the CLI

Global flags, errors and exit codes as in [../../001-clanker-foundations/contracts/cli.md](../../001-clanker-foundations/contracts/cli.md).

## clanker job add --from <file|->

Input, one object or an array of at most 100:

| Field | Rule |
|-------|------|
| `url` | required, absolute http(s) |
| `company`, `title` | required, one line, at most 200 characters |
| `description` | required, at least 200 characters, plain text or markdown |
| `location` | required text ("Turin, Italy", "Remote, EU"); clanker maps it to `locations`, unknown names are a warning |
| `remote` | required: `remote`, `hybrid`, `onsite` |
| `pay` | optional text as published |
| `pay_period` | optional: `year` (default), `month`, `hour` |
| `status` | optional: `SUGGESTED` (default), `NOT_APPLIED`, `DISCARDED` |
| `note` | optional, recorded in the history, at most 500 characters |

Unknown fields are invalid. For a supported ATS link only `url`, `status`, `note` and `company` are used, and the others are not required.

```json
{
  "added": [{"id": "elmwood-platform-engineer", "agent_trap": [], "warnings": [], "similar": ["elmwood-platform-engineer-berlin"]}],
  "duplicates": [{"index": 1, "id": "lumen-product-engineer", "status": "DISCARDED"}],
  "failed": [{"index": 2, "field": "description", "error": "needs at least 200 characters, has 40"}]
}
```

`similar` lists other jobs of the same company and title. Every entry is handled on its own. Exit 1 when `failed` is not empty; duplicates are not failures. `--from` and a URL argument together: exit 64. `clanker job add <url>` is unchanged.

## clanker job list

`--country XX` (two letters, or EU, EMEA, AMER, GLOBAL; a job located in a region that holds the country matches) replaces `--italy`. `italy` leaves the JSON and the table, and the table has no IT column. `DISCARDED` jobs are hidden unless `--status DISCARDED`. `--open` keeps only jobs whose posting is not closed.

## clanker skill install

```json
{"installed": [{"name": "job-apply", "path": "...", "action": "installed", "version": "..."}],
 "edited": ["/Users/me/.claude/skills/job-search"]}
```

Human output: one line each, as before. Exit 1 when `edited` is not empty, naming `--force`.
