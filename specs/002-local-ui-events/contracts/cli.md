# Contract: `clanker ui` and `clanker events`

Global flags and error format as in [../../001-clanker-foundations/contracts/cli.md](../../001-clanker-foundations/contracts/cli.md).
Exit code 2 is used by `events --wait` on timeout.

## clanker ui [--port N] [--no-open]

Starts the server and runs until Ctrl-C. Prints:

```
clanker UI for /abs/workspace
open http://127.0.0.1:53124/auth?token=<64 hex>
press Ctrl-C to stop
```

With `--json`, prints one line `{"url": "...", "port": 53124, "pid": 4242}` when ready.

Errors (exit 1): not a workspace; another UI running for this workspace (message includes its
address); port in use.

## clanker events [--wait] [--timeout D] [--peek]

Prints the events after the cursor, one JSON object per line, as stored (see
[../data-model.md](../data-model.md)), and advances the cursor unless `--peek`. Nothing to print:
no output, exit 0.

`--wait`: if nothing is unread, blocks until something is or `--timeout` (Go duration, default
`30m`) passes; on timeout no output and exit 2.

`--json` changes nothing: the output is already JSON lines.
