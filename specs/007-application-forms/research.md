# Research: read application forms

Checked on 2026-12-10 against live postings of the maintainer's workspace (one Ashby form, five Greenhouse
forms of one company). Only shapes and counts are written here; fixtures are fictional.

## R1. Endpoints

| ATS | Form | Closed or missing |
|-----|------|-------------------|
| Ashby | `POST https://jobs.ashbyhq.com/api/non-user-graphql?op=ApiJobPosting`, JSON body with `operationName`, `variables` (`organizationHostedJobsPageName`: org as in the URL, `jobPostingId`: ref) and the fixed query below | the answer is `{"data":{"jobPosting":null}}` both for a closed posting and for an unknown org, so `job form` first runs the same `Fetch` as `job fetch`, which tells closed from missing through the public board API |
| Greenhouse | the request `Fetch` already makes: `GET /v1/boards/{org}/jobs/{ref}?pay_transparency=true&questions=true` | as `Fetch`: 404, then the board check |
| Lever | none: the public API has no questions, only the apply page has them | `unsupported` (spec FR-007) |

Fixed Ashby query (variables are the only input; org and ref pass the existing `partRE` check first):

```graphql
query ApiJobPosting($organizationHostedJobsPageName: String!, $jobPostingId: String!) {
  jobPosting(organizationHostedJobsPageName: $organizationHostedJobsPageName, jobPostingId: $jobPostingId) {
    id
    applicationForm { sections { title descriptionHtml fieldEntries { ... on FormFieldEntry {
      id descriptionHtml isRequired field } } } }
  }
}
```

- `field` is a JSON scalar: an object with `path`, `title`, `type`, `isDeactivated`, `selectableValues`
  (`[{label, value}]`). Deactivated fields are skipped.
- The endpoint is the one the Ashby job page calls; it is not documented. It answered the `clanker`
  User-Agent. If it changes, `job form` reports `failed` and the skill falls back to the browser: nothing
  else depends on it. A GraphQL `errors` array, a missing `data`, or a non-200 answer is `failed`.
- New host field `Hosts.AshbyJobs` (`https://jobs.ashbyhq.com`), injected like the others. `Client` gains a
  small `post` next to `get`, with the same body limit, headers and redirect refusal.
- Greenhouse: besides `questions[]`, `compliance[].questions[]` (EEOC) has the same shape (`label`,
  `required`, `fields[]` with `name`, `type`, `values[{label, value}]`). `demographic_questions` is an object
  (`header`, `description`, `questions[]` with `id`, `label`, `required`, `type`, `answer_options[{id,
  label}]`) or null; `location_questions` was always empty and is ignored.
- `job fetch` does not read Ashby forms: that would add one request per job to `fetch --all` (today one per
  board). Ashby form traps are found by `job form`, which the skill runs before preparing anything.

## R2. Kinds

| Ashby `type` | Greenhouse field `type` | kind |
|---|---|---|
| String, Email, Phone, Number, Date, Location, Url | input_text | text |
| LongText | textarea | textarea |
| ValueSelect | multi_value_single_select | choice |
| MultiValueSelect | multi_value_multi_select | multichoice |
| Boolean | (none) | boolean |
| File | input_file | file |
| anything else | anything else | text, with a warning naming the ATS type |

`ats_kind` keeps the ATS's own type. A Greenhouse question with several fields ("Resume/CV": `input_file`
and `textarea`) takes the kind of the first field and lists every field name in `fields`. Hidden fields
(`input_hidden`) are skipped.

## R3. Order, ids and text

- Order is the form's: Ashby sections then entries; Greenhouse `questions`, then `compliance`, then
  `demographic_questions`. `section` is the Ashby section title, or `compliance`/`demographic` for
  Greenhouse, else empty.
- `id`: Ashby `field.path`; Greenhouse the first field's `name` (demographic: `demographic_<id>`).
- `text`: the title or label, HTML-unescaped, whitespace collapsed. A question without text gets its id.
- `help`: the description HTML through the existing markdown converter, as plain text.
- Options are never truncated (country lists have about 250).

## R4. Trap patterns for AI bans

Live sentence that today's patterns miss (in a required Greenhouse question, all five forms of one company):
"I understand that plagiarism, the use of AI or other generated content will disqualify my application."

