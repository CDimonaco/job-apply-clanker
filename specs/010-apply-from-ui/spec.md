# Feature Specification: start an application from the UI

**Feature Branch**: `010-apply-from-ui`

**Created**: 2026-12-10

**Status**: Draft

**Input**: Feature 009 lets the person review and decide in the browser, but an application still starts in the chat. The person wants the whole flow doable from the web UI: press Apply on a job, have the agent prepare it, review it, decide. The binary does no AI work (constitution II), so a listening agent picks the request up. This feature adds the Apply button, a listening mode for the agent, and a sign in the UI that tells whether an agent is listening.

## Clarifications

### Session 2026-12-10

- Q: Where is the Apply button? A: On each row of the list and on the job page.
- Q: Which jobs can be applied to? A: NOT_APPLIED and SUGGESTED. On a SUGGESTED job, Apply also accepts it (status NOT_APPLIED). Disabled, with the reason, for a closed posting, a job with instructions for AI agents (applied to by hand), and a job whose application is already under way.
- Q: Can the person tell the agent something? A: Yes, an optional note with the request (for example what to stress), handed to the agent with the request.
- Q: Who picks the request up? A: The agent, in a listening mode the person starts once in the chat ("work from the UI"): it waits for events, prepares each requested application, marks it ready, and handles the review decisions in the same loop. At the start of any session the agent also picks up requests still waiting.
- Q: Several requests at once? A: Handled one at a time, in the order they were made.
- Q: How does the person know someone is listening? A: The UI shows whether an agent is waiting for events; when none is, it says how to start one.
- Q: Can a request be withdrawn? A: Yes, until the agent starts drafting it.
- Q: Can clanker start the agent itself? A: Not in this feature.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Ask for an application from the UI (Priority: P1)

The person finds a job in the list, presses Apply, optionally writes a note for the agent, and confirms. The row shows the request as waiting for the agent.

**Why this priority**: it is the step that is missing for the whole flow to happen in the browser.

**Independent Test**: in a fictional workspace, pressing Apply on a NOT_APPLIED job and confirming with a note gives an application state "requested", one `apply.requested` event carrying the note, and a "waiting for the agent" label on the row; the button is disabled with the reason on a closed job, a job with `agent_trap`, and a job already drafting.

**Acceptance Scenarios**:

1. **Given** a NOT_APPLIED job with no application under way, **When** the person presses Apply and confirms, **Then** the application state becomes requested, an `apply.requested` event is recorded with the note (empty when none), and the row and the job page show "waiting for the agent".
2. **Given** a SUGGESTED job, **When** the person applies, **Then** the job is also accepted: status NOT_APPLIED with a history note saying it was accepted to apply, recorded with the same request.
3. **Given** a closed posting, a job with instructions for AI agents, or an application already in any state, **When** the list shows it, **Then** Apply is disabled and its tooltip gives the reason.
4. **Given** a requested application not yet picked up, **When** the person withdraws it, **Then** the state returns to none, an `apply.withdrawn` event is recorded, and the label disappears.
5. **Given** the agent already started drafting, **When** the person tries to withdraw, **Then** it is refused with a message.

---

### User Story 2 - The agent works from the UI (Priority: P1)

The person tells the agent once, in the chat, to work from the UI. From then on the agent waits for events: each Apply request is prepared and marked ready, each review decision is acted on, without the person writing in the chat.

**Why this priority**: without a listening agent the button does nothing.

**Independent Test**: with the skill followed by hand (CLI commands only), the queue of requested applications is read in request order, each one moves requested, drafting, ready, and the note of the request reaches the agent.

**Acceptance Scenarios**:

1. **Given** the person says "work from the UI", **When** the agent starts listening, **Then** it first prepares any applications already requested, oldest first, then waits for events.
2. **Given** an `apply.requested` event, **When** the agent receives it, **Then** it moves the application to drafting, prepares it as the prepare workflow says (the AI-instructions stop included, which ends in the manual state), uses the request note as guidance, marks it ready, and says in the chat which job is ready.
3. **Given** several requests, **When** they arrive while the agent is busy, **Then** they are handled one after the other in request order, none is lost.
4. **Given** `apply.approved` or `apply.changes_requested`, **When** received in listening mode, **Then** the agent acts as feature 009 describes.
5. **Given** a session that starts without listening mode, **When** requested applications exist, **Then** the agent tells the person and offers to prepare them.
6. **Given** a requested application withdrawn before the agent got to it, **When** the agent reaches it, **Then** it skips it.

---

### User Story 3 - See whether an agent is listening (Priority: P2)

The UI shows at a glance whether an agent is waiting for events. When none is, it says how to start one, so pressing Apply never looks like it did nothing.

**Why this priority**: the button is useless, and confusing, when nobody listens.

