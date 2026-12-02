import test from "node:test";
import assert from "node:assert/strict";
import { MAX_NOTE, checkNote, normalizeNote } from "../static/js/note.js";

test("newlines and tabs become spaces, runs collapse, ends are trimmed", () => {
  assert.equal(normalizeNote("  via\treferral\n\nfrom   Sam \r\n"), "via referral from Sam");
  assert.equal(normalizeNote(""), "");
  assert.equal(normalizeNote(" \n\t "), "");
});

test("text without whitespace noise is unchanged", () => {
  assert.equal(normalizeNote("call on Monday"), "call on Monday");
});

test("500 characters pass, 501 do not", () => {
  const ok = checkNote("a".repeat(MAX_NOTE));
  assert.equal(ok.error, "");
  assert.equal(ok.length, MAX_NOTE);
  const tooLong = checkNote("a".repeat(MAX_NOTE + 1));
  assert.match(tooLong.error, /501 characters/);
});

test("the limit counts characters after normalization", () => {
  const padded = "a".repeat(MAX_NOTE) + " \n \t ";
  assert.equal(checkNote(padded).error, "");
  assert.equal(checkNote("a  b").length, 3);
});

test("characters outside the BMP count once", () => {
  assert.equal(checkNote("😀".repeat(MAX_NOTE)).error, "");
  assert.notEqual(checkNote("😀".repeat(MAX_NOTE + 1)).error, "");
});
