import { checkNote } from "./note.js";

// initApply wires the Apply and Withdraw buttons of the page; onChanged gets the HTML the server returns for the updated row.
export function initApply(onChanged) {
  const dialog = document.getElementById("apply-dialog");
  const form = document.getElementById("apply-form");
  const title = document.getElementById("apply-dialog-title");
  const suggested = document.getElementById("apply-suggested");
  const noListener = document.getElementById("apply-nolistener");
  const field = document.querySelector("#apply-form .field-stacked");
  const note = document.getElementById("apply-note");
  const count = document.getElementById("apply-note-count");
  const error = document.getElementById("apply-error");
  const cancel = document.getElementById("apply-cancel");
  const confirm = document.getElementById("apply-confirm");
  let pending = null;

  function showError(message) {
    error.textContent = message;
    error.hidden = message === "";
  }

  function validate() {
    if (pending?.withdraw) return { note: "", error: "" };
    const result = checkNote(note.value);
    count.textContent = `${result.length} / 500`;
    confirm.disabled = result.error !== "";
    showError(result.error);
    return result;
  }

  document.addEventListener("click", (event) => {
    const button =
      event.target instanceof Element
        ? event.target.closest("button.apply, button.withdraw")
        : null;
    if (!button || button.disabled) return;
    const withdraw = button.classList.contains("withdraw");
    pending = { id: button.dataset.id, withdraw };
    title.textContent = withdraw
      ? `${button.dataset.label}: withdraw the request for an application?`
      : `${button.dataset.label}: ask the agent to prepare an application?`;
    suggested.hidden = withdraw || button.dataset.suggested !== "true";
    noListener.hidden = withdraw || document.getElementById("listener")?.dataset.state !== "none";
    field.hidden = withdraw;
    note.value = "";
    showError("");
    confirm.disabled = false;
    validate();
    dialog.showModal();
    if (!withdraw) note.focus();
  });

  note.addEventListener("input", validate);
  cancel.addEventListener("click", () => dialog.close());
  dialog.addEventListener("close", () => {
    pending = null;
  });

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (!pending) return;
    const result = validate();
    if (result.error) return;
    confirm.disabled = true;
    const { id, withdraw } = pending;
    const url = `/jobs/${encodeURIComponent(id)}/apply${withdraw ? "/withdraw" : ""}`;
    try {
      const response = await fetch(url, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: withdraw ? "" : JSON.stringify({ note: result.note }),
      });
      if (!response.ok) {
        let message = `The request failed (${response.status}).`;
        try {
          message = (await response.json()).error || message;
        } catch {
          // keep the generic message
        }
        showError(message);
        confirm.disabled = false;
        return;
      }
      onChanged(await response.text());
      pending = null;
      dialog.close();
    } catch {
      showError("The server did not answer. Is clanker ui still running?");
      confirm.disabled = false;
    }
  });
}
