import test from "node:test";
import assert from "node:assert/strict";
import { matchScore, normalize } from "../static/js/fuzzy.js";

test("normalize lowercases and strips accents", () => {
  assert.equal(normalize("Zürich ÉCOLE"), "zurich ecole");
});

test("characters in order, not adjacent, match", () => {
  assert.notEqual(matchScore("tidwtr", "Tidewater"), null);
});

test("each word of the query may match anywhere in the text", () => {
  assert.notEqual(matchScore("sam call", "Cobalt Data\nrecruiter call with Sam"), null);
});

test("accents and case are ignored", () => {
  assert.notEqual(matchScore("zurich", "Zürich"), null);
  assert.notEqual(matchScore("ZURICH", "zürich"), null);
});

test("a token that does not match gives null", () => {
  assert.equal(matchScore("tide xyz", "Tidewater"), null);
  assert.equal(matchScore("retaw", "Tidewater"), null);
});

test("adjacent and word-start matches score higher than scattered ones", () => {
  const adjacent = matchScore("cob", "Cobalt Data");
  const scattered = matchScore("cob", "c-x-o-x-b");
  assert.ok(adjacent > scattered);
  const wordStart = matchScore("cd", "Cobalt Data");
  const midWord = matchScore("cd", "Accord");
  assert.ok(wordStart > midWord);
});

test("an empty query matches everything", () => {
  assert.equal(matchScore("", "anything"), 0);
  assert.equal(matchScore("   ", "anything"), 0);
  assert.equal(matchScore("", ""), 0);
});
