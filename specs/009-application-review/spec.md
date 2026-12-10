# Feature Specification: application review in the browser

**Feature Branch**: `009-application-review`

**Created**: 2026-12-10

**Status**: Draft

**Input**: Today the job-apply skill prepares `applications/<id>/` and then shows the CV diff and the answers in the chat, and the person reviews them there. The person wants to do the whole flow from the web UI as well as from the agent: this feature is the first part. The agent prepares the application and waits; the person reviews it in the browser, fills in or fixes the answers, and approves or asks for changes; the agent picks the decision up from the event log. The person can also upload the base CV from the UI. Starting an application from the UI (the Apply button) is a later feature.

## Clarifications

### Session 2026-12-10

- Q: Who starts an application? A: The agent, when the person asks in the chat. The Apply button in the UI comes later.
- Q: What does the review page show? A: The diff of the tailored CV against the base CV, a preview of the printable CV, and the answers as an editable form with their source, empty required questions highlighted.
- Q: Can the person edit the CV in the review page? A: No. CV changes go through Request changes; the agent edits `cv.md`. Only answers are edited in the page.
- Q: What does Approve do? A: Saves the answers the person changed (marked as the person's), records the approval and tells the agent. It sends nothing: the person still submits the form in their own browser, and APPLIED is recorded only when they say they submitted.
- Q: How is the person told the review is ready? A: The agent says so in the chat with the link. No system notification.
- Q: Base CV from the UI? A: Yes. A markdown file becomes the base CV directly; a Word or PDF file is stored as is and the agent proposes the faithful markdown conversion, as today. The previous base CV is kept, never overwritten silently.
- Q: Jobs with instructions for AI agents or AI bans? A: Unchanged: the agent stops before preparing, so no review exists for them.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Review a prepared application in the browser (Priority: P1)

The agent has prepared an application and gives the person a link. The person opens it and sees what the agent changed in the CV, how the CV will look when printed, and every form answer with where it came from. Required questions the agent could not answer stand out.

**Why this priority**: reviewing in a chat is the weakest step of the flow today: a long diff and twenty answers in a terminal are hard to check.

**Independent Test**: with a fictional workspace holding `cv/base.md` and `applications/<id>/` (cv.md, cv.html, answers.yaml with one empty required question), the review page shows the diff, the preview, every answer with its source, and the empty required question highlighted.

**Acceptance Scenarios**:

1. **Given** a prepared application, **When** the person opens its review page, **Then** they see the line diff of `cv.md` against the base CV (added, removed and unchanged lines told apart), the printable CV, and the answers in form order.
2. **Given** an answer with source `profile`, `cv`, `agent` or `person`, **When** shown, **Then** its source is visible next to it.
3. **Given** a required question with an empty answer, **When** shown, **Then** it is highlighted and the page says how many required answers are missing.
4. **Given** questions of kind text, textarea, choice, multichoice and boolean, **When** shown, **Then** each is an input of the matching kind with the current answer filled in; a file question shows which file to upload and is not editable.
5. **Given** an application folder without `cv.html` or without `answers.yaml`, **When** the page opens, **Then** the missing part says it has not been prepared, and the rest is shown.
6. **Given** a job that is not ready for review (no application, or the agent still drafting), **When** the page opens, **Then** it says so and shows nothing to approve.

---

### User Story 2 - Approve or ask for changes, and the agent follows (Priority: P1)

The person approves the application or asks for changes with a comment. The agent, waiting since it prepared the application, wakes up: on approval it tells the person to submit; on changes it edits the files, marks the application ready again and waits for the next decision.

**Why this priority**: without the decision going back to the agent, the review page is only a viewer.

**Independent Test**: with the agent replaced by CLI commands, marking a fictional application ready, approving it in the page and reading `clanker events` gives one approval event, the edited answers saved with source `person`, and the application state approved; requesting changes instead gives one changes event with the comment.

**Acceptance Scenarios**:

1. **Given** a ready application with every required answer filled, **When** the person clicks Approve, **Then** the answers they changed are saved with source `person`, the application state becomes approved, and an approval event is recorded.
2. **Given** a required answer still empty, **When** the person looks at Approve, **Then** it is disabled; the server also refuses an approval with a required answer empty, and nothing is written.
3. **Given** a ready application, **When** the person writes a comment and clicks Request changes, **Then** the answers they changed are saved, the state becomes changes requested with the comment, and a changes event carrying the comment is recorded. An empty comment is refused.
4. **Given** the agent waiting for events, **When** an approval arrives for its job, **Then** it tells the person the application is approved and that they submit it themselves; it does not record APPLIED.
5. **Given** the agent waiting, **When** a changes request arrives, **Then** it edits the application from the comment, marks it ready again, tells the person, and waits again.
6. **Given** an application that is not ready (drafting, approved, changes requested), **When** an approval or a changes request reaches the server, **Then** it is refused and nothing is written.
7. **Given** the person says they submitted, **When** the agent records APPLIED, **Then** the application state becomes submitted.

---

### User Story 3 - Upload the base CV from the UI (Priority: P2)

The person uploads their CV from the browser instead of copying a file into the workspace. They see which base CV is current and whether its markdown version is up to date.

**Why this priority**: setting up the workspace from the UI is part of doing the whole flow from the browser; the base CV is the first thing an application needs.

**Independent Test**: uploading a fictional `.md` CV makes it `cv/base.md` and moves the old one to the previous folder; uploading a `.docx` stores `cv/base.docx`, records the event, and the page warns that the markdown version is older.

**Acceptance Scenarios**:

1. **Given** the CV page, **When** the person picks or drops a `.md` file, **Then** it becomes the base CV in markdown, and the page shows its text.
2. **Given** a `.docx` or `.pdf` file, **When** uploaded, **Then** it is stored as the base CV in that format, a base CV event is recorded, and the page says the agent will propose a markdown version.
3. **Given** a base CV of the same kind already present, **When** a new one is uploaded, **Then** the old file is kept in the previous folder with the date and time in its name.
4. **Given** `base.md` older than `base.docx` or `base.pdf`, **When** the page opens, **Then** it warns that the markdown version may be out of date and that the agent should convert the new file.
5. **Given** a file of another type, larger than 10 MB, or whose content does not match its extension, **When** uploaded, **Then** it is refused with the reason and nothing is written.
6. **Given** the agent sees the base CV event at its next session, **When** the base CV is a Word or PDF file newer than `base.md`, **Then** it proposes the faithful conversion as the skill already says.

---

### User Story 4 - See where each application stands (Priority: P2)

In the job list and on the job page the person sees which applications are being drafted, ready for review, approved or waiting for changes, with a link to the review.

**Why this priority**: the person needs to find the applications waiting for them without asking the agent.

**Independent Test**: fictional jobs in each application state show the matching label in the list and on the job page; a ready one links to its review page.

**Acceptance Scenarios**:

1. **Given** a job whose application is ready, **When** the list shows it, **Then** the row has a "ready for review" label linking to the review page.
2. **Given** drafting, approved or changes requested, **When** shown, **Then** the label says so; a job without an application shows nothing.
3. **Given** the agent marks an application ready while the list is open, **When** the job file changes, **Then** the label appears within 2 seconds.

### Edge Cases

- `answers.yaml` that cannot be parsed: the page says so and shows no form; Approve and Request changes are not offered.
- An answer edited in the page is identical to the agent's: not changed, keeps its source.
- A question with an answer chosen outside its options (agent mistake, like a list for a single choice): shown as is with a warning, and the person must pick a valid option before approving.
- The agent changes `answers.yaml` while the page is open: the page shows the newer version on the next refresh and refuses a save based on the older one, so neither side's edits are lost silently.
- The base CV is missing: the diff says there is nothing to compare with.
- Very long CV diff: shown in full, scrollable.
- The printable CV contains active content: it is shown isolated, without scripts and without access to the UI.
- Uploading while a previous base CV of another kind exists (`.docx` present, `.md` uploaded): both stay; `base.md` is the source of truth as today.

## Requirements *(mandatory)*

### Functional Requirements

**Review page**

- **FR-001**: Each job MUST have a review page showing the line diff of `applications/<id>/cv.md` against `cv/base.md`, the printable `cv.html` isolated from the UI, and every question of `answers.yaml` in order with its kind, options, required flag, answer and source.
- **FR-002**: Inputs MUST match the question kind (text, textarea, choice, multichoice, boolean); file questions are shown read-only.
- **FR-003**: Empty required answers MUST be highlighted and counted; Approve MUST be disabled while any is empty or invalid.
- **FR-004**: The review page MUST offer Approve and Request changes only when the application state is ready.

**Decisions**

- **FR-005**: Approve MUST save the changed answers with source `person`, set the application state to approved and append an `apply.approved` event, in one operation under the workspace lock; the server MUST refuse it when a required answer is empty or a choice answer is not one of its options.
- **FR-006**: Request changes MUST require a non-empty comment (one paragraph, at most 2000 characters), save the changed answers with source `person`, set the state to changes requested with the comment as feedback and append an `apply.changes_requested` event with the feedback, in one operation.
- **FR-007**: A decision on an application that is not ready, or based on an `answers.yaml` that changed since the page loaded it, MUST be refused with a message; nothing is written.
- **FR-008**: Approving sends nothing to the company and does not change the job status.

**Agent side**

- **FR-009**: The agent MUST be able to set the application state to drafting, ready and manual through a clanker command that validates the transition and records it; jobs are never edited by hand (constitution III).
- **FR-010**: Recording APPLIED (from the CLI or the UI) for a job with an application in any state but manual MUST set the application state to submitted.
- **FR-011**: The job-apply skill MUST, after preparing the files, mark the application ready, give the person the review link, wait for events with `clanker events --wait`, and act on `apply.approved` and `apply.changes_requested` for that job as in User Story 2. The chat review stays available when the person does not use the UI.

**Base CV**

- **FR-012**: A CV page MUST let the person upload a base CV (`.md`, `.docx`, `.pdf`, at most 10 MB) by picking or dropping a file; the content MUST be checked against the extension (markdown is UTF-8 text, docx a zip with a Word document, pdf starting with the PDF signature).
- **FR-013**: An upload MUST replace `cv/base.<ext>` atomically, after moving the previous file of the same kind to `cv/previous/base-<date-time>.<ext>`, and append a `cv.base_updated` event with the kind.
- **FR-014**: The CV page MUST show the current base files with their dates, the text of `base.md`, and a warning when `base.md` is older than `base.docx` or `base.pdf`.

**Application state**

- **FR-015**: The job list and the job page MUST show the application state (drafting, ready for review, approved, changes requested, manual) with a link to the review page.

**Unchanged and security**

- **FR-016**: Every new page and request MUST follow the 002 rules (loopback, session, Host and Origin checks, id validation, escaping); uploads and decisions are POST requests under the Origin check.
- **FR-017**: Files under `applications/<id>/` MUST be served only for the review page, only `cv.html`, only for a valid id, never by a path taken from the request.
- **FR-018**: Jobs with `agent_trap` keep the AI-instructions stop; the agent never marks them ready.

### Key Entities

- **Application state**: the `apply` block of the job file (state, requested_at, feedback), already in the format; states drafting, ready, approved, changes_requested, submitted, manual.
- **Answers**: `applications/<id>/answers.yaml` as today; the page edits `answer` and sets `by: person` on the answers the person changed.
- **Base CV**: `cv/base.md`, `cv/base.docx`, `cv/base.pdf`; older versions in `cv/previous/`.
- **Events**: `apply.approved`, `apply.changes_requested` (with `feedback`), `cv.base_updated` (with the kind), as designed in `docs/design.md`.

## Success Criteria *(mandatory)*

- **SC-001**: An application prepared by the agent can be reviewed and approved without reading anything in the chat except the link.
- **SC-002**: The agent reacts to a decision within 2 seconds of the click while it is waiting.
- **SC-003**: No answer the person typed in the review page is lost: every save is either written or refused with a message, never dropped.
- **SC-004**: No upload ever deletes a previous base CV.
- **SC-005**: The person can set up the base CV from the UI alone, with the agent only converting Word or PDF files.

## Assumptions

- The person reviews one application at a time; concurrent edits are guarded (FR-007) but not merged.
- Converting Word and PDF to markdown stays the agent's work: the binary does not interpret documents (constitution II).
- `cv.html` is produced by `clanker cv html` (feature 007) or pandoc; when only `cv.pdf` exists the preview says to open the PDF.
- The Apply button, starting an application from the UI, and a status change to APPLIED from the review page are later features.
- Fixtures and examples use fictional companies and people only.
