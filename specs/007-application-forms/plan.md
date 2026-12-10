# Implementation Plan: read application forms

**Branch**: `007-application-forms` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

## Summary

`clanker job form <id>` reads the form of an Ashby or Greenhouse posting and prints its questions; the trap
patterns learn sentences that ban AI-written applications; `clanker cv html <file.md>` turns the tailored CV
into one printable HTML file. The job-apply skill uses all three. Decisions and measurements are in
[research.md](research.md), the shapes in [data-model.md](data-model.md), the interface in
[contracts/cli.md](contracts/cli.md), the checks in [quickstart.md](quickstart.md).

## Technical Context

Go 1.26. One new dependency, `github.com/yuin/goldmark`, already in the constitution's approved set: it
renders the CV markdown (R5). Tests use `httptest` stand-ins with fictional forms; no test touches the
network. The trap patterns are also measured once on a copy of the maintainer's workspace (R4); only the
counts are written down.

## Constitution Check

| Principle | Check | Result |
|-----------|-------|--------|
| I. Person approves submissions | Nothing is filled or submitted; `job form` only reads, and a form that bans AI stops the agent | Pass |
| II. Deterministic binary | No LLM, key or account; public endpoints the job pages themselves call (R1); same input, same output | Pass |
| III. Plain files | `job form` writes nothing; the job format does not change; `cv html` writes one file inside the workspace under the lock, atomically | Pass |
| IV. Local-only | Outgoing requests to fixed hosts with validated path parts and GraphQL variables; `cv html` refuses paths outside the workspace; the HTML has no script and a CSP that forbids any load | Pass |
| V. Simplicity | goldmark is in the approved set, with the reason in R5; one new ATS method, no interface; Lever left out | Pass |

Re-checked after design: no change.

## Source Code

```text
internal/ats/        form.go (Form, Question, Client.Form), ashby_form.go, greenhouse.go (shared parse)
internal/posting/    trap.go (ban patterns), markdown.go (help text to plain text, reused)
internal/cvhtml/     render.go (markdown to one HTML page)
cmd/clanker/         job_form.go, cv.go, main.go (Hosts.AshbyJobs)
skills/job-apply/    SKILL.md (read the posting, write the materials)
README.md, docs/design.md
```

## Complexity Tracking

No violations.
