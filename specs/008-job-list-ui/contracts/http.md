# Contract: UI HTTP server, changes in 008

The rules of [002 contracts/http.md](../../002-local-ui-events/contracts/http.md) apply to every route below: Host check, session cookie, Origin check on POST, `{id}` validated before any file access, security headers unchanged.

| Method and path | Response |
|-----------------|----------|
| `GET /` | as 002; the query string is ignored by the server and read by the page. Rows now include DISCARDED jobs. |
| `GET /rows` | as 002, DISCARDED rows included |
| `GET /jobs/{id}` | 200 full job page; 404 page "No job with this id" with a link to `/`; 500 page "This job file cannot be read. Run clanker validate to see why." with the link; 400 invalid id |
| `GET /jobs/{id}/view` | 200 the `job-view` fragment only; 404 and 500 with a short text; 400 invalid id |
| `POST /jobs/{id}/status` | as 002, plus 400 `{"error":"a reason is required to discard a job"}` when `status` is `DISCARDED` and the normalized note is empty; nothing written, no event |
| `GET /stream` | as 002; a job that becomes DISCARDED arrives in `rows`, not in `removed` |

## Row markup the page relies on

```html
<tr id="job-ID" class="closed?" data-id data-company data-title data-location data-covers
    data-pay data-status data-updated data-closed data-search>
  <td>Company</td>
  <td><a href="/jobs/ID">Title</a> <a class="posting-link" href="URL" target="_blank" rel="noopener noreferrer">↗</a>
      <span class="label">closed</span>? <span class="reason">Discarded: …</span>?</td>
  <td title="full list">IT, DE +3</td>
  <td title="pay">pay</td>
  <td><select class="status" data-id data-current data-label="Company, Title">…</select></td>
  <td>2026-12-10</td>
</tr>
```

The job page has `<main id="job-view" data-id="ID">` around the fragment and the same `select.status` markup.
