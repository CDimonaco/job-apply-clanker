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
