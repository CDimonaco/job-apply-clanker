import assert from "node:assert/strict";

// noProblems fails when the page logged an exception or an error, except the failed requests the test expects.
export function noProblems(page, expected = []) {
  const unexpected = page.problems.filter(
    (p) => !/favicon\.ico/.test(p) && !expected.some((pattern) => pattern.test(p)),
  );
  assert.deepEqual(unexpected, [], "the page logged errors");
}

export const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
