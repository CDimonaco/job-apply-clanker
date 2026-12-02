# Quickstart: validate local UI foundations and events

Prerequisites: Go 1.26, Node 25 (for lint and tests only), a browser. Run from the repository
root with a workspace imported from `internal/importer/testdata/tracker.md`.

## 1. Gates

```sh
make lint test build
```

Expected: Go and JS lint, Prettier check, Go and JS tests all pass.

## 2. Start the UI (US1)

```sh
ws=$(mktemp -d); bin/clanker init --workspace "$ws"
bin/clanker import internal/importer/testdata/tracker.md --workspace "$ws"
bin/clanker ui --workspace "$ws" --no-open
```

Expected: the printed address opens a page with 15 jobs in the order of `clanker job list`;
`ls -l "$ws/.clanker/server.json"` shows `-rw-------`. A second `clanker ui` on the same
workspace exits 1 naming the first address. Ctrl-C removes `server.json`.

## 3. Security (US5)

```sh
port=$(python3 -c "import json;print(json.load(open('$ws/.clanker/server.json'))['port'])")
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:$port/            # 401
curl -s -o /dev/null -w '%{http_code}\n' -H 'Host: evil.test' http://127.0.0.1:$port/   # 400
```

The automated suite in `internal/server` covers every rule of [contracts/http.md](contracts/http.md).

## 4. Status change and events (US2, US3)

In a second terminal: `bin/clanker events --wait --timeout 2m --workspace "$ws"`.
In the page change a job to `APPLIED` with note "via referral". Expected: the waiting command
prints one `status.changed` line within a second and exits 0; the job file has the new status
and one more history entry; a second `clanker events` prints nothing; `clanker events --wait
--timeout 2s` exits 2.

## 5. Live updates (US4)

With the page open: `bin/clanker job status <id> REJECTED --workspace "$ws"`: the row changes
within 2 seconds. Delete a job file: its row disappears. Stop and restart the server with the
page open: the page shows offline, then resyncs.

## 6. No Node at runtime (US6)

`go install ./cmd/clanker` on a machine without Node, then `clanker ui`: the page works.

## Results (2026-12-02, macOS, Go 1.26.3, Node 25.9.0)

Run headless against a workspace imported from `internal/importer/testdata/tracker.md`.

1. Gates: `make lint test build` passes (golangci-lint, ESLint, Prettier, `go test -race`, `node --test`). A formatting error or an unused variable in a JS file makes `make lint` exit 2; a broken comparison in `order.js` makes `make test` exit 2; restoring the file makes all three pass.
2. Start: the page has 15 rows (`GET /` after `/auth`, 15 `<tr id="job-...">`), `server.json` is `-rw-------`, a second `clanker ui` exits 1 with `another UI is already running for this workspace: open http://127.0.0.1:<port>/auth?token=...`, Ctrl-C (SIGINT) exits 0 and removes `server.json`. Headless Chrome loading the authorization address got a 15-row DOM with no console error or CSP violation.
3. Security with curl: no cookie 401, `Host: evil.test` 400, wrong token 401, right token 303 to `/` with an HttpOnly cookie (no token in the redirect), CSP, nosniff and no-referrer headers present, POST without Origin 403, POST with a foreign Origin 403, POST with a traversal id 400.
4. Status change and events: `events --wait --timeout 2m` running, then a POST with the cookie, `Host` and `Origin` set and body `{"status":"APPLIED","note":"via referral"}`: 200 with the row, the waiting command printed `{"seq":1,...,"type":"status.changed","from":"NOT_APPLIED","to":"APPLIED","note":"via referral"}` 0.26 s after the POST and exited 0; the job file gained `{at: 2026-12-02, status: APPLIED, note: via referral}`; a second `clanker events` printed nothing (exit 0); `events --wait --timeout 2s` exited 2; the same POST again returned 409 with the CLI message.
5. Live updates: with `curl -N` on `/stream`, `clanker job status <id> REJECTED` produced a patch whose row had `REJECTED` selected, and deleting the job file produced a patch with the id in `removed`. The CLI change appended no event (`clanker events --peek` printed nothing). Not run here: the browser side of the offline state and the resync after a server restart (the stream ends cleanly on shutdown, and `GET /rows` is covered by the Go tests, but no browser was driven).
6. No Node at runtime: `make build` runs only `go build` (checked with `make -n build`) and every embedded file is committed.

Not exercised: the status dialog in a real browser (open, cancel, confirm, error display). Its logic that does not touch the DOM is covered by `node --test`, and the endpoint by the Go tests.
