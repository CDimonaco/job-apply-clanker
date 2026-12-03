# Implementation Plan: agentic job search

**Branch**: `005-agentic-search` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

## Summary

A `job-search` skill that interviews the person, a `job-scout` agent that searches, and the `clanker` commands that check and keep what it finds. Decisions in [research.md](research.md), interface in [contracts/cli.md](contracts/cli.md).

## Technical Context

Go 1.26, no new dependency. Skills, presets and agent are markdown files embedded from where they are in the repository. Evals need Claude Code and run by hand.

## Constitution Check

| Principle | Check | Result |
|-----------|-------|--------|
| I. Person approves submissions | The search never applies; suggestions wait for the person | Pass |
| II. Deterministic binary | All judgement is in the skill and the agent; clanker checks format and duplicates | Pass |
| III. Plain files | `search.md`, presets and jobs are plain files; writes through the workspace package | Pass |
| IV. Local-only | No page given by the agent is requested by clanker | Pass |
| V. Simplicity | Built-in eval tool, no search engine, no company database | Pass |

## Source Code

```text
embed.go                       skills and agents embedded (replaces skills/skills.go)
.claude-plugin/plugin.json
skills/job-search/             SKILL.md, presets/*.md
agents/job-scout.md
evals/                         cases, run by `make evals`
internal/job, internal/workspace, internal/server, cmd/clanker
```

## Complexity Tracking

No violations.
