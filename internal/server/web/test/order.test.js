import test from "node:test";
import assert from "node:assert/strict";
import { compareKeys, insertIndex } from "../static/js/order.js";

const key = (company, title, id) => ({ company, title, id });

test("company first, then title, then id", () => {
  assert.equal(compareKeys(key("a", "z", "1"), key("b", "a", "0")), -1);
  assert.equal(compareKeys(key("a", "b", "1"), key("a", "a", "9")), 1);
  assert.equal(compareKeys(key("a", "a", "1"), key("a", "a", "2")), -1);
  assert.equal(compareKeys(key("a", "a", "1"), key("a", "a", "1")), 0);
});

test("a shorter company sorts before a longer one that starts with it", () => {
  assert.equal(compareKeys(key("ab", "x", "1"), key("abc", "a", "0")), -1);
});

const rows = [
  key("acme", "backend", "acme-backend"),
  key("cobalt", "sdk", "cobalt-sdk"),
  key("tidewater", "backend", "tidewater-backend"),
];

test("insert position in the middle, at the start and at the end", () => {
  assert.equal(insertIndex(rows, key("bravo", "x", "bravo-x")), 1);
  assert.equal(insertIndex(rows, key("aaa", "x", "aaa-x")), 0);
  assert.equal(insertIndex(rows, key("zeta", "x", "zeta-x")), 3);
});

test("into an empty list", () => {
  assert.equal(insertIndex([], key("a", "b", "c")), 0);
});

test("the same key lands after itself, so a replaced row keeps its place", () => {
  const without = rows.filter((r) => r.id !== "cobalt-sdk");
  assert.equal(insertIndex(without, rows[1]), 1);
});

test("equal company and title are ordered by id", () => {
  const same = [key("acme", "eng", "acme-eng"), key("acme", "eng", "acme-eng-3")];
  assert.equal(insertIndex(same, key("acme", "eng", "acme-eng-2")), 1);
});