**Independent Test**: while `clanker events --wait` runs in the fictional workspace, the list shows "agent listening"; after it ends (or its process dies), within a few seconds the list shows "no agent listening" with the instructions; the confirm dialog of Apply repeats the warning when no agent listens.

**Acceptance Scenarios**:

1. **Given** an agent waiting for events, **When** the person looks at the list or the job page, **Then** a status line says an agent is listening.
2. **Given** no agent waiting, **When** the page shows, **Then** the line says no agent is listening and how to start one; Apply stays enabled and its dialog says the request will wait for the next agent session.
3. **Given** the waiting process ends or is killed, **When** at most 5 seconds pass, **Then** the line changes, without a reload.

### Edge Cases

- A job whose application was submitted earlier: Apply stays disabled (the status is past NOT_APPLIED anyway).
- A job in manual state after an AI-instructions stop: disabled, reason "apply by hand".
- Apply pressed twice quickly, or in two tabs: the second request is refused; one event only.
- The job file changes between page load and the click (the agent drafted it from the chat): the request is refused with the current state.
- Note longer than the limit: refused in the dialog and by the server, as status notes (500 characters).
- A crashed listener leaves its marker behind: shown as not listening once its process is gone.
- Two listeners at once (two chat sessions): the UI says listening; the skill tells the agent to stop listening when another one already listens, so a request is not prepared twice.
- The agent picks a request whose posting closed meanwhile: the prepare workflow stops as today ("posting closed") and the application goes back to none with a note.

## Requirements *(mandatory)*

### Functional Requirements

**Apply request**

- **FR-001**: The list rows and the job page MUST offer Apply for jobs in status NOT_APPLIED or SUGGESTED whose application has no state, whose posting is open and whose `agent_trap` is empty; otherwise the control is disabled with the reason.
- **FR-002**: Apply MUST open a dialog with an optional note (one paragraph, at most 500 characters) and Confirm; Confirm sets the application state to requested, records the request time, stores the note, and appends an `apply.requested` event with the note, in one operation under the workspace lock. For a SUGGESTED job the same operation sets status NOT_APPLIED with a history entry.
- **FR-003**: The server MUST refuse a request the button would not allow (wrong status, closed, `agent_trap`, application already in a state), with a message; nothing written, no event.
- **FR-004**: The person MUST be able to withdraw a requested application; the state returns to none and an `apply.withdrawn` event is recorded. Withdrawing any other state is refused.

**Agent**

- **FR-005**: The agent MUST be able to list requested applications in request order with their notes through a clanker command, and move one from requested to drafting through `clanker apply state`.
- **FR-006**: The job-apply skill MUST describe a listening mode, started when the person asks to work from the UI: handle waiting requests oldest first, then wait for events and handle `apply.requested`, `apply.withdrawn`, `apply.approved` and `apply.changes_requested`, one application at a time, reporting in the chat what it did.
- **FR-007**: At session start the skill MUST mention requested applications that are waiting, and offer to prepare them or to enter listening mode.
- **FR-008**: When the prepare workflow stops for a closed posting, the agent MUST return the application to none with a note; for instructions to AI agents it ends in manual, as in 009.

**Listener sign**

- **FR-009**: While `clanker events --wait` waits, clanker MUST record that a listener is active (process id, start time) and remove the record when the wait ends; a record whose process is gone counts as absent.
- **FR-010**: The list and the job page MUST show whether an agent is listening and update within 5 seconds of a change, and say how to start one when none is.

**Unchanged and security**

- **FR-011**: Every new request follows the 002 rules (session, Host and Origin checks, id validation) and the 009 browser lessons (sibling labels, no native form submit, a real-browser pass before done).
- **FR-012**: The binary does not start an agent and does no AI work; preparing stays the agent's.

### Key Entities

- **Application state**: gains `requested` as a real state (set only by the UI), plus the request note and time in the `apply` block.
- **Events**: `apply.requested` (with `note`), `apply.withdrawn`.
- **Listener record**: `.clanker/listener.json` (process id, start time), present only while an agent waits.

## Success Criteria *(mandatory)*

- **SC-001**: With an agent listening, the person goes from Apply to a ready review without typing in the chat.
- **SC-002**: The agent starts drafting within 2 seconds of the request when it is idle and listening.
- **SC-003**: No request is lost or prepared twice, with requests made while the agent is busy or not running.
- **SC-004**: The person can always tell from the UI whether pressing Apply will be picked up now or later.

## Assumptions

- One person, one workspace; usually one listening agent.
- The listening agent runs in the person's own chat session (Claude Code or a compatible agent) and stays open while they work.
- The review flow, states and events of 009 stay as they are; `requested` was reserved in the format and becomes reachable.
- Fixtures use fictional companies and people only.
