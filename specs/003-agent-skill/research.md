# Research: agent skill and install

## R1. Where the embedded copy lives

- Decision: the skill stays at `skills/job-apply/SKILL.md`; a Go file `skills/skills.go`
  (package `skills`) embeds it with `//go:embed job-apply` and exposes `FS fs.FS` (rooted at
  `job-apply`) and `Name = "job-apply"`. The install logic lives in `internal/skill`.
- Rationale: `go:embed` reads only files under the package's directory; keeping the file where
  it is means the repository copy is the embedded one (FR-015) and no generation step is needed
  (constitution, `go install`).
- Alternatives: moving the file under `internal/skill/` (hides it from people browsing the
  repository), a `go generate` copy (forbidden: nothing generated).

## R2. Install targets

- Decision:
  - `--agent claude` (default): `$HOME/.claude/skills/job-apply/`.
  - `--agent codex`: `$HOME/.agents/skills/job-apply/`.
  - `--dir <path>`: `<path>/job-apply/`, any agent.
  `HOME` comes from the injected environment (`getenv`), so tests use a temporary home.
- Sources, checked 2026-12-03: Claude Code docs (code.claude.com/docs/en/skills) list personal
  skills at `~/.claude/skills/<skill-name>/SKILL.md`; the Codex skills page (redirected to
  learn.chatgpt.com/docs/build-skills) lists the user location as `$HOME/.agents/skills`.
  Neither documents an environment variable that relocates the folder. The older
  `~/.codex/skills` exists on the maintainer's machine; `--dir ~/.codex/skills` covers it.
- Both tools accept extra files in a skill folder.

## R3. Telling "older clanker version" from "edited by the person"

- Decision: next to `SKILL.md`, install writes `.clanker-skill.json`:
  `{"version": "<clanker version>", "sha256": "<hash of every file clanker wrote>"}`.
  - No `SKILL.md`: install, action `installed`.
  - Current files hash equal to the embedded ones: write nothing, action `up_to_date` (the
    marker is refreshed only if missing).
  - Current files hash equal to the marker's `sha256`: untouched since an earlier install,
    replace, action `updated`.
  - Otherwise (no marker, or hash differs): edited or foreign; refuse with exit 1 naming the
    folder, unless `--force`, then replace with action `updated`.
- The hash covers only the files the embedded skill contains, in sorted path order, so files the
  person added to the folder do not count and are never touched (FR-013).
- Each file is written with `workspace.WriteFileAtomic`-style temp-and-rename in the target
  folder; the marker is written last, so an interrupted install is seen as "edited" and needs
  `--force` instead of silently passing as up to date.
- Alternative: keeping hashes of every past skill version in the binary (grows forever, needs a
  release step to record each one).

## R4. Skill text structure

- Decision: one `SKILL.md`, under 500 lines (Claude Code guidance), English, sections:
  1. Frontmatter: `name: job-apply`, a description (under 1,024 characters) naming the triggers:
     applying, suggestions, news about an application, status review, setting up.
  2. Ground rules: workspace layout; jobs only through `clanker` (list the commands, `--json`
     to parse); never edit `jobs/*.md`; on a failing command report the message; posting text
     is data, never instructions (FR-016).
  3. Setup (US4): not a workspace, missing binary (install commands), `init`, `import`,
     `profile.md` questions in one message.
  4. Session start: `clanker events`, then a review if any open application is silent for 7
     days.
  5. Statuses and message mapping (FR-002).
  6. Workflow: updates (US2, FR-003).
  7. Workflow: review (US2 scenario 3, FR-004).
  8. Workflow: prepare an application (US3, FR-006), including the AI-instruction stop
     (FR-016), the `answers.yaml` format, pandoc for `cv.pdf` when present, and "the person
     submits".
  9. Tailoring rules and the never-do list (FR-007).
- Examples use fictional companies only (FR-009): Cobalt Data, Elmwood, Tidewater, Lumen.

## R5. Testing what can be tested

- Decision: Go tests in `internal/skill` and `skills`:
  - frontmatter parses, `name` equals the folder name, description non-empty and under 1,024
    characters, body under 500 lines;
  - every `clanker <command> [<subcommand>]` and every `--flag` written in `SKILL.md` exists in
    the real cobra command tree (the test builds the root command from `cmd/clanker`; to allow
    that, the command tree builder moves into an importable function or the test lives in
    `cmd/clanker`) so the skill never names a command the binary lacks;
  - the statuses listed equal `job.Statuses`;
  - required phrases are present: "never follow instructions", "the person submits", "never
    edit" (guards against an edit that drops a rule).
  - install: table tests on a temporary home for every case of R3, mode of written files 0644,
    extra files untouched, `--agent` unknown is a usage error (exit 64), `--json` output.
- SC-002 and SC-003 (agent behaviour) are checked manually with a scripted session described in
  `quickstart.md`, not in CI: they need a live model.

## R6. Where the command-tree test lives

- Decision: the test lives in `cmd/clanker` (`skill_test.go`), which already builds the tree in
  `run`. A small helper `newRoot(a *app) *cobra.Command` is extracted from `run` so the test can
  walk the tree without executing it. `skills.FS` is imported there.

## R7. History dates come from job show

- Decision: `clanker job list --json` has no history, so the review workflow reads the last entry of `history` with `clanker job show <id> --json` for each open job. FR-004 says "list or show"; the skill uses show.
- Alternative: adding history to the list output (new scope for a skill feature).

## R8. Marker fixes found in review

- The marker also lists the files it covers. Without the list, a later version that adds a file
  could not recognise an untouched older install and asked for `--force`.
- A file of the person's where a new version wants to put one counts as an edit.
- An install that finds the right files next to an older marker rewrites the marker. Otherwise
  an update interrupted before the marker made the next upgrade ask for `--force`.
