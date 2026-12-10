# Feature Specification: job list UI

**Feature Branch**: `008-job-list-ui`

**Created**: 2026-12-10

**Status**: Draft

**Input**: The web UI from feature 002 shows three columns (company, role, status) and nothing else. With about 200 jobs in a real workspace the person cannot see where a job is, what it pays, whether the posting is still open or why a job was discarded, and cannot search. The design in `docs/design.md` also still describes commands that do not exist (`cv render`, `apply start|ready`). This feature makes the UI the place where the person looks at their jobs. Agent interaction from the browser (reviewing a prepared application) is feature 009.

## Clarifications

### Session 2026-12-10

- Q: Which columns? A: Company, Role, Location, Pay, Status, Updated (date of the last history entry). No id column.
- Q: How are discarded jobs handled? A: Hidden by default, a "show discarded" toggle shows them with their reason. Discarding from the UI requires a reason.
- Q: Job details in a dialog or a page? A: A page of its own per job.
- Q: Search? A: A fuzzy search over company, title, locations and history notes, combined with the other filters. The posting text is not searched.
- Q: Does the UI talk to the agent? A: Only as today: a status change made in the UI is recorded as a `status.changed` event. The review loop with the agent (approve, request changes) is feature 009.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See the jobs at a glance (Priority: P1)

The person opens the UI and sees every job with where it is, what it pays, its status and when it last changed. Closed postings are recognizable. They can open the original posting in one click.

**Why this priority**: it is what the UI is for; today the person goes back to the terminal to see anything beyond the status.

**Independent Test**: with a workspace of fictional jobs (open, closed, with and without pay, with one and with five locations), the main page shows each column as described and the posting link opens the job's URL in a new tab.

**Acceptance Scenarios**:

1. **Given** a job with locations IT, DE, FR, ES and NL, **When** the page shows it, **Then** the Location cell reads "IT, DE +3" and its tooltip lists all five.
2. **Given** a job whose location is a region (EU, EMEA, AMER, GLOBAL), **When** the page shows it, **Then** the region is shown as is.
3. **Given** a job with pay text "€90k–€110k", **When** the page shows it, **Then** the Pay cell shows that text unchanged; a job without pay shows an empty cell.
4. **Given** a closed job and "open only" turned off, **When** the page shows it, **Then** the row is greyed and carries a "closed" label.
5. **Given** any row, **When** the person clicks the posting icon next to the role, **Then** the posting URL opens in a new tab; **When** they click the role, **Then** the job page opens.
6. **Given** any column header, **When** the person clicks it, **Then** rows sort by that column, and a second click reverses the order.

---

### User Story 2 - Find a job (Priority: P1)

The person narrows the list by status, country, company and open postings, and types a few letters to find a job by company, title, place or something written in its notes.

**Why this priority**: with 200 jobs, finding one is the most frequent action after looking.

**Independent Test**: in a fictional workspace, each filter alone and all of them together show exactly the expected rows; typing "cbdt" finds "Cobalt Data" and ranks it above weaker matches.

**Acceptance Scenarios**:

1. **Given** the page first opens, **When** no filter has been touched, **Then** "open only" is on and discarded jobs are hidden.
2. **Given** a status filter with APPLIED and IN_PROGRESS selected, **When** applied, **Then** only jobs in those statuses are shown.
3. **Given** a country filter set to DE, **When** applied, **Then** jobs located in DE, EU, EMEA or GLOBAL are shown, the same rows `clanker job list --country DE` returns; set to EU, jobs in EU member countries, EU and GLOBAL are shown.
4. **Given** the search "tidwtr", **When** typed, **Then** jobs at Tidewater are shown, ordered by how well they match; while the search is non-empty the match order replaces the column sort, and clearing it restores the sort.
5. **Given** a job whose history note says "recruiter call with Sam", **When** the person searches "sam call", **Then** the job is found.
6. **Given** filters and search set, **When** the person opens a job page and comes back, or reloads, **Then** the same filters, search and sort are in place.
7. **Given** filters that match nothing, **When** applied, **Then** the page says no job matches and offers to clear the filters.

