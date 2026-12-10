import { checkFeedback, countProblems } from "./review-rules.js";

function questionOf(fieldset) {
  const kind = fieldset.dataset.kind;
  const base = { id: fieldset.dataset.qid, kind, required: fieldset.dataset.required === "true" };
  const radios = [...fieldset.querySelectorAll('input[type="radio"]')];
  const boxes = [...fieldset.querySelectorAll('input[type="checkbox"]')];
  if (kind === "multichoice") {
    return {
      ...base,
      options: boxes.filter((b) => !("extra" in b.dataset)).map((b) => b.value),
      value: boxes.filter((b) => b.checked).map((b) => b.value),
    };
  }
  if (radios.length > 0) {
    return {
      ...base,
      options: radios.filter((r) => !("extra" in r.dataset)).map((r) => r.value),
      value: radios.find((r) => r.checked)?.value ?? "",
    };
  }
  const field = fieldset.querySelector("input, textarea");
  return { ...base, options: [], value: field ? field.value : "" };
}

// initReview wires the decision bar of the review page; onStale is how the live updates reach the notice.
export function initReview() {
  const id = document.getElementById("review").dataset.id;
  const stale = document.getElementById("stale");
  document.getElementById("reload")?.addEventListener("click", () => location.reload());

  const form = document.getElementById("review-form");
  const approve = document.getElementById("approve");
  if (form && approve) {
    const request = document.getElementById("request-changes");
    const feedback = document.getElementById("feedback");
    const problems = document.getElementById("problems");
    const error = document.getElementById("decision-error");
    const fieldsets = [...form.querySelectorAll("fieldset.question")].filter(
      (f) => f.dataset.kind !== "file",
    );
    const initial = new Map(
      fieldsets.map((f) => [f.dataset.qid, JSON.stringify(questionOf(f).value)]),
    );
    let sending = false;

    const showError = (message) => {
      error.textContent = message;
      error.hidden = message === "";
    };

    const update = () => {
      const result = countProblems(fieldsets.map(questionOf));
      const failing = new Map(result.problems.map((p) => [p.id, p.message]));
      for (const f of fieldsets) {
        const message = failing.get(f.dataset.qid);
        f.classList.toggle("missing", message === "required answer missing");
        f.classList.toggle(
          "invalid",
          message !== undefined && message !== "required answer missing",
        );
      }
      problems.textContent =
        result.count === 0
          ? "Every answer is ready for approval"
          : `${result.count} ${result.count === 1 ? "answer" : "answers"} to fix before you can approve`;
      const check = checkFeedback(feedback.value);
      approve.disabled = sending || result.count > 0;
      request.disabled = sending || check.error !== "";
    };

    async function send(decision) {
      const check = checkFeedback(feedback.value);
      const answers = {};
      for (const f of fieldsets) {
        const value = questionOf(f).value;
        if (JSON.stringify(value) !== initial.get(f.dataset.qid)) answers[f.dataset.qid] = value;
      }
      sending = true;
      showError("");
      update();
      try {
        const response = await fetch(`/jobs/${encodeURIComponent(id)}/review`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            decision,
            version: form.dataset.version,
            answers,
            feedback: decision === "changes" ? check.feedback : "",
          }),
        });
        if (response.ok) {
          location.reload();
          return;
        }
        let message = `The decision failed (${response.status}).`;
        try {
          message = (await response.json()).error || message;
        } catch {
          // keep the generic message
        }
        showError(message);
      } catch {
        showError("The server did not answer. Is clanker ui still running?");
      }
      sending = false;
      update();
    }

    form.addEventListener("submit", (event) => event.preventDefault());
    form.addEventListener("input", update);
    form.addEventListener("change", update);
    approve.addEventListener("click", () => send("approve"));
    request.addEventListener("click", () => send("changes"));
    update();
  }

  return { id, showStale: () => stale && (stale.hidden = false) };
}
