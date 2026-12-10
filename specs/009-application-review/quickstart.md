# Quickstart: validate the application review

Throwaway workspace with fictional data only.

```sh
export PATH="$HOME/.asdf/shims:$PATH"
make lint test build
ws=$(mktemp -d) && cd "$ws" && clanker init
```

1. Add a fictional Cobalt Data job with `clanker job add --from -`. Write `cv/base.md` (a short fictional CV), and `applications/<id>/cv.md` with two lines changed, `cv.html` with `clanker cv html`, and `answers.yaml` with a text, a textarea (required, empty), a choice whose answer is a list, a multichoice and a file question.
2. `clanker apply state <id> ready` is refused (no application started); `drafting` then `ready` succeed and print no URL (no server). `clanker apply state <id> approved` exits 2.
3. Start `clanker ui`, run `clanker apply state <id> drafting` then `ready --json` again: `review_url` is set. Open it in a fresh private window: it signs in and lands on the review page.
4. The diff shows the two changed lines; the preview shows the CV; the empty required textarea and the list-for-a-choice are flagged; Approve is disabled.
5. In another terminal: `clanker events --wait --timeout 5m`. Write a comment and click Request changes: the waiting command prints `apply.changes_requested` with the comment within 2 seconds; the page shows "Changes requested".
6. `clanker apply state <id> ready`; the open page shows the reload notice. Reload, fill the textarea, pick one option, Approve: `apply.approved` arrives; `answers.yaml` has the two answers with `by: person`, the others unchanged.
7. Edit `answers.yaml` by hand while the page is open (after `apply state drafting` and `ready` again), then submit from the page: 409 with the reload message, nothing written.
8. `clanker job status <id> APPLIED`: the job's `apply.state` is `submitted`; the list shows no application label.
9. Open `/cv`, upload a `.md`: it becomes `cv/base.md` and the old one is in `cv/previous/`. Upload a fictional `.docx`: stored, `cv.base_updated` with kind docx, the page warns that `base.md` is older. Upload a `.pdf` renamed to `.docx`: refused.
10. `curl` the review cv.html route: the CSP header is the sandboxed one; `curl /auth?token=T&next=https://example.com`: redirects to `/`.
