# Data model: agent skill and install

## Skill (embedded, `skills/job-apply/`)

| Item | Rule |
|------|------|
| `SKILL.md` frontmatter `name` | `job-apply`, equal to the folder name |
| `SKILL.md` frontmatter `description` | non-empty, under 1,024 characters, names when to use the skill |
| `SKILL.md` body | under 500 lines; commands and flags it names exist in `clanker` |
| other files | none in this feature; any added later are installed and hashed the same way |

## Install target

| Field | Rule |
|-------|------|
| agent | `claude` (default) or `codex`; anything else is a usage error |
| folder | `$HOME/.claude/skills/job-apply`, `$HOME/.agents/skills/job-apply`, or `<dir>/job-apply` |

## Install marker (`<folder>/.clanker-skill.json`)

| Field | Rule |
|-------|------|
| version | clanker version that wrote the skill (`clanker version` value) |
| files | the skill's own files at that version, sorted |
| sha256 | hex SHA-256 over `files`: for each file in sorted path order, `path`, NUL, content, NUL |

Written last, after every skill file. Files in the folder that are not part of the skill are
never read, hashed or changed.

## Install result

| Field | Values |
|-------|--------|
| path | absolute folder |
| action | `installed`, `updated`, `up_to_date` |
| version | clanker version written in the marker |
