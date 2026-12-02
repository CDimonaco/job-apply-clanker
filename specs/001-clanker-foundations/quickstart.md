# Quickstart: validate clanker foundations

Prerequisites: Go 1.26, golangci-lint 2.15, goreleaser 2.16 (for the release check), a copy of
`remote-engineering-jobs-europa.md`. Run from the repository root.

## 1. Gates

```sh
make lint test build
```

Expected: all pass; `bin/clanker` exists.

## 2. Import the real tracker (US1, SC-001, SC-003)

```sh
ws=$(mktemp -d)
time bin/clanker init --workspace "$ws"
time bin/clanker import remote-engineering-jobs-europa.md --workspace "$ws" --json > import.json
ls "$ws/jobs" | wc -l          # one file per tracker row
bin/clanker validate --workspace "$ws"
```

Expected: import under 5 s, file count equals the tracker rows, validate exits 0. Every warning
in `import.json` names a row ([contracts/cli.md](contracts/cli.md)). Running import again
reports every row as skipped and changes no file (`shasum` before and after).

## 3. Agent flow (US2)

```sh
bin/clanker job list --italy --status NOT_APPLIED --workspace "$ws" --json | head -c 400
id=$(bin/clanker job list --workspace "$ws" --json | python3 -c 'import json,sys;print(json.load(sys.stdin)[0]["id"])')
cp "$ws/jobs/$id.md" before.md
bin/clanker job status "$id" APPLIED --note "applied via Ashby" --workspace "$ws"
bin/clanker job note "$id" "recruiter replied" --workspace "$ws"
diff before.md "$ws/jobs/$id.md"
bin/clanker job status "$id" APPLIED --workspace "$ws"; echo "exit $?"
```

Expected: the diff shows only the `status` line and two added history lines; the last command
exits 1 pointing to `job note`.

## 4. Validation errors (US3)

Edit three job files: set `status: DONE`, rename one file, delete `## Description` in a third.
`bin/clanker validate --workspace "$ws" --json` exits 1 with three problems.

## 5. Outside a workspace

`bin/clanker job list --workspace /tmp` exits 1 suggesting `clanker init`.

## 6. Install and release (US4)

```sh
GOFLAGS= go install ./cmd/clanker && clanker version
goreleaser check
goreleaser release --snapshot --clean
ls dist/*.tar.gz dist/checksums.txt dist/homebrew/Casks/clanker.rb
```

Expected: `version` prints non-empty fields; four archives (darwin and linux, amd64 and arm64),
checksums and the cask file. `go install github.com/cdimonaco/job-apply-clanker/cmd/clanker@latest`
is checked after the repository is published.

## Results on 2026-12-02 (macOS arm64, real tracker)

- Import: 203 rows, 203 files, 1.1 s (SC-001), validate 0 problems. 41 warnings, all on the 41 rows whose location text is truncated or `regione non specificata` (SC-002). Second import: 203 skipped, files byte-identical.
- Agent flow: diff shows only the status line and two added history lines; same-status change exits 1 pointing to `job note`.
- Validation errors: bad status, renamed file and missing heading reported with file and field, exit 1.
- Outside a workspace: exit 1 with the `clanker init` hint.
- Release: `goreleaser check` clean, snapshot builds four archives, checksums and `dist/homebrew/Casks/clanker.rb`; the darwin arm64 binary prints its snapshot version. `go install github.com/cdimonaco/job-apply-clanker/cmd/clanker@<commit>` from the public repo works; commit and date show `unknown` because module builds carry no VCS stamp.
