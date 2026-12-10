# Research: job list UI

Every decision below is closed. The implementer follows them; a deviation found necessary is recorded at the end of this file with its reason.

## R1. Rows stay server-rendered; filtering is attributes plus `hidden`

**Decision**: the server keeps rendering each job as a `<tr>` with the `row` template (002 R-patterns, SSE patches send row HTML). Each row carries the data the page filters and sorts on as `data-*` attributes (see [data-model.md](data-model.md)). The page reads them into plain objects, computes the visible order with pure functions, then sets `hidden` on rows and reorders them in the `<tbody>`.

**Rationale**: no second representation of a job (JSON plus template), live patches keep working unchanged, html/template escapes every attribute.

**Alternatives**: a JSON endpoint rendered by JS (duplicates the template, needs a client-side escaping discipline); server-side filtering per request (FR-013 forbids a request per keystroke).

## R2. Country filter: the server expands locations, the page tests membership

**Decision**: new `place.Expand(locations []string) []string` returns every code a job covers: each location itself, plus the members of each region location, deduplicated and sorted. The row carries it as `data-covers` (space separated). The page shows a row for country `V` when `covers` contains `V` or `GLOBAL`. A job with no locations has empty `covers` and never matches.

This is equivalent to `place.Covers` by construction: `Covers(L, V)` is `L == V || L == "GLOBAL" || regions[L][V]`. A Go test checks the equivalence for every job location value (each ISO code and region) against every filter value (each ISO code and region).

**Rationale**: FR-009 and SC-003 need the exact `--country` semantics; one Go source of truth, one line of JS. Size: an EMEA job carries about 120 codes (~360 bytes); 250 such jobs stay under 100 KB.

**Alternatives**: shipping the region table as JSON and porting `Covers` to JS (two implementations that can drift); precomputing a per-country match list (larger and still needs the table).

**Filter options**: a `<select>` with "Any country", the four regions, then every ISO code with its English name from the `place` table, sorted by name. Rendered by the server once per page.

## R3. Fuzzy search, hand-written

**Decision**: `fuzzy.js` (pure, tested):

- `normalize(text)`: NFD, strip combining marks (`\p{M}`), lowercase.
- The query is normalized and split on whitespace into tokens. A job matches when every token matches its search text as a subsequence. The search text is company, title, locations and every history note joined with newlines, normalized; the server puts it in `data-search`.
- Score of one token: greedy left-to-right subsequence match; +1 per matched character, +3 when the character follows the previous matched one directly, +2 when it starts a word (start of text or after a non-letter, non-digit). The job score is the sum over tokens. Ties keep the current column sort.
- Empty query: every row matches, no score.

**Rationale**: about 30 lines, enough for "tidwtr" and "sam call"; no dependency (constitution V).

**Alternatives**: a library (new dependency for 30 lines); best-alignment dynamic programming (better ranking at more code; upgrade path if greedy ranks badly, marked with a `ponytail:` comment).

## R4. View state in the query string

**Decision**: `state.js` (pure, tested) parses and serializes the view state to `URLSearchParams`:

| Key | Value | Default (omitted) |
|---|---|---|
| `status` | comma-separated statuses | all |
| `country` | one code | any |
| `company` | company name as shown | any |
| `open` | `0` to show closed postings | on |
| `discarded` | `1` to show discarded jobs | off |
| `q` | search text | empty |
| `sort` | `company`, `role`, `location`, `pay`, `status`, `updated` | `company` |
| `dir` | `desc` | ascending |

Every change calls `history.replaceState` (no history entry per keystroke). On load the page parses `location.search`. Unknown keys and invalid values are ignored and fall back to the default. The server ignores the query string on `GET /`.

**Rationale**: FR-012 (reload, back from the job page, shareable link) with no storage; the back button restores the URL the list had.

## R5. One view function after every change

**Decision**: `view.js` exports a pure `computeView(rows, state)` returning the ordered ids of visible rows (filters, then fuzzy score when `q` is set, else column sort; the tie-breaker is company, title, id, as today). The DOM module calls it after page load, every filter change, every SSE patch, the resync, and a status change. `order.js` and its `insertIndex` are deleted: `upsertRow` replaces or appends, and the view reorders.

Sort keys: company and role lowercased; location the first location; pay the raw text lowercased (empty last); status the order of `job.Statuses`; updated the date string (empty last in both directions).

**Rationale**: one code path for ordering instead of insertion logic per sort; 250 rows sort in well under 10 ms (SC-001).

## R6. Discarded jobs are rendered, hidden by the view

**Decision**: `loadRows` and `buildPatch` stop dropping DISCARDED jobs; they are rendered like any row, with the reason under the role (`.reason`, "Discarded: <note>" or "Discarded: no reason recorded"). The view hides them unless `discarded=1`. The reason is the note of the last history entry whose status is DISCARDED.

## R7. Reason required when discarding from the UI

**Decision**: `handleStatus` returns 400 `{"error":"a reason is required to discard a job"}` when the target is DISCARDED and the normalized note is empty. In the dialog, `checkNote(text, required)` returns the error "A reason is required to discard a job." for an empty note when required, the label reads "Reason (required, up to 500 characters)", and Confirm stays disabled until valid. `clanker job status` on the CLI is unchanged.

## R8. Job page

**Decision**:

