# Contract: UI HTTP server, changes in 009

The 002 rules apply to every route: Host check, session cookie, Origin check on POST, `{id}` validated before any file access, security headers (except the CSP override on the CV preview below).

| Method and path | Response |
|-----------------|----------|
| `GET /auth?token=T&next=P` | as 002; when the token matches and `P` matches `^/jobs/[a-z0-9-]+/review$` with a valid id, 303 to `P`; any other `next` is ignored (303 to `/`) |
| `GET /jobs/{id}/review` | 200 review page (research R7); 404 page for an unknown job |
| `GET /jobs/{id}/review/cv.html` | 200 the file `applications/<id>/cv.html` (regular file, at most 2 MiB) with `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'; sandbox`; 404 when missing or not a regular file |
| `POST /jobs/{id}/review` | JSON body (data-model "Decision request", at most 256 KiB). 200 `{"state": "approved"}` or `{"state": "changes_requested"}`; 400 bad body, unknown question id, approval problems (message lists `id: problem`), empty or too long feedback, unparseable answers.yaml; 404 unknown job or no answers.yaml; 409 state not ready (R1 message) or version mismatch (R6 message). Nothing written on any error |
| `GET /cv` | 200 CV page (research R10); `?uploaded=md|docx|pdf` shows a one-time notice |
| `POST /cv` | multipart, field `file`, at most 10 MiB. 303 to `/cv?uploaded=<kind>`; 400 page with the reason for a missing file, a bad extension, content not matching the extension; 413 over the limit |
| `GET /`, `GET /rows`, `GET /jobs/{id}`, `GET /jobs/{id}/view`, `GET /stream` | as 008, rows and job page carry the application state (R12) |

Errors from `POST /jobs/{id}/review` are JSON `{"error": "..."}`.
