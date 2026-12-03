# Research: fetch postings from the ATS

Measured on 2026-12-03 on the postings of the maintainer's tracker: 195 open, 4 closed.

## R1. Endpoints

| ATS | Posting | Is the board alive? |
|-----|---------|---------------------|
| Ashby | `GET https://api.ashbyhq.com/posting-api/job-board/{org}?includeCompensation=true`, then find `id` in `jobs` | the same call: 404 means unknown board |
| Greenhouse | `GET https://boards-api.greenhouse.io/v1/boards/{org}/jobs/{ref}?pay_transparency=true` | on 404 only: `GET /v1/boards/{org}` |
| Lever | `GET https://api.lever.co/v0/postings/{org}/{ref}` | on 404 only: `GET /v0/postings/{org}?limit=1` |

- Closed means: the board answers 200 and the posting is missing. Everything else is an error.
- An Ashby board is one large response (about 450 KB for 29 jobs), so the client caches boards for
  the run. `--all` is then about 60 requests, made one after the other.
- Fields used. Ashby: `title`, `descriptionHtml`, `location`, `address.postalAddress.addressCountry`,
  `secondaryLocations[].location` and `.address` (the country is in `address.postalAddress.addressCountry`
  or directly in `address.addressCountry`), `workplaceType`, `isRemote`,
  `compensation.scrapeableCompensationSalarySummary`. Greenhouse: `title`, `company_name`, `content` (HTML escaped once, so
  unescape it first), `location.name`, `pay_input_ranges[]` (`min_cents`, `max_cents`, `currency_type`).
  Lever: `text`, `description`, `lists[].text` and `.content`, `additional`, `country`,
  `categories.allLocations`, `workplaceType`, `salaryRange` (`min`, `max`, `currency`, `interval`).

## R2. Client and safety

- `internal/ats`: `Detect(url) (ats, org, ref string)` moves here from the importer, which uses it.
  `New(*http.Client, Hosts) *Client`, with the hosts injected so tests use `httptest`.
- `org` and `ref` must match `^[A-Za-z0-9._-]+$`, contain no `..`, and are path-escaped. The job's own
  URL is never requested, so a hand-edited job file cannot make clanker call another host.
- Timeout 20 s, body limit 20 MB, redirects refused, `User-Agent: clanker`, context from the app.

## R3. HTML to markdown with the standard library

- `encoding/xml` with `Strict: false`, `AutoClose: xml.HTMLAutoClose`, `Entity: xml.HTMLEntity` read 193 of 193
  real postings to the end with no text lost, so no HTML dependency is needed.
- Tags seen: a, br, code, div, em, h1 to h4, hr, li, ol, p, span, strong, u, ul. Unknown tags keep
  their text. `script` and `style` are dropped. Links keep only `http`, `https` and `mailto` targets.
- If a posting does not parse, fall back to the text with tags removed and a warning.
- Headings are shifted to level 3 or deeper, and a text line that would start with `#` or be `---` is
  escaped. The description therefore never contains a level-2 heading, which is what ends it.

## R4. Text addressed to AI

- Searching for "AI agent", "LLM" or "language model" flags 52 of 195 postings: useless, many of
  these companies build AI products. Phrases that address the reader flag 5, all real.
- Patterns, case-insensitive, on text with whitespace collapsed:
  - `if you are|you're (an|a)? AI|LLM|language model|bot|artificial intelligence`
  - `if (you are|you're)? using AI|ChatGPT|an LLM|generative AI`
  - `ignore|disregard (all|any)? previous|prior|above instructions|prompts`
  - `attention|note to|instructions for|dear (any|all)? AI|LLMs|language models|bots|AI agents`
- Searched in the text, in HTML comments, and in the `alt`, `title`, `aria-label` and `data-*` attributes.
- Stored: the sentence of each match, control characters removed, at most 300 characters each and
  5 per job, duplicates removed.

## R5. Locations

- The name table moves from the importer to `internal/place`, completed with every ISO 3166
  country name and the aliases seen: "Republic of Ireland", "European Union", "USA", "NAMER" (US, CA).
- `place.Parse(text) (codes, unknown []string)` for free text such as "Remote, Poland; Remote, United Kingdom",
  "Germany (Remote)", "United Kingdom - Remote", "Remote UK": split on `;`, `,`, `(`, `)`, ` - `, ` or `, ` and `, and
  drop the word "Remote". A name that does not map is ignored when another name of the same `;` group
  maps ("Bangalore, India"). Only "Remote" or "Global" in the whole text gives `GLOBAL`.
- The importer keeps its own splitting, so its golden files do not change.
- Structured countries (Ashby, Lever) win over names.

## R6. Pay

- The importer's range parser moves to `job.ParseComp` and reads Ashby's summary. Lever and Greenhouse
  give numbers; `comp.raw` is then written as `EUR 90000 - 120000`. Several ranges: keep the first.
- Lever intervals `per-year-salary`, `per-month-salary`, `per-hour-wage` map to `year`, `month`, `hour`;
  another interval leaves `comp` as it was.

## R7. Writing

- `workspace.UpdateJobBody(id, func(*job.Job, *string) error)` gives access to the body under the lock;
  `UpdateJobEmit` uses the same code. The network call is made before taking the lock.
- `job.SetDescription(body, markdown)` replaces the text between `## Description` and the next line that
  starts with `## ` outside a code fence, and keeps the rest byte-identical.
- `agent_trap` is an optional list at the end of the frontmatter, omitted when empty.
- A job is validated before it is written; a problem is an error for that job.

## R8. Company name for `job add`

- Greenhouse gives it. Ashby and Lever do not: `--company`, else the board name from the URL with a
  capital first letter.
- Duplicate check on `ats` and `ats_ref` over the existing jobs. Id collisions get `-2`, `-3`.
