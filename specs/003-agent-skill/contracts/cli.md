# Contract: `clanker skill install`

Global flags and error format as in [../../001-clanker-foundations/contracts/cli.md](../../001-clanker-foundations/contracts/cli.md).
`skill install` does not need a workspace.

```
clanker skill install [--agent claude|codex] [--dir <path>] [--force]
```

Human output, one line:

```
installed the job-apply skill in /Users/me/.claude/skills/job-apply
updated the job-apply skill in /Users/me/.claude/skills/job-apply
the job-apply skill in /Users/me/.claude/skills/job-apply is up to date
```

`--json`:

```json
{"path": "/Users/me/.claude/skills/job-apply", "action": "installed", "version": "v0.2.0"}
```

Exit codes: 0 done (any action); 1 the installed skill was edited (message names the folder
and says `--force` overwrites it), or the folder is not writable; 64 unknown `--agent`, `--dir`
empty, extra arguments.
