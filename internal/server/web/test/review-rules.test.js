import test from "node:test";
import assert from "node:assert/strict";
import {
  MAX_FEEDBACK,
  checkFeedback,
  countProblems,
  patchState,
  problem,
} from "../static/js/review-rules.js";

const yesNo = ["Yes", "No"];
const q = (fields) => ({
  id: "q",
  kind: "text",
  required: false,
  options: [],
  value: "",
  ...fields,
});

test("a valid choice has no problem", () => {
  assert.equal(problem(q({ kind: "choice", options: yesNo, required: true, value: "Yes" })), "");
});

test("a required answer that is empty, blank or an empty list is missing", () => {
  assert.equal(problem(q({ required: true, value: "" })), "required answer missing");
  assert.equal(problem(q({ required: true, value: "  \n" })), "required answer missing");
  assert.equal(
    problem(q({ kind: "multichoice", options: yesNo, required: true, value: [] })),
    "required answer missing",
  );
});

test("an optional empty answer is fine", () => {
  assert.equal(problem(q({ value: "" })), "");
  assert.equal(problem(q({ kind: "choice", options: yesNo, value: "" })), "");
  assert.equal(problem(q({ kind: "multichoice", options: yesNo, value: [] })), "");
});

test("a choice or boolean answer must be one of the options", () => {
  assert.equal(
    problem(q({ kind: "choice", options: yesNo, value: "Maybe" })),
    "answer is not one of the options",
  );
  assert.equal(
    problem(q({ kind: "boolean", options: yesNo, value: "Maybe" })),
    "answer is not one of the options",
  );
  assert.equal(problem(q({ kind: "boolean", options: [], value: "Maybe" })), "");
});

test("every element of a multichoice must be an option", () => {
  const options = ["EU", "UK"];
  assert.equal(problem(q({ kind: "multichoice", options, value: ["EU", "UK"] })), "");
  assert.equal(
    problem(q({ kind: "multichoice", options, value: ["EU", "US"] })),
    "answer is not one of the options",
  );
});

test("a list is not an answer to anything but a multichoice", () => {
  const message = "a list is not a valid answer to a single choice";
  assert.equal(problem(q({ kind: "choice", options: yesNo, value: ["Yes"] })), message);
  assert.equal(problem(q({ kind: "text", value: ["x"] })), message);
});

test("a file question never has a problem", () => {
  assert.equal(problem(q({ kind: "file", required: true, value: "" })), "");
});

test("text kinds ignore options", () => {
  assert.equal(problem(q({ kind: "text", options: yesNo, value: "anything" })), "");
  assert.equal(problem(q({ kind: "textarea", options: yesNo, value: "anything" })), "");
});

test("countProblems lists each problem with its question id", () => {
  const result = countProblems([
    q({ id: "a", required: true, value: "" }),
    q({ id: "b", value: "fine" }),
    q({ id: "c", kind: "choice", options: yesNo, value: "Maybe" }),
  ]);
  assert.equal(result.count, 2);
  assert.deepEqual(result.problems, [
    { id: "a", message: "required answer missing" },
    { id: "c", message: "answer is not one of the options" },
  ]);
  assert.equal(countProblems([]).count, 0);
});

test("feedback is trimmed and needs one to 2000 characters", () => {
  assert.equal(checkFeedback("  shorten it \n").feedback, "shorten it");
  assert.notEqual(checkFeedback("").error, "");
  assert.notEqual(checkFeedback(" \n\t ").error, "");
  assert.equal(checkFeedback("a".repeat(MAX_FEEDBACK)).error, "");
  assert.match(checkFeedback("a".repeat(MAX_FEEDBACK + 1)).error, /2001 characters/);
});

test("feedback keeps its newlines and counts characters, not code units", () => {
  assert.equal(checkFeedback("one\ntwo").feedback, "one\ntwo");
  assert.equal(checkFeedback("😀".repeat(MAX_FEEDBACK)).error, "");
  assert.notEqual(checkFeedback("😀".repeat(MAX_FEEDBACK + 1)).error, "");
});

test("patchState reads the application state of a row", () => {
  assert.equal(
    patchState(
      '<tr id="job-a" data-id="a" data-status="SUGGESTED" data-apply="ready" data-search="x">',
    ),
    "ready",
  );
  assert.equal(patchState('<tr id="job-a" data-apply="">'), "");
  assert.equal(patchState('<tr id="job-a">'), "");
  assert.equal(patchState(""), "");
});
