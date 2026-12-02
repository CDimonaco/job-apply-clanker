import { insertIndex } from "./order.js";

const tbody = () => document.getElementById("jobs");

function parseHTML(html) {
  const template = document.createElement("template");
  template.innerHTML = html.trim();
  return template.content;
}

function keyOf(row) {
  return { company: row.dataset.company, title: row.dataset.title, id: row.dataset.id };
}

export function setSkipped(count) {
  document.getElementById("skipped-count").textContent = String(count);
  document.getElementById("skipped").hidden = count === 0;
}

export function upsertRow(html) {
  const row = parseHTML(html).querySelector("tr");
  if (!row) return;
  const body = tbody();
  const existing = document.getElementById(row.id);
  if (existing) existing.remove();
  const others = [...body.rows];
  const at = insertIndex(others.map(keyOf), keyOf(row));
  body.insertBefore(row, others[at] ?? null);
}

export function removeRow(id) {
  document.getElementById(`job-${id}`)?.remove();
}

export function applyPatch({ ops, skipped }) {
  for (const op of ops) {
    if (op.op === "remove") removeRow(op.id);
    else upsertRow(op.html);
  }
  if (skipped !== null) setSkipped(skipped);
}

export function replaceTbody(html) {
  const fresh = parseHTML(html).querySelector("tbody");
  if (!fresh) return;
  tbody().replaceWith(fresh);
  setSkipped(Number(fresh.dataset.skipped) || 0);
}
