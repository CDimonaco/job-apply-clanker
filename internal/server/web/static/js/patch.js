// parsePatch turns the data of an SSE patch message into operations:
// {op: "upsert", id, html} and {op: "remove", id}, plus the skipped count (null when absent).
// Fields it does not know are ignored; data that is not a patch gives no operations.
export function parsePatch(text) {
  let data;
  try {
    data = JSON.parse(text);
  } catch {
    return { ops: [], skipped: null };
  }
  if (data === null || typeof data !== "object") {
    return { ops: [], skipped: null };
  }
  const ops = [];
  const removed = Array.isArray(data.removed)
    ? data.removed.filter((id) => typeof id === "string")
    : [];
  for (const id of removed) {
    ops.push({ op: "remove", id });
  }
  const rows = data.rows !== null && typeof data.rows === "object" ? data.rows : {};
  for (const id of Object.keys(rows).sort()) {
    if (typeof rows[id] === "string") {
      ops.push({ op: "upsert", id, html: rows[id] });
    }
  }
  const skipped = Number.isInteger(data.skipped) && data.skipped >= 0 ? data.skipped : null;
  return { ops, skipped };
}