- `GET /jobs/{id}` renders `layout` with the job view. `layout` switches with `{{if .Job}}{{template "job-page" .Job}}{{else}}{{template "jobs" .}}{{end}}`; the status dialog stays in the layout.
- `GET /jobs/{id}/view` renders only the `job-view` fragment (the part inside the page window), for live refresh.
- New template file `job.html` with `job-page` and `job-view`.
- Content: company, title, all locations, pay raw text, posting link, "closed" label, `agent_trap` sentences in a notice, a status `<select>` like the row's, history oldest first (date, status, note), posting body in `<pre class="posting">` (plain text, html/template escapes it), and the application files.
- Unknown id: 404 with the page saying "No job with this id" and a link to `/`. Unreadable file: 500 with "This job file cannot be read. Run clanker validate to see why." and the link. Invalid id: 400 as today.
- Live: `job.js` listens to the same `/stream`; when a patch's `rows` or `removed` contains the page's id, it fetches `/jobs/{id}/view` and replaces `#job-view`. After a successful status change it does the same. On a 404 from the fragment it shows the "No job with this id" notice.
- A "Back to the list" link uses `history.back()` when the referrer is the list, else `/` (so the list's query string comes back, FR-012).

## R9. Application files on the job page

**Decision**: `os.ReadDir(filepath.Join(ws.Dir, "applications", id))` after `job.ValidID(id)`. List the names of regular files only (`DirEntry.Type().IsRegular()`, so symlinks and folders are not listed), sorted. No content, no link, no size. A missing folder shows "No application prepared yet"; any other read error is logged and shows "The application folder cannot be read".

A `Workspace.ApplicationsPath()` method is added next to `JobsPath()`, using a new `applicationsDir` constant also used by `init.go`.

## R10. Status select and dialog shared by both pages

**Decision**: the `<select class="status">` gains `data-label="<company>, <title>"`; `status.js` builds the dialog title from it instead of the row cells and finds the select to restore with `select.status[data-id="..."]`. `initStatus(onChanged)` takes a callback with the response text: the list page calls `upsertRow` then the view; the job page refreshes `#job-view`.

## R11. Cells

- Location (`FR-002`): Go builds `LocationShort` ("IT, DE +3"; one or two locations in full; none empty) and `LocationFull` ("IT, DE, FR, ES, NL") for the `title` attribute.
- Pay: `Comp.Raw` as is, `title` with the same text.
- Updated: date of the last history entry, empty when there is none.
- Posting icon: `<a class="posting-link" href="{{.URL}}" target="_blank" rel="noopener noreferrer" aria-label="Open the posting of <company>, <title>">↗</a>`; omitted when the URL is empty. html/template neutralizes non-http schemes.
- Role: `<a href="/jobs/{{.ID}}">`.
- Closed: `class="closed"` on the row (greyed in CSS) and a `<span class="label">closed</span>` in the role cell.
- Long text: CSS `max-width`, `overflow: hidden`, `text-overflow: ellipsis`, `white-space: nowrap` on Role, Location and Pay cells, with `title` holding the full text.

## R12. Filters UI

A toolbar above the table: search `<input type="search">` (autofocus), status as a row of checkboxes (one per status except DISCARDED, which the toggle covers), country `<select>` (R2), company `<select>` built by the page from the distinct companies of the rows, "Open only" checkbox, "Show discarded" checkbox, and a "Clear filters" button. When nothing is visible, a notice "No job matches these filters." with the same clear button. A counter "N of M jobs" next to the toolbar.

## R13. Documentation

`docs/design.md`: the Web UI section describes this feature (list, filters, job page) and states that the Apply button, the base CV window and the review window belong to feature 009. The PDF rendering section is replaced by `clanker cv html` plus pandoc when installed. The CLI section drops `cv render` and `apply start|ready`; the Apply pipeline section stays, marked as feature 009 and not built. README "Web UI and events" gains one paragraph on filters, search and the job page.

## Deviations

- R8, back link: `document.referrer` is always empty because every response sets `Referrer-Policy: no-referrer` (002), so the page cannot tell whether it was opened from the list. The list page now stores its query string in `sessionStorage` on every change (`filters.js` through `rememberList`), and `job.js` points the "Back to the list" link at `/` plus that query string. Same result for FR-012, no change to the security headers.
- T010: the column header click handlers are in `filters.js` (T013) with the rest of the view state, not in T010, because they need the state module wired to the page.
- R3 and R5 disagreed on ties while searching (column sort against company, title, id); the implementation follows R5.

## Review (2026-12-10)

- `make lint test build` green; CI green on every push.
- Mutation checks, 14 of 14 killed: `Expand` without region members; the DISCARDED reason check in `handleStatus`; the regular-file filter and the not-a-folder check of the application listing; the reason taken from the first instead of the last DISCARDED entry; in `view.js` the GLOBAL clause, the discarded toggle, open only, the empty status filter and empty-last in descending order; in `fuzzy.js` the every-token rule, the adjacency bonus and accent stripping; the required flag of `checkNote`.
- SC-001: `computeView` over 250 fictional jobs takes 0.03 ms without a search and 0.27 ms with a four-word search (Node 25, Apple silicon). The DOM update (hide and reorder 250 rows) was not timed separately; the implementer's headless Chrome run showed no visible delay.
