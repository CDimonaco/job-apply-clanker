# Implementation Plan: fetch postings from the ATS

**Branch**: `004-job-fetch` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

## Summary

A small client for three public APIs, an HTML to markdown converter on the standard library, and two
commands that write the result into the job files. Decisions and measurements are in [research.md](research.md),
the interface in [contracts/cli.md](contracts/cli.md).

## Technical Context

Go 1.26, no new dependency. Tests use `httptest` with fictional postings; no test touches the network.

## Constitution Check

| Principle | Check | Result |
|-----------|-------|--------|
| I. Person approves submissions | Nothing is submitted; postings that screen for AI are flagged for a manual application | Pass |
| II. Deterministic binary | No LLM, key or account; public ATS endpoints only, as Technical Constraints allow | Pass |
| III. Plain files | Same lock and atomic write; only `## Description` is touched; format, validator and golden files change together | Pass |
| IV. Local-only | Outgoing requests only, to three fixed hosts, with validated path parts | Pass |
| V. Simplicity | Standard library; shared tables moved out of the importer instead of copied | Pass |

## Source Code

```text
internal/ats/        detect.go, client.go, ashby.go, greenhouse.go, lever.go
internal/posting/    markdown.go (HTML to markdown), trap.go (text addressed to AI)
internal/place/      names to codes, Parse
internal/job/        agent_trap, ParseComp, SetDescription
internal/workspace/  UpdateJobBody
cmd/clanker/         job_fetch.go, job_add.go, job.go (list flags)
```

## Complexity Tracking

No violations.
