import test from "node:test";
import assert from "node:assert/strict";
import { computeView } from "../static/js/view.js";
import { defaultState } from "../static/js/state.js";

function row(id, over = {}) {
  return {
    id,
    company: id,
    title: "engineer",
    location: "",
    covers: [],
    pay: "",
    status: "NOT_APPLIED",
    updated: "",
    closed: false,
    search: id,
    ...over,
  };
}

const state = (over = {}) => ({ ...defaultState(), ...over });
const ids = (rows, over) => computeView(rows, state(over));

test("by default rows sort by company, title, id", () => {
  const rows = [
    row("b"),
    row("a", { title: "z" }),
    row("a2", { company: "a", title: "b" }),
    row("a1", { company: "a", title: "b" }),
  ];
  assert.deepEqual(ids(rows), ["a1", "a2", "a", "b"]);
});

test("status filter keeps the chosen statuses", () => {
  const rows = [row("a", { status: "APPLIED" }), row("b", { status: "OFFER" }), row("c")];
  assert.deepEqual(ids(rows, { statuses: ["APPLIED", "OFFER"] }), ["a", "b"]);
  assert.deepEqual(ids(rows, { statuses: [] }), ["a", "b", "c"]);
});

test("discarded rows show only with the toggle, and the status filter does not hide them", () => {
  const rows = [row("a"), row("d", { status: "DISCARDED" })];
  assert.deepEqual(ids(rows), ["a"]);
  assert.deepEqual(ids(rows, { showDiscarded: true }), ["a", "d"]);
  assert.deepEqual(ids(rows, { showDiscarded: true, statuses: ["APPLIED"] }), ["d"]);
});

test("open only hides closed rows", () => {
  const rows = [row("a"), row("c", { closed: true })];
  assert.deepEqual(ids(rows), ["a"]);
  assert.deepEqual(ids(rows, { openOnly: false }), ["a", "c"]);
});

test("country matches covers or GLOBAL, and never a row without locations", () => {
  const rows = [
    row("de", { covers: ["DE"] }),
    row("eu", { covers: ["DE", "EU", "FR"] }),
    row("us", { covers: ["US"] }),
    row("glob", { covers: ["GLOBAL"] }),
    row("none"),
  ];
  assert.deepEqual(ids(rows, { country: "DE" }), ["de", "eu", "glob"]);
  assert.deepEqual(ids(rows, { country: "EU" }), ["eu", "glob"]);
  assert.deepEqual(ids(rows, { country: "" }), ["de", "eu", "glob", "none", "us"]);
});

test("company filter is case-insensitive equality", () => {
  const rows = [row("a", { company: "cobalt data" }), row("b", { company: "cobalt" })];
  assert.deepEqual(ids(rows, { company: "Cobalt Data" }), ["a"]);
});

test("search keeps matching rows only, best match first", () => {
  const rows = [
    row("scattered", { search: "Tide Xwater Yagency" }),
    row("exact", { search: "Tidewater" }),
    row("other", { search: "Cobalt Data" }),
  ];
  assert.deepEqual(ids(rows, { q: "tidwtr" }), ["exact", "scattered"]);
});

test("search ties fall back to company, title, id", () => {
  const rows = [row("b", { search: "same" }), row("a", { search: "same" })];
  assert.deepEqual(ids(rows, { q: "same", desc: true }), ["a", "b"]);
});

test("search replaces the column sort and clearing it restores the sort", () => {
  const rows = [row("a", { search: "xx" }), row("b", { search: "ab" })];
  assert.deepEqual(ids(rows, { q: "ab", sort: "company" }), ["b"]);
  assert.deepEqual(ids(rows, { q: "", sort: "company", desc: true }), ["b", "a"]);
});

test("all filters combine", () => {
  const rows = [
    row("keep", { covers: ["DE"], status: "APPLIED", search: "cobalt" }),
    row("wrong-status", { covers: ["DE"], status: "OFFER", search: "cobalt" }),
    row("wrong-country", { covers: ["US"], status: "APPLIED", search: "cobalt" }),
    row("closed", { covers: ["DE"], status: "APPLIED", search: "cobalt", closed: true }),
    row("no-match", { covers: ["DE"], status: "APPLIED", search: "zzz" }),
  ];
  const got = ids(rows, { statuses: ["APPLIED"], country: "DE", q: "cobalt" });
  assert.deepEqual(got, ["keep"]);
});

const sortRows = [
  row("a", {
    company: "c",
    title: "t3",
    location: "FR",
    pay: "20",
    status: "OFFER",
    updated: "2026-01-03",
  }),
  row("b", {
    company: "a",
    title: "t2",
    location: "DE",
    pay: "",
    status: "SUGGESTED",
    updated: "",
  }),
  row("c", {
    company: "b",
    title: "t1",
    location: "IT",
    pay: "10",
    status: "APPLIED",
    updated: "2026-01-01",
  }),
];

test("every sort column, ascending and descending", () => {
  const cases = {
    company: [
      ["b", "c", "a"],
      ["a", "c", "b"],
    ],
    role: [
      ["c", "b", "a"],
      ["a", "b", "c"],
    ],
    location: [
      ["b", "a", "c"],
      ["c", "a", "b"],
    ],
    status: [
      ["b", "c", "a"],
      ["a", "c", "b"],
    ],
  };
  for (const [sort, [asc, desc]] of Object.entries(cases)) {
    assert.deepEqual(ids(sortRows, { sort }), asc, `${sort} asc`);
    assert.deepEqual(ids(sortRows, { sort, desc: true }), desc, `${sort} desc`);
  }
});

test("empty pay and empty updated sort last in both directions", () => {
  assert.deepEqual(ids(sortRows, { sort: "pay" }), ["c", "a", "b"]);
  assert.deepEqual(ids(sortRows, { sort: "pay", desc: true }), ["a", "c", "b"]);
  assert.deepEqual(ids(sortRows, { sort: "updated" }), ["c", "a", "b"]);
  assert.deepEqual(ids(sortRows, { sort: "updated", desc: true }), ["a", "c", "b"]);
});

test("pay sorts as text", () => {
  const rows = [row("x", { pay: "9" }), row("y", { pay: "10" })];
  assert.deepEqual(ids(rows, { sort: "pay" }), ["y", "x"]);
});

test("equal sort keys keep the company, title, id order in both directions", () => {
  const rows = [row("b", { status: "OFFER" }), row("a", { status: "OFFER" })];
  assert.deepEqual(ids(rows, { sort: "status", desc: true }), ["a", "b"]);
});
