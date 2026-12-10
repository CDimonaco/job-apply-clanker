import { checkNote } from "./note.js";
// initStatus wires the status dropdowns of the page; onChanged gets the HTML the server returns for the updated row.
export function initStatus(onChanged) {
  const dialog = document.getElementById("status-dialog");
  const form = document.getElementById("status-form");
  const title = document.getElementById("status-dialog-title");
  const label = document.getElementById("status-note-label");
  const note = document.getElementById("status-note");
  const count = document.getElementById("status-note-count");
  const error = document.getElementById("status-error");
  const cancel = document.getElementById("status-cancel");
  const confirm = document.getElementById("status-confirm");
  let pending = null;

  function showError(message) {
    error.textContent = message;
    error.hidden = message === "";
  }

  function restore() {
    if (!pending) return;
    const select = document.querySelector(`select.status[data-id="${CSS.escape(pending.id)}"]`);
    if (select) select.value = select.dataset.current;
    pending = null;
  }

  function validate() {
    const result = checkNote(note.value, pending?.status === "DISCARDED");
    count.textContent = `${result.length} / 500`;
    confirm.disabled = result.error !== "";
    showError(result.error);
    return result;
  }

  document.addEventListener("change", (event) => {
    const select = event.target;
    if (!(select instanceof HTMLSelectElement) || !select.classList.contains("status")) return;
    if (select.value === select.dataset.current) return;
    pending = { id: select.dataset.id, status: select.value };
    title.textContent = `${select.dataset.label}: change status from ${select.dataset.current} to ${select.value}?`;
    label.textContent =
      pending.status === "DISCARDED"
        ? "Reason (required, up to 500 characters)"
        : "Note (optional, up to 500 characters)";
    note.value = "";
    validate();
    dialog.showModal();
    note.focus();
  });

  note.addEventListener("input", validate);

  cancel.addEventListener("click", () => dialog.close());
  dialog.addEventListener("close", restore);

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (!pending) return;
    const result = validate();
    if (result.error) return;
    confirm.disabled = true;
    const { id, status } = pending;
    try {
      const response = await fetch(`/jobs/${encodeURIComponent(id)}/status`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ status, note: result.note }),
      });
      if (!response.ok) {
        let message = `The change failed (${response.status}).`;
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
