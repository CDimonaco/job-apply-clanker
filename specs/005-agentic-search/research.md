# Research: agentic job search

## R1. Who does what

- Skill `job-search`: talks with the person (preset, questions, `search.md`), starts the search, presents the results, records the answers.
- Agent `job-scout`: runs the search and saves postings through `clanker`. It cannot ask questions, so it never starts without a confirmed `search.md`. Frontmatter: `name`, `description`, `skills: [job-search]`; no `tools` and no `model`, so it inherits whatever the session has, browser tools included.
- The search rules are written once, in the section "Searching" of the skill. The agent's own text only says: do that section, never ask, return a short summary. Without the agent, the skill follows the same section itself.

## R2. Statuses

- `SUGGESTED` (found, waiting for the person) and `DISCARDED` (refused; the reason is the history note).
- `clanker job list` and the web page hide `DISCARDED` unless `--status DISCARDED`. They show `SUGGESTED`, so a suggestion can also be accepted from the page. When a job becomes `DISCARDED`, the live patch removes its row.

## R3. Saving postings from any site

- `clanker job add --from <file|->` reads one JSON object or an array (see [contracts/cli.md](contracts/cli.md)).
- A link to a supported ATS is always read by clanker from the API: the agent's text is ignored, and a closed posting is refused. Other links keep the agent's text, with `ats: other`.
- Duplicates: same ATS and posting id, or same link once the fragment, the `utm_*`, `gh_src`, `ref`, `source` and `trk` parameters and the final slash are removed. Discarded jobs count.
- `description` needs at least 200 characters, so a posting the agent only remembers does not get in by accident.
- The text goes through the same escaping and the same search for text addressed to AI as fetched postings. Nothing is requested from the page itself.

## R4. Any country

- The `italy` field and `--italy` go away. `clanker job list --country IT` matches `locations`. No released version wrote the field, so there is no migration; golden files are regenerated. The importer still reads the tracker's IT column into `locations`.

## R5. Presets and criteria

- Bundled in `skills/job-search/presets/<role>.md`: backend, frontend, fullstack, devops-sre, mobile, data-ml, security. Each has the same short sections: titles that mean the same job, words to search, where to look, questions worth asking, usual traps. One line per level where it changes the search.
- The person's own presets are in `presets/` in the workspace and win over a bundled one with the same name.
- `search.md` is in the workspace root, written by the skill, plain text. clanker does not parse it.

## R6. Install

- The repository is also a Claude Code plugin: `.claude-plugin/plugin.json`, `skills/`, `agents/`.
- `go:embed` needs a file above both folders: `embed.go` in the module root replaces `skills/skills.go`.
- `clanker skill install` installs `job-apply` and `job-search` in the agent's skills folder and, for Claude Code, `job-scout.md` in `~/.claude/agents`. Each has its own marker, with the rules of feature 003. An edited one is reported and skipped, the others are still installed, exit 1.

## R7. Evals

- `claude plugin eval`, built into Claude Code, run by `make evals`. Written and run by the reviewer, not by whoever writes the skills.
- One run per case, no baseline arm, a cost ceiling. Web search cannot be mocked, so search cases get saved pages in the workspace and no web tools.
