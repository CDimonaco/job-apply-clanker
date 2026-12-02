# Contract: UI HTTP server

Base: `http://127.0.0.1:<port>`. Rules applied to every request, in order:

1. Host must be `127.0.0.1:<port>` or `localhost:<port>`, else 400 "bad host".
2. Except `GET /auth`, the `clanker_session` cookie must match, else 401 (HTML pages) with a
   short text telling the person to open the address printed by `clanker ui`.
3. For POST, Origin must be `http://127.0.0.1:<port>` or `http://localhost:<port>`, else 403.
4. Any `{id}` must be a valid job id, else 400, before any file access.

| Method and path | Response |
|-----------------|----------|
| `GET /auth?token=T` | token matches: set cookie, 303 to `/`; else 401 |
| `GET /` | full page: layout, jobs list, skipped notice, status dialog |
| `GET /rows` | the `<tbody>` with every row, for resync |
| `POST /jobs/{id}/status` | body `{"status": "...", "note": "..."}`; 200 with the row HTML; 400 bad status or note; 404 job not found; 409 same status (CLI message) |
| `GET /stream` | `text/event-stream`; `event: patch` messages (below), `: ping` every 15 s |
| `GET /static/...` | embedded files, `Cache-Control: no-cache` |

Errors from `POST` are JSON `{"error": "..."}`.

## Patch message

```
event: patch
data: {"rows":{"acme-engineer":"<tr id=\"job-acme-engineer\" ...>...</tr>"},"removed":["old-job"],"skipped":0}
```

`rows` holds created or changed jobs rendered with the `row` template; `removed` the ids whose
file is gone or no longer readable; `skipped` the current count of unreadable job files.

## Security headers on every response

`Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'`,
`X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`.
