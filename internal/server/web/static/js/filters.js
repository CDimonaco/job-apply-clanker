import { rememberList } from "./job.js";
import { defaultState, parseState, serializeState } from "./state.js";
import { computeView } from "./view.js";

function readRow(tr) {
  const d = tr.dataset;
  return {
    id: d.id,
    company: d.company,
    title: d.title,
    location: d.location,
    covers: d.covers.split(" ").filter(Boolean),
    pay: d.pay,
    status: d.status,
    updated: d.updated,
    closed: d.closed === "true",
    search: d.search,
  };
}

// initFilters binds the toolbar and the column headers to the rows in #jobs and returns refresh,
// which applies the view state to the rows as they are now. The state lives in the address.
export function initFilters() {
  const search = document.getElementById("search");
  const country = document.getElementById("country-filter");
  const company = document.getElementById("company-filter");
  const openOnly = document.getElementById("open-only");
  const showDiscarded = document.getElementById("show-discarded");
  const statusBoxes = [...document.querySelectorAll('input[name="status"]')];
  const count = document.getElementById("count");
  const empty = document.getElementById("empty");
  const headers = [...document.querySelectorAll("th[data-sort]")];
  let state = parseState(new URLSearchParams(location.search));

  function syncControls() {
    search.value = state.q;
    country.value = state.country;
    openOnly.checked = state.openOnly;
    showDiscarded.checked = state.showDiscarded;
    for (const box of statusBoxes) box.checked = state.statuses.includes(box.value);
  }

  function syncCompanies(trs) {
    const names = new Set(trs.map((tr) => tr.cells[0].textContent));
    if (state.company) names.add(state.company);
    const sorted = [...names].sort((a, b) => a.localeCompare(b));
    const current = [...company.options].slice(1).map((option) => option.value);
    if (sorted.length !== current.length || sorted.some((name, i) => name !== current[i])) {
      company.replaceChildren(company.options[0]);
      for (const name of sorted) company.append(new Option(name, name));
    }
    company.value = state.company;
  }

  function refresh() {
    const body = document.getElementById("jobs");
    const trs = [...body.rows];
    syncCompanies(trs);
    const ids = computeView(trs.map(readRow), state);
    const shown = new Set(ids);
    const byId = new Map(trs.map((tr) => [tr.dataset.id, tr]));
    for (const tr of trs) tr.hidden = !shown.has(tr.dataset.id);
    for (const id of ids) body.append(byId.get(id));
    count.textContent = `${ids.length} of ${trs.length} jobs`;
    empty.hidden = ids.length > 0 || trs.length === 0;
    for (const th of headers) {
      const active = th.dataset.sort === state.sort;
      th.setAttribute("aria-sort", active ? (state.desc ? "descending" : "ascending") : "none");
    }
    const query = serializeState(state);
    history.replaceState(null, "", location.pathname + (query ? `?${query}` : ""));
    rememberList(location.search);
  }

  function change(next) {
    state = { ...state, ...next };
    refresh();
  }

  search.addEventListener("input", () => change({ q: search.value }));
  country.addEventListener("change", () => change({ country: country.value }));
  company.addEventListener("change", () => change({ company: company.value }));
  openOnly.addEventListener("change", () => change({ openOnly: openOnly.checked }));
  showDiscarded.addEventListener("change", () => change({ showDiscarded: showDiscarded.checked }));
  for (const box of statusBoxes) {
    box.addEventListener("change", () =>
      change({ statuses: statusBoxes.filter((b) => b.checked).map((b) => b.value) }),
    );
  }
  for (const button of document.querySelectorAll("#clear-filters, .clear-filters")) {
    button.addEventListener("click", () => {
      state = defaultState();
      syncControls();
      refresh();
    });
  }
  for (const th of headers) {
    th.querySelector("button").addEventListener("click", () => {
      const column = th.dataset.sort;
      change({ sort: column, desc: state.sort === column && !state.desc });
    });
  }

  syncControls();
  refresh();
  return refresh;
}