---

### User Story 3 - Discarded jobs and why (Priority: P2)

The person checks what they discarded and why, and records a reason whenever they discard from the UI.

**Why this priority**: the reason is what later searches and the person's memory rely on; without it a discarded job is a dead end.

**Independent Test**: turning the toggle on shows the fictional discarded jobs with the note of their last DISCARDED entry; trying to discard with an empty note is refused.

**Acceptance Scenarios**:

1. **Given** "show discarded" on, **When** the page shows a discarded job, **Then** the row shows the reason: the note of the last history entry with status DISCARDED.
2. **Given** a discarded job with no note, **When** shown, **Then** the reason reads "no reason recorded".
3. **Given** the person picks DISCARDED in a status dropdown, **When** the dialog opens, **Then** the note is required and Confirm is disabled until it has text; the server also refuses an empty reason.
4. **Given** any other target status, **When** the dialog opens, **Then** the note stays optional, as today.

---

### User Story 4 - One job in full (Priority: P2)

The person opens a job and reads everything clanker knows about it: details, history, the posting, and which application files exist.

**Why this priority**: today this needs `clanker job show` in a terminal.

**Independent Test**: the page of a fictional job shows its header, history in order, posting text and the names of the files in its application folder.

**Acceptance Scenarios**:

1. **Given** a job, **When** its page opens, **Then** it shows company, title, all locations, pay, a link to the posting, the closed flag and the `agent_trap` text when set.
2. **Given** a job with history, **When** its page opens, **Then** every entry is listed with date, status and note, oldest first.
3. **Given** a job with posting text, **When** its page opens, **Then** the text is shown as plain text: links, markup and scripts in it are not active.
4. **Given** `applications/<id>/` with `cv.md` and `answers.yaml`, **When** the page opens, **Then** the two file names are listed; with no folder, the section says no application has been prepared.
5. **Given** the job page, **When** the person changes the status there, **Then** the same dialog and rules apply as on the main page.
6. **Given** the job file changes on disk (for example the agent records a note), **When** the page is open, **Then** the page shows the change within 2 seconds.
7. **Given** an id that does not exist or a file that cannot be read, **When** its page is requested, **Then** the page says so and links back to the list.

### Edge Cases

- A job with no locations: empty Location cell, and the country filter never matches it (as `job list --country`).
- A job with one or two locations: shown in full, no "+N".
- A very long pay text or title: cut with an ellipsis in the table, full text in the tooltip and on the job page.
- A job that changes while filtered (status moves to DISCARDED, posting becomes closed): the row leaves or enters the view according to the active filters, without a reload.
- A job file that cannot be read: still counted in the "could not be read" notice, not listed, its page says it cannot be read.
- History notes and posting text containing markup or script: shown as text, never executed (FR-007 of 002 stays).
- Updated for a job with an empty history: empty cell, sorted last.

## Requirements *(mandatory)*

### Functional Requirements

**Main page**

- **FR-001**: The main page MUST show the columns Company, Role, Location, Pay, Status and Updated, and no id column.
- **FR-002**: Location MUST show the first two locations followed by "+N" for the rest, with the full list in a tooltip; regions are shown as they are.
- **FR-003**: Pay MUST show the job's pay text unchanged.
- **FR-004**: Updated MUST show the date of the last history entry.
- **FR-005**: The role MUST link to the job page; an icon next to it MUST open the posting URL in a new tab without giving the opened page access to the UI.
- **FR-006**: Closed jobs MUST be greyed and labelled "closed" when shown.
- **FR-007**: Every column MUST be sortable ascending and descending; Pay sorts as text; the default order is that of `clanker job list`.

**Filters and search**

