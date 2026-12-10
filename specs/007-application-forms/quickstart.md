# Quickstart: check read application forms

Automated checks run in CI (`make lint test build`) with stand-ins and fictional forms. These manual checks
use the network and a copy of a real workspace; never the workspace itself, and nothing from it is committed.

```sh
cp -R ~/jobs /tmp/jobs-copy && cd /tmp/jobs-copy
```

1. Ashby form: `clanker job form <an Ashby NOT_APPLIED job> --json`. Expect `status: ok`, the questions in
   the order of the page, required flags as the page shows them.
2. Greenhouse form with an AI ban: `clanker job form <a job whose form bans AI> --json`. Expect a non-empty
   `agent_trap` quoting the sentence. `clanker job fetch <same id> --json` reports it too.
3. Lever: `clanker job form <a Lever job>` exits 1 with `status: unsupported`.
4. Closed: a job marked closed by `job fetch` gives `status: closed`, exit 1.
5. Trap measurement (research R4): `job fetch --all --json` with the old and the new binary, and `job form`
   over the NOT_APPLIED Ashby and Greenhouse jobs; every new trap is read by hand. Write the counts in
   research.md.
6. CV page: `clanker cv html applications/<id>/cv.md`, open `cv.html` in a browser, print to PDF: two A4
   pages at most for a two-page CV, links readable, no request in the browser's network panel.
7. Path rules: `clanker cv html ../outside.md` and a symlink pointing outside the workspace both exit 1.
