import { matchScore } from "./fuzzy.js";
import { STATUSES } from "./state.js";

function compare(a, b) {
  return a < b ? -1 : a > b ? 1 : 0;
}

function tieBreak(a, b) {
  return compare(a.company, b.company) || compare(a.title, b.title) || compare(a.id, b.id);
}

const sortKeys = {
  company: (r) => r.company,
  role: (r) => r.title,
  location: (r) => r.location,
  pay: (r) => r.pay,
  status: (r) => STATUSES.indexOf(r.status),
  updated: (r) => r.updated,
};
const emptyLast = new Set(["pay", "updated"]);

function bySort(state) {
  const key = sortKeys[state.sort];
  const sign = state.desc ? -1 : 1;
  return (a, b) => {
    const x = key(a);
    const y = key(b);
    if (emptyLast.has(state.sort) && (x === "" || y === "")) {
      if (x !== y) return x === "" ? 1 : -1;
      return tieBreak(a, b);
    }
    return sign * compare(x, y) || tieBreak(a, b);
  };
}

function passes(row, state) {
  if (row.status === "DISCARDED") {
    if (!state.showDiscarded) return false;
  } else if (state.statuses.length > 0 && !state.statuses.includes(row.status)) {
    return false;
  }
  if (state.openOnly && row.closed) return false;
  if (state.country && !row.covers.includes(state.country) && !row.covers.includes("GLOBAL")) {
    return false;
  }
  if (state.company && row.company !== state.company.toLowerCase()) return false;
  return true;
}

// computeView returns the ids of the visible rows in display order.
export function computeView(rows, state) {
  const shown = rows.filter((row) => passes(row, state));
  if (state.q.trim() === "") {
    return shown.sort(bySort(state)).map((row) => row.id);
  }
  const scored = [];
  for (const row of shown) {
    const score = matchScore(state.q, row.search);
    if (score !== null) scored.push({ row, score });
  }
  scored.sort((a, b) => b.score - a.score || tieBreak(a.row, b.row));
  return scored.map(({ row }) => row.id);
}
