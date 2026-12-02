import test from "node:test";
import assert from "node:assert/strict";
import { parsePatch } from "../static/js/patch.js";

test("rows become upserts and removed ids become removes, removes first", () => {
  const text = JSON.stringify({
    rows: { b: "<tr id='job-b'></tr>", a: "<tr id='job-a'></tr>" },
    removed: ["old"],
    skipped: 2,
  });
  assert.deepEqual(parsePatch(text), {
    ops: [
      { op: "remove", id: "old" },
      { op: "upsert", id: "a", html: "<tr id='job-a'></tr>" },
      { op: "upsert", id: "b", html: "<tr id='job-b'></tr>" },
    ],
    skipped: 2,
  });
});

test("unknown fields are ignored", () => {
  const got = parsePatch(JSON.stringify({ rows: {}, removed: [], skipped: 0, future: { x: 1 } }));
  assert.deepEqual(got, { ops: [], skipped: 0 });
});

test("missing fields mean no change", () => {
  assert.deepEqual(parsePatch("{}"), { ops: [], skipped: null });
});

test("wrong types are dropped one by one", () => {
  const text = JSON.stringify({
    rows: { a: 5, b: "<tr></tr>" },
    removed: ["x", 3, null],
    skipped: "many",
  });
  assert.deepEqual(parsePatch(text), {
    ops: [
      { op: "remove", id: "x" },
      { op: "upsert", id: "b", html: "<tr></tr>" },
    ],
    skipped: null,
  });
});

test("data that is not a patch gives no operations", () => {
  for (const text of ["", "nope", "null", "7", '"s"', "[1]"]) {
    assert.deepEqual(parsePatch(text), { ops: [], skipped: null }, text);
  }
});

test("a negative or fractional skipped count is ignored", () => {
  assert.equal(parsePatch('{"skipped":-1}').skipped, null);
  assert.equal(parsePatch('{"skipped":1.5}').skipped, null);
});
