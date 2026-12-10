import test from "node:test";
import assert from "node:assert/strict";
import { defaultState, parseState, serializeState } from "../static/js/state.js";

const parse = (query) => parseState(new URLSearchParams(query));

test("no parameters give the defaults", () => {
  assert.deepEqual(parse(""), defaultState());
  assert.equal(defaultState().openOnly, true);
  assert.equal(defaultState().showDiscarded, false);
  assert.equal(defaultState().sort, "company");
});

test("defaults are omitted from the output", () => {
  assert.equal(serializeState(defaultState()), "");
});

test("a full state survives a round trip", () => {
  const state = {
    statuses: ["APPLIED", "IN_PROGRESS"],
    country: "DE",
    company: "Cobalt Data",
    openOnly: false,
    showDiscarded: true,
    q: "tidwtr sam",
    sort: "updated",
    desc: true,
  };
  assert.deepEqual(parse(serializeState(state)), state);
});

test("statuses are written in the canonical order", () => {
  const state = { ...defaultState(), statuses: ["REJECTED", "APPLIED"] };
  assert.equal(serializeState(state), "status=APPLIED%2CREJECTED");
});

test("unknown keys and invalid values fall back to the defaults", () => {
  const got = parse("nope=1&status=MAYBE&sort=salary&dir=up&open=x&discarded=yes&country=&q=");
  assert.deepEqual(got, defaultState());
});

test("only the documented values change a flag", () => {
  assert.equal(parse("open=0").openOnly, false);
  assert.equal(parse("open=1").openOnly, true);
  assert.equal(parse("discarded=1").showDiscarded, true);
  assert.equal(parse("dir=desc").desc, true);
});

test("DISCARDED never enters statuses", () => {
  assert.deepEqual(parse("status=DISCARDED,APPLIED,bogus").statuses, ["APPLIED"]);
  assert.deepEqual(parse("status=DISCARDED").statuses, []);
});