Two patterns are added; the existing ones stay:

1. A sentence with a use of AI and a sanction. `re`: `(?:use of|using|use|used|written (?:with|by)|generated
   (?:with|by)|created (?:with|by)|produced (?:with|by)) ` + `who`, or `\bAI[- ]generated\b`, or
   `\b(?:other )?generated content\b`; `need`: `\b(?:disqualif\w*|reject\w*|not be (?:accepted|considered)|
   (?:is|are) not (?:accepted|allowed|permitted)|prohibit\w*|forbid\w*|not allowed|not permitted|banned)\b`.
2. `\bonly (?:my|your|their) own words\b`. "In your own words" without "only" is a normal question and
   stays unflagged.

Must flag (fictional, become tests): the live sentence above; "Applications written with AI will be
rejected."; "AI-generated answers will not be considered."; "The use of generative AI to complete this
application is prohibited."; "Candidates who use ChatGPT to write their answers will be disqualified.";
"I confirm I will use only my own words."
Must not flag: "Experience with AI tools is a plus."; "You will use AI to automate the review of support
tickets."; "Describe, in your own words, a project you led."; "Our AI engineers will review your
application."; "We reject the idea that AI replaces engineers."

Measure before merging: run `job fetch --all` on a copy of the maintainer's workspace with the old and the
new binary, and `job form` on the jobs with status NOT_APPLIED on Ashby and Greenhouse; record here how many
jobs gain a trap and check each by hand. Expected: the five forms of R4's company; any other hit is a false
positive to fix before merging.

## R5. CV to HTML

- goldmark with `extension.Linkify` (the CV has bare URLs). Raw HTML stays off (goldmark's default renders
  it as an omitted comment) and goldmark already drops `javascript:` links. Reason for the dependency:
  a correct CommonMark renderer by hand is several hundred lines; goldmark is in the approved set and has no
  dependencies of its own.
- One page: `<!DOCTYPE html>`, `<html lang>` from `--lang` (default `en`), `<meta charset>`, a CSP meta
  `default-src 'none'; style-src 'unsafe-inline'`, `<title>` from the first `#` heading or the file name,
  one inline `<style>` for screen and print (A4, `@page` margins 15 mm, 10.5 pt body, headings that do not
  break from the next block, links in the text colour). No script, no external resource.
- Path rules: the argument must end in `.md`, be a regular file of at most 1 MiB, and resolve (symlinks
  followed) inside the workspace folder. The output is the same path with `.html`, written with
  `workspace.WriteFileAtomic` under the workspace lock; it replaces an older one.
- `internal/cvhtml.Render(md []byte, lang, fallbackTitle string) ([]byte, error)` is pure, so tests compare
  output without files.

## R6. Measured on 2026-12-10 (review, T010)

On a copy of the maintainer's workspace (218 jobs), with real endpoints:

- `job fetch --all`: jobs with a trap went from 6 to 16. The 10 new ones are the forms of one company and quote its two ban sentences (R4); all true positives, and the 6 old ones are unchanged.
- `job form` over the 144 open NOT_APPLIED Ashby jobs: 144 `ok`, 7 with a trap. 6 are one company's form asking applicants not to use AI assistance (true positives). 1 was an answer option written in the first person ("I don't use AI tools in my work"), matched by the older "do not use" pattern now that option labels are scanned; fixed with a `notAfter` guard that skips that pattern after "I" or "we".
- One Ashby form request timed out at 20 s once and answered in under 3 s on the next tries; the skill's fallback to the browser covers it.
- The tailored CV of a real application rendered by `cv html` and printed headless to A4 gives 2 pages.

## Deviations

- `Client.Form` repeats the Greenhouse GET that `Fetch` makes instead of sharing its response: two requests for `job form`, no change to `Posting`.
- `Form.Texts` keeps help text as the ATS serves it (HTML), so hidden comments and attributes are scanned; `Question.Help` is plain text.
- `job form` answers `unsupported` before any request for Lever, other sites and jobs without an ATS.
- `cv html` reads a relative path from the workspace folder, refuses a link to a non-`.md` file, and checks the file with `Stat` before opening it (opening a FIFO would block).
