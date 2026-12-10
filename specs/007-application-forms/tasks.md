# Tasks: read application forms

**Input**: spec.md, plan.md, research.md, data-model.md and contracts/cli.md in `/specs/007-application-forms/`

Tests come before the code they cover. Tick each checkbox in the commit that completes it. Fixtures use fictional companies and forms only.

- [x] T001 Trap patterns for AI bans (research R4) in internal/posting/trap.go, with the must-flag and must-not-flag sentences of R4 as table tests; existing trap tests unchanged
- [x] T002 `Form` and `Question` types and the kind table (data-model, R2), and the Greenhouse form parse from the response `Fetch` already reads: questions, compliance, demographic, hidden fields skipped, order and ids as R3; httptest tests with a fictional form covering every kind, a multi-field question, a 250-option list and an unknown type warning
- [ ] T003 `Hosts.AshbyJobs`, `Client.post`, and the Ashby form through the GraphQL endpoint (R1): fixed query, variables only after the `partRE` check, deactivated fields skipped, `errors`/missing `data`/non-200 as failures; httptest tests including a request-body check that org and ref travel only as variables
- [ ] T004 `clanker job form <id>` (contracts/cli.md): `Fetch` first for closed/missing, then `Client.Form`; statuses, exit codes, `agent_trap` over texts, help and options, never-null lists, human output; tests for ok on both ATS, closed, Lever unsupported, failed, unknown id, a trap in an option label
- [ ] T005 Add goldmark (go.mod, reason in research R5) and `internal/cvhtml.Render` (R5): Linkify, raw HTML omitted, `javascript:` dropped, CSP meta, lang, title fallback, no script tag; tests on output strings
- [ ] T006 `clanker cv html <file.md> [--lang]` (contracts/cli.md): path rules (suffix, regular file, 1 MiB, inside the workspace after symlinks), atomic write under the lock; tests for each refusal including a symlink pointing outside and `../`
- [ ] T007 Update skills/job-apply/SKILL.md (contracts/cli.md "Skill job-apply") and the skill drift tests
- [ ] T008 Update README.md and docs/design.md (commands list, job-apply flow)
- [ ] T009 Run `make lint test build`
- [ ] T010 (reviewer) Quickstart checks 1 to 7 on a copy of the real workspace; write the R4 counts in research.md