- **FR-008**: The page MUST offer filters for status (several at once), country, company and "open only", and a search box. Active filters and search MUST combine (a job is shown only if it passes all).
- **FR-009**: The country filter MUST select the same jobs as `clanker job list --country` for the same value, region membership included.
- **FR-010**: The search MUST match the typed characters in order, not necessarily adjacent and ignoring case and accents, against company, title, locations and history notes; words separated by spaces MUST each match somewhere in the job. Results MUST be ordered by match quality (adjacent characters and word starts rank higher). The posting text is not searched.
- **FR-011**: "Open only" MUST be on and discarded jobs hidden when the page opens without saved state.
- **FR-012**: Filters, search and sort MUST survive a reload and the way back from a job page, and MUST be shareable as a link to the same local UI.
- **FR-013**: Filtering and search MUST happen in the page, without a request to the server per keystroke.

**Discarded jobs**

- **FR-014**: A "show discarded" toggle MUST show discarded jobs with their reason: the note of the last DISCARDED history entry, or "no reason recorded".
- **FR-015**: A change to DISCARDED from the UI MUST require a non-empty note, enforced by the dialog and by the server; the note limits of 002 stay. Changes to other statuses keep the optional note.

**Job page**

- **FR-016**: Each job MUST have its own page showing company, title, all locations, pay, posting link, closed flag, `agent_trap` text when set, the full history oldest first, and the posting text as plain text.
- **FR-017**: The job page MUST list the names of the files in `applications/<id>/` when that folder exists. It MUST NOT serve their contents and MUST NOT list anything outside that folder.
- **FR-018**: The job page MUST offer the status change with the same dialog, rules and event as the main page.
- **FR-019**: The job page MUST update within 2 seconds when its job file changes, like the main page (002 FR-015, FR-016).
- **FR-020**: A job page for an unknown or unreadable id MUST say so and link to the list; ids are validated as in 002 FR-005.

**Unchanged and out of scope**

- **FR-021**: The security rules of 002 (loopback, secret, session, Host and Origin checks, escaping) MUST apply to every new page and request.
- **FR-022**: Status changes from the UI MUST keep emitting `status.changed` exactly as in 002; this feature adds no event type.
- **FR-023**: The Apply button, the base CV window, the review window and the `apply.*` events are out of scope (feature 009).
- **FR-024**: `docs/design.md` MUST be brought in line with what exists: the UI section describes this feature, the CV section describes `clanker cv html`, and `cv render` and `apply start|ready` are moved to feature 009 or removed.

### Key Entities

- **Job row**: id, company, title, locations, pay text, status, closed, date of the last history entry, discard reason. Built from the job file; nothing new is stored.
- **View state**: active filters, search text, sort column and direction, discarded toggle. Kept in the page address, never in the workspace.

## Success Criteria *(mandatory)*

- **SC-001**: With 250 jobs, every filter change and every keystroke in the search updates the list in under 100 ms on the person's laptop.
- **SC-002**: The person finds a known job from the main page in under 10 seconds by typing part of the company or title.
- **SC-003**: For every country value, the UI shows the same set of jobs as `clanker job list --country` (checked by a test on a fictional workspace that covers each region).
- **SC-004**: No discard made from the UI after this feature has an empty reason.
- **SC-005**: Everything `clanker job show` prints about a job, except the raw frontmatter, is visible on its job page.

## Assumptions

- The workspace holds a few hundred jobs at most, so the whole list is sent to the page once and filtered there.
- The posting text is shown as plain text rather than rendered markdown: it is untrusted data, and plain text needs no sanitizer.
- The region membership used by `--country` is reused, not reimplemented with different rules; how the page gets it is a plan decision.
- Opening application files from the job page (for example `cv.html`) waits for feature 009, which needs them for the review window.
- The stack is fixed by the constitution (server-rendered partial templates, vanilla ES modules, no framework, no new dependency). Fixtures and examples use fictional companies only.
