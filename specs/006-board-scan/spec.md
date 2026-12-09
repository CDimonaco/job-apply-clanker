# Feature Specification: scan company job boards

**Feature Branch**: `006-board-scan`

**Created**: 2026-12-09

**Status**: Draft

**Input**: The first real search (2026-12-09) saved 4 postings out of about 40 opened, and missed new postings at the companies the person already follows. The tracker that started the project was built differently: a list of companies, and every open posting read from their boards. Bring that method into clanker, and fix what the run showed.

## Clarifications

### Session 2026-12-09

- Q: Why did the search miss the companies of the old tracker? A: The brief told the scout to prefer new companies, and web search returns stale links. The fix: clanker reads whole boards; the agent finds new companies and adds their boards.
- Q: Where is the list of boards? A: Every job on a supported ATS already names its board, so the workspace knows those boards. Others go in `boards.txt`, one link per line, which the person can read and edit.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - New postings at companies I follow (Priority: P1)

**Independent Test**: on a workspace with jobs at three boards served by a local stand-in, `clanker board scan --json` lists exactly the open postings that are not in the workspace.

**Acceptance Scenarios**:

1. **Given** jobs on Ashby, Greenhouse and Lever boards, **When** the agent runs `clanker board scan`, **Then** it gets every open posting of those boards that the workspace does not have, with title, place, remote and link.
2. **Given** `--country IT`, **When** it scans, **Then** only postings whose places include Italy, the EU, EMEA or everywhere are listed.
3. **Given** a board that fails, **When** it scans, **Then** the others are still listed and the failure is reported.

### User Story 2 - Add the board of a company the agent found (Priority: P1)

**Acceptance Scenarios**:

1. **Given** a link to a board or to a posting on it, **When** the agent runs `clanker board add <link>`, **Then** clanker checks the board answers and writes it to `boards.txt` once.
2. **Given** a link that is not a supported board, or a board that does not exist, **When** added, **Then** it is refused and nothing is written.

### User Story 3 - The scout reads before it saves, and places are right (Priority: P1)

**Acceptance Scenarios**:

1. **Given** a posting the agent cannot read with its own tools (a page built by JavaScript), **When** it is on a supported ATS, **Then** the agent saves the link, reads it with `clanker job show`, and if it does not fit marks it `DISCARDED` with a note saying the scout dropped it.
2. **Given** an Ashby posting whose location says "EMEA" and whose address is the company's office in another country, **When** clanker reads it, **Then** the job's places are EMEA, not the office's country.

## Requirements *(mandatory)*

- **FR-001**: `clanker board scan [--country XX] [--board <id>]...` MUST read the boards named by the jobs and by `boards.txt`, and list the open postings not in the workspace (any status, discarded included). It writes nothing.
- **FR-002**: `clanker board add <link>` MUST accept a board or posting link of Ashby, Greenhouse or Lever, check the board with one request, and add it to `boards.txt` if missing.
- **FR-003**: `clanker board list` MUST list the known boards and where each comes from (jobs, `boards.txt`).
- **FR-004**: Location text that maps to places MUST win over a postal address; the address is used only when the text maps to nothing.
- **FR-005**: The job-search skill MUST search known boards first, then look for new companies and add their boards, then search the rest of the web; and MUST save ATS links before judging them when it cannot read the page.

## Success Criteria *(mandatory)*

- **SC-001**: On the person's real workspace, a scan of all known boards finishes in under 1 minute.
- **SC-002**: A second real search finds new postings at companies the person already follows, if they exist.

## Assumptions

- Out of scope: boards on Workday or own career sites; scheduled scans; showing boards in the web page.
