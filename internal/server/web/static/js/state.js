export const STATUSES = [
  "SUGGESTED",
  "NOT_APPLIED",
  "APPLIED",
  "IN_PROGRESS",
  "OFFER",
  "REJECTED",
  "DECLINED",
  "DISCARDED",
];
export const FILTER_STATUSES = STATUSES.filter((status) => status !== "DISCARDED");
export const SORTS = ["company", "role", "location", "pay", "status", "updated"];

export function defaultState() {
  return {
    statuses: [],
    country: "",
    company: "",
    openOnly: true,
    showDiscarded: false,
    q: "",
    sort: "company",
    desc: false,
  };
}

export function parseState(params) {
  const state = defaultState();
  const wanted = (params.get("status") ?? "").split(",");
  state.statuses = FILTER_STATUSES.filter((status) => wanted.includes(status));
  state.country = params.get("country") ?? "";
  state.company = params.get("company") ?? "";
  state.openOnly = params.get("open") !== "0";
  state.showDiscarded = params.get("discarded") === "1";
  state.q = params.get("q") ?? "";
  const sort = params.get("sort");
  if (SORTS.includes(sort)) state.sort = sort;
  state.desc = params.get("dir") === "desc";
  return state;
}

export function serializeState(state) {
  const defaults = defaultState();
  const params = new URLSearchParams();
  if (state.statuses.length > 0) {
    params.set("status", FILTER_STATUSES.filter((s) => state.statuses.includes(s)).join(","));
  }
  if (state.country !== defaults.country) params.set("country", state.country);
  if (state.company !== defaults.company) params.set("company", state.company);
  if (!state.openOnly) params.set("open", "0");
  if (state.showDiscarded) params.set("discarded", "1");
  if (state.q !== defaults.q) params.set("q", state.q);
  if (state.sort !== defaults.sort) params.set("sort", state.sort);
  if (state.desc) params.set("dir", "desc");
  return params.toString();
}
