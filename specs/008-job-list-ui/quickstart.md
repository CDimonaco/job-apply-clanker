# Quickstart: validate the job list UI

Prerequisites: Go and Node as in `.node-version`, clanker built from this branch. Use a throwaway workspace with fictional jobs only.

```sh
export PATH="$HOME/.asdf/shims:$PATH"
make lint test build
ws=$(mktemp -d) && cd "$ws" && /path/to/clanker init
```

Create five fictional jobs with `clanker job add --from -` (Cobalt Data with five locations IT DE FR ES NL and pay "€90k–€110k"; Tidewater in EU; Elmwood in GLOBAL; Acme in US, then set `closed: true` in its job file (throwaway workspace only); Kestrel with no locations), then:

```sh
clanker job status <tidewater-id> APPLIED --note "recruiter call with Sam"
clanker job status <acme-id> DISCARDED --note "onsite only"
clanker ui
```

Check in the browser:

1. Six columns; Cobalt Data shows "IT, DE +3" with the full list on hover; the pay text is unchanged; the Acme row is not shown (closed and discarded).
2. Turn off "Open only" and turn on "Show discarded": Acme appears greyed, labelled closed, with "Discarded: onsite only".
3. Country DE shows Cobalt Data, Tidewater (EU) and Elmwood (GLOBAL), the same set as `clanker job list --country DE`; Kestrel never appears under a country.
4. Type `tidwtr`, then `sam call`: Tidewater is found both times.
5. Sort by Pay, then reload: filters, search and sort are unchanged. Open a job page and go back: same.
6. On the job page: header, history oldest first, posting as plain text, "No application prepared yet". Create `applications/<id>/cv.md` and reload: `cv.md` is listed.
7. With the job page open, run `clanker job note <id> "follow-up on Monday"`: the note appears within 2 seconds.
8. Pick DISCARDED in a status select: Confirm is disabled until a reason is typed. `clanker events` shows the `status.changed` event with the reason.
9. `curl` the status endpoint with an empty note for DISCARDED (with the session cookie and Origin): 400 with the reason error, no event.
