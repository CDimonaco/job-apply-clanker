# Data model: job list UI

Nothing is stored. These are views of the job file and of the page state.

## Row (server, `rowView`)

| Field | From | Rendered as |
|---|---|---|
| ID | `id` | `id="job-<id>"`, `data-id`, link `/jobs/<id>` |
| Company | `company` | cell text; `data-company` lowercased |
| Title | `title` | role link text; `data-title` lowercased |
| URL | `url` | posting icon link, omitted when empty |
| LocationShort, LocationFull | `locations` | "IT, DE +3" and `title="IT, DE, FR, ES, NL"`; `data-location` = first location |
| Covers | `place.Expand(locations)` | `data-covers`, space separated |
| Pay | `comp.raw` | cell text and `title`; `data-pay` lowercased |
| Status | `status` | `<select class="status" data-id data-current data-label>`; `data-status` |
| Statuses | `job.Statuses` | select options |
| Updated | `history[-1].at` | cell text; `data-updated` |
| Closed | `closed` | row class `closed`, label "closed"; `data-closed="true|false"` |
| Reason | note of the last history entry with status DISCARDED | "Discarded: <note>" or "Discarded: no reason recorded", only for DISCARDED rows |
| Search | company, title, locations, every history note | `data-search`, joined with newlines (the page normalizes it) |

All attributes and text go through html/template.

## Job page (server, `jobView`)

Row fields plus: all locations, `agent_trap` sentences, history (date, status, note) oldest first, posting body (plain text), application files (names of regular files in `applications/<id>/`, sorted), and `AppState`: `files`, `none` (folder missing) or `unreadable`.

## View state (page, `state.js`)

| Field | Type | Default |
|---|---|---|
| statuses | set of statuses (never DISCARDED) | empty = all |
| country | code or "" | "" |
| company | company name or "" | "" |
| openOnly | bool | true |
| showDiscarded | bool | false |
| q | string | "" |
| sort | `company` `role` `location` `pay` `status` `updated` | `company` |
| desc | bool | false |

Serialized as in research R4.

## Visibility rule (`view.js`)

A row is visible when all hold:

1. status is DISCARDED and `showDiscarded`, or status is not DISCARDED and (`statuses` is empty or contains it);
2. not (`openOnly` and closed);
3. `country` is empty, or `covers` contains `country` or `GLOBAL`;
4. `company` is empty, or the row's company equals it (case-insensitive);
5. `q` is empty, or every token of `q` matches `search` (research R3).

Order: by fuzzy score descending when `q` is non-empty, else by the sort column (research R5); ties by company, title, id.
