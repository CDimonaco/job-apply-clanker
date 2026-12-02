# Contract: job file

`jobs/<id>.md`, UTF-8, LF line endings. Field rules are in [../data-model.md](../data-model.md).

## Canonical form

clanker always writes this exact shape: fields in this order, block style, `history` entries
and `comp` in flow style, strings quoted only when YAML needs it.

```markdown
---
id: tidewater-senior-backend-engineer
company: Tidewater
title: Senior Backend Engineer
url: https://jobs.ashbyhq.com/tidewater/00000000-0000-4000-8000-000000000001
ats: ashby
ats_ref: 00000000-0000-4000-8000-000000000001
source: ett
locations: [GB]
locations_raw: UK
remote: remote
italy: false
comp: {min: 181500, max: 340000, currency: USD, period: year, raw: "$181,500 – $340,000"}
status: NOT_APPLIED
apply: null
history:
  - {at: 2026-12-02, status: NOT_APPLIED, note: imported from tracker}
first_seen: 2026-12-02
last_seen: 2026-12-02
closed: false
---

## Description
```

Rules:

- A file clanker writes is re-encoded from the parsed data, so a hand-formatted file takes the
  canonical form at its first write. Content is preserved; layout and YAML comments are not.
- Unknown frontmatter keys are a validation error (they would be lost on the next write).
- Writing never changes history entries already present: re-encoding a canonical file yields the
  same bytes for those lines.
- The body is copied verbatim on every write.
- `locations_raw` is omitted when empty.

This contract adds `locations_raw` to the format in `docs/design.md`; the design document is
updated in the same change.
