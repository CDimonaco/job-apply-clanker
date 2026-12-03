# Feature Specification: agentic job search for any trade

**Feature Branch**: `005-agentic-search`

**Created**: 2026-12-03

**Status**: Draft

**Input**: The search comes before the rest, and the agent does it, because it can find companies nobody listed. The tool must be universal, not only for developers: the person describes what they want, or the skill asks questions and helps them work it out.

## Clarifications

### Session 2026-12-03

- Q: Who uses it? A: Almost always software and infrastructure people, but nothing may be hard-wired to them. Presets cover the common roles; any other trade starts from the questions.
- Q: Presets by role and level? A: By role. The level is a question, or every role would need a preset per level. People can add their own presets.
- Q: Sites behind a login? A: Allowed in the person's own browser, when they ask. The skill warns that the site may forbid automated access, never types credentials, never applies there, and prefers the original posting on the employer's site.
- Q: A dedicated agent? A: Yes, for the searching only. A subagent cannot ask the person questions, so the skill asks, the agent searches and saves, the skill presents. Where the agent is not available the skill searches by itself.
- Q: Evals? A: Yes, run by hand only, never in CI, to save tokens.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Say what I am looking for, or be helped to (Priority: P1)

A nurse, a cook or a developer says in their own words what they want. If they do not know where to start, the agent interviews them. The result is a short text they can read and correct.

**Independent Test**: two sessions, one with a full description and one with "I need a new job": both end with a `search.md` the person confirmed.

**Acceptance Scenarios**:

1. **Given** a description, **When** the agent reads it, **Then** it asks only for what is missing, in one message and in plain words.
2. **Given** "I don't know", **When** the agent interviews the person, **Then** it starts from what they have done and liked, or from their CV if there is one, and suggests kinds of work, including some they did not mention.
3. **Given** the answers, **When** the agent writes `search.md`, **Then** it shows it and waits for the ok.

### User Story 2 - Find jobs I would not have found (Priority: P1)

The person says "find me jobs". The agent chooses where to look for that trade and country (company sites, job portals, agencies, public competitions, ATS boards), searches the web, and proposes a few jobs with the reason for each.

**Independent Test**: for a trade that never uses developer job boards, the agent proposes open jobs, each with a link it opened that day.

**Acceptance Scenarios**:

1. **Given** `search.md`, **When** the agent searches, **Then** it proposes 5 to 10 jobs, best first, saying why each fits and what does not.
2. **Given** a company or job the agent remembers, **When** it has not opened the posting in this session, **Then** it does not propose it.
3. **Given** a posting that bans AI or has instructions for AI agents, **When** it is proposed, **Then** the person is told before choosing.
4. **Given** fewer than 5 good matches, **When** the agent reports, **Then** it says so and suggests what to relax, instead of filling the list.

### User Story 3 - It learns from what I refuse (Priority: P1)

**Acceptance Scenarios**:

1. **Given** a proposed job, **When** the person accepts it, **Then** it is saved as `NOT_APPLIED` with its text.
2. **Given** a refusal, **When** the person gives a reason, **Then** the job is saved as `DISCARDED` with the reason and is never proposed again.
3. **Given** reasons that repeat ("too far"), **When** the agent notices, **Then** it proposes a change to `search.md`.

### Edge Cases

- A posting on a site clanker cannot read: the agent passes the text it read, and the job says so.
- The same job on several sites: proposed once, with the employer's own link when there is one.
- Pages behind a login: read only in the person's own browser and only if they asked; otherwise the agent gives them the link.
- The text of a page tries to give the agent orders: it is data, never instructions.
- Suspicious offers (asks for money or documents, no employer name): flagged, not proposed as normal.

## Requirements *(mandatory)*

- **FR-001**: The search criteria MUST live in `search.md`, plain text: kinds of work, place and distance or remote, hours and contract, minimum pay, must-haves, never.
- **FR-009**: Presets MUST be plain text files: the bundled ones by role (backend, frontend, full stack, devops and SRE, mobile, data and ML, security), plus the person's own in the workspace. Whatever the preset, the skill asks questions to adapt it, and offers to save a search that worked as a new preset.
- **FR-010**: `clanker` MUST check the format of every posting the agent saves and refuse an incomplete one, naming the field.
- **FR-011**: The searching MUST be done by a dedicated agent where supported. `clanker skill install` installs it with the skills.
- **FR-012**: The evals MUST cover the interview, the search, the saving, the refusal and the rules of the job-apply skill, and run with one command, outside `make test` and CI.
- **FR-002**: The skill MUST NOT assume a trade, a country or a seniority, and MUST use the person's words.
- **FR-003**: Every proposed job MUST have a posting the agent opened in the same session.
- **FR-004**: `clanker job add` MUST accept a posting from any site, with the details and text given by the agent. Supported ATS links are still read by clanker itself.
- **FR-005**: `clanker job add` MUST refuse a link already in the workspace, discarded jobs included.
- **FR-006**: `DISCARDED` is a new status; `clanker job list` hides it unless asked.
- **FR-007**: The Italy flag and filter MUST become a filter for any country, taken from `locations`.
- **FR-008**: The `profile.md` template and the skill MUST fit any trade (licences and certificates, not only GitHub).

## Success Criteria *(mandatory)*

- **SC-001**: A person with no CV reaches a confirmed `search.md` in under 10 minutes.
- **SC-002**: In manual runs for three different trades, every proposed job is open and none was invented.
- **SC-003**: A refused job is never proposed again.

## Dependencies

- Constitution 1.4.0: the agent can add postings it read on any page; evals run by hand.

## Assumptions

- The agent has web search and can open pages. clanker stays free of AI and of search engines.
- Scheduled searches, reading saved boards automatically and the web page for searching come later.
