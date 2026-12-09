# Research: scan company job boards

## R1. List endpoints (checked 2026-12-09)

| ATS | Board list | Posting fields used |
|-----|-----------|---------------------|
| Ashby | the same `GET /posting-api/job-board/{org}` the fetch uses (cached per run) | `id`, `title`, `location`, `secondaryLocations`, `address`, `workplaceType`, `isRemote`, `publishedAt`, `jobUrl` |
| Greenhouse | `GET /v1/boards/{org}/jobs`: `{"jobs": [...]}` | `id`, `title`, `location.name`, `absolute_url`, `updated_at`, `first_published` |
| Lever | `GET /v0/postings/{org}?mode=json`: a JSON array | `id`, `text`, `categories.location`, `categories.allLocations`, `country`, `workplaceType`, `hostedUrl`, `createdAt` |

- A missing list (`jobs` absent, or not an array for Lever) is an error, never "no postings", for the same reason as in feature 004.
- Each board is read once per run; boards are read one after the other.

## R2. Board ids and `boards.txt`

- A board id is `<ats>:<org>`, for example `ashby:elmwood`. `ats.Detect` already gives the org from a posting link; a board link is the same link without the posting part (`https://jobs.ashbyhq.com/elmwood`, `https://job-boards.greenhouse.io/elmwood`, `https://jobs.lever.co/elmwood`). Detect gains the board-only form.
- `boards.txt` in the workspace root: one board link per line, `#` comments and blank lines allowed, written through the workspace package (lock, atomic write). Unknown lines are reported by `board list`, not fatal.
- Org names are compared case-insensitively, since Ashby and Lever accept any case.

## R3. Scan output

```json
{"postings": [{"board": "ashby:elmwood", "company": "Elmwood", "title": "Platform Engineer", "url": "https://jobs.ashbyhq.com/elmwood/...",
  "location": "EMEA", "locations": ["EMEA"], "remote": "remote", "published": "2026-12-01"}],
 "failed": [{"board": "lever:kestrel", "error": "lever answered 503"}],
 "boards": 3}
```

- "Not in the workspace" is the same ATS and posting id as an existing job.
- `--country XX` keeps postings whose `locations` include XX, EU, EMEA or GLOBAL, or are empty (unknown place: the agent decides). EU and EMEA are kept for any country; checking membership is left to the agent.
- Exit 1 when `failed` is not empty, as `job fetch`.

## R4. Locations

- `locate` in `internal/ats`: for each entry, use the codes mapped from the text; use the country of the address only when the text maps to nothing. The same applies to Ashby secondary locations.
- After the change, `clanker job fetch --all` repairs existing jobs.
- Consequence checked in the code: text that says only "Remote" maps to GLOBAL, so an Ashby posting "Remote" with an address in Spain is now GLOBAL, not ES. The rule is kept as written: the text wins, the address is for text that maps to nothing.

## R5. Skill

- "Searching" order: `clanker board scan --country <the person's country> --json` and match titles and places against `search.md`; then web search for companies that hire for that work and are not known yet, find their board, `clanker board add`, and scan it; then the rest of the web for employers without a supported board.
- A posting on a supported ATS is saved by link and judged with `clanker job show`; one that does not fit becomes `DISCARDED` with the note "dropped by the scout: <reason>".
- No preference against known companies.
