# Feature Specification: read application forms

**Feature Branch**: `007-application-forms`

**Created**: 2026-12-10

**Status**: Draft

**Input**: The first real application (2026-12-10) showed that the job-apply skill must read the application form by hand: clanker reads postings but not forms, so the agent queried the ATS itself to list the questions. A check of the forms of five other accepted jobs found a required question that bans AI ("I agree to use only my own words ... the use of AI ... will disqualify my application"); clanker reads those questions for trap detection but its patterns missed the sentence, so `agent_trap` stayed empty. Without pandoc the skill also leaves the person with no CV file to upload.

## Clarifications

### Session 2026-12-10

- Q: Where do the questions live? A: Nowhere new. `clanker job form <id> --json` reads the form from the ATS and prints it; the agent writes `applications/<id>/answers.yaml` from it, as today. A form can change between two days, so it is read when the application is prepared, and the job format does not change.
- Q: What does the person upload when pandoc is missing? A: clanker renders `cv.md` into a self-contained `cv.html` with print styles; the person opens it and saves it as PDF. Works on every system with the markdown library clanker already has.
- Q: Is Lever in scope? A: No. Lever has no public API for form questions, only the apply page; 2 of 214 jobs in the person's workspace are on Lever. Lever jobs keep the browser fallback; revisit if more arrive.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - The agent gets the form questions from clanker (Priority: P1)

The person picks a job and asks the agent to prepare the application. The agent runs one command and gets every question of the form: its text, help text, kind, options and whether it is required. It writes `answers.yaml` from that list and no longer opens the form in a browser for supported ATS.

**Why this priority**: it is the step the first real application had to improvise, and every application needs it.

**Independent Test**: with a local stand-in for each ATS serving a fictional form, `clanker job form <id> --json` prints the questions in the stand-in's order with the right kinds, options and required flags.

**Acceptance Scenarios**:

1. **Given** a job on Ashby or Greenhouse, **When** the agent runs `clanker job form <id> --json`, **Then** it gets every question with id, text, help text, kind (`text`, `textarea`, `choice`, `multichoice`, `boolean`, `file`), options and `required`, in the order of the form.
2. **Given** a job on Lever or another site, **When** the agent runs it, **Then** clanker says the form is unsupported (exit code 1, JSON says why) and the skill falls back to reading the form in the browser.
3. **Given** a closed posting, **When** the agent runs it, **Then** clanker says the posting is closed and prints no questions.

---

### User Story 2 - AI bans in the form stop the agent (Priority: P1)

A form question can ban AI ("use only my own words", "the use of AI will disqualify"), or speak to an agent. The person must know before anything is prepared, and the agent must stop as it does for a posting.

**Why this priority**: preparing an application with AI for a form that bans it puts the person's name on a broken promise; it is the reason the skill has the AI-instructions stop.

**Independent Test**: a fictional form whose required question says that AI-generated content disqualifies the application gives a non-empty `agent_trap` both in `job form` and in `job fetch`.

**Acceptance Scenarios**:

1. **Given** a form question that bans AI or AI-generated content, **When** clanker reads the form (`job form` or `job fetch`), **Then** `agent_trap` quotes the sentence.
2. **Given** a form that mentions AI only as a topic ("experience with AI tools", "AI engineer"), **When** clanker reads it, **Then** `agent_trap` stays empty.
3. **Given** a non-empty `agent_trap` from `job form`, **When** the job-apply skill sees it, **Then** it quotes the text, records the note and leaves the application to the person, as for a posting.

---

### User Story 3 - A CV file to upload without pandoc (Priority: P2)

When pandoc is missing, the person still gets a file of the tailored CV that they can upload or turn into a PDF in a few clicks.

**Why this priority**: most forms ask for a CV file; today the skill says "print it from a browser" and leaves the person to find a way.

**Independent Test**: `clanker cv html applications/<id>/cv.md` on a fictional CV writes `applications/<id>/cv.html`, a single file with its styles inline that opens offline and prints to at most two A4 pages for a two-page markdown CV.

**Acceptance Scenarios**:

1. **Given** `applications/<id>/cv.md` and no pandoc, **When** the agent follows the skill, **Then** the agent runs `clanker cv html`, and the skill tells the person to open `cv.html` and save it as PDF.
2. **Given** pandoc is installed, **When** the agent follows the skill, **Then** it keeps producing `cv.pdf` with pandoc.

### Edge Cases

- A form question with no text of its own (a bare file field): its id and kind are still listed, with the field name as text.
- Long option lists (countries, nationalities): all options are listed, never truncated.
- The demographic or compliance block of a Greenhouse form: listed as questions, marked as such, so the skill can answer them from `profile.md` ("prefer not to say").
- The ATS answers but has no form for the posting: an empty list and a warning, not an error.
- Text in a question meant for agents but hidden from people (help text, option labels): scanned like the visible text.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: `clanker job form <id> [--json]` MUST read the application form of a job on Ashby or Greenhouse and print its questions in order: id, text, help text, kind, options, required, and the section they belong to when the form has sections. It writes nothing.
- **FR-002**: For any other site, or a form clanker cannot parse, it MUST exit 1 with a reason in JSON (`unsupported`, `closed`, `failed`) and print no questions.
- **FR-003**: The trap detection MUST flag sentences that ban AI or AI-generated content in the person's application ("the use of AI ... will disqualify", "use only my own words", "applications written with AI will be rejected"), in postings and in forms, without flagging AI as a job topic. Today's patterns stay.
- **FR-004**: `clanker job form` MUST report `agent_trap` for the form text it read, as `job fetch` does.
- **FR-005**: The job-apply skill MUST use `clanker job form <id> --json` to list the questions of a supported job, keep the browser for other sites, and apply the AI-instructions stop to a non-empty `agent_trap` from the form.
- **FR-006**: `clanker cv html <file.md>` MUST write a self-contained HTML file next to the markdown file (same name, `.html`), with print styles inline, no external resource and no script. It refuses a path outside the workspace. The job-apply skill MUST use it when pandoc is missing.
- **FR-007**: Lever forms are out of scope: `job form` reports Lever jobs as `unsupported`.

### Key Entities

- **Form question**: id, text, help text, kind, options, required, section. Read from the ATS, never stored by clanker.

## Success Criteria *(mandatory)*

- **SC-001**: Preparing an application for a job on a supported ATS needs no browser to read the form.
- **SC-002**: Every real form checked on 2026-12-10 that bans AI yields a non-empty `agent_trap`, and none of the forms or postings in the person's workspace gains a false positive (checked by hand on a copy).
- **SC-003**: `job form` answers in under 5 seconds per job.
- **SC-004**: Without pandoc, the person gets a CV file in the application folder at the end of the prepare workflow.

## Assumptions

- Ashby forms come from the public endpoint the job page itself calls (not documented by Ashby); Greenhouse forms from the public job board API with questions. The plan's research confirms each and records what breaks if it changes.
- Filling or submitting forms stays out of scope: the person submits (constitution I).
- Tests use fictional companies and forms served by local stand-ins; no real form is committed.
