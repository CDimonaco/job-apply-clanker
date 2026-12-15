export const MAX_FEEDBACK = 2000;

// problem must stay equal to Question.Problem in internal/answers/answers.go.
export function problem({ kind, options, required, value }) {
  if (kind === "file") return "";
  let values = [];
  if (Array.isArray(value)) {
    if (kind !== "multichoice") return "a list is not a valid answer to a single choice";
    values = value;
  } else if (value.trim() !== "") {
    values = [value];
  }
  if (values.length === 0) return required ? "required answer missing" : "";
  if (options.length > 0 && kind !== "text" && kind !== "textarea") {
    if (values.some((v) => !options.includes(v))) return "answer is not one of the options";
  }
  return "";
}

export function countProblems(questions) {
  const problems = [];
  for (const question of questions) {
    const message = problem(question);
    if (message !== "") problems.push({ id: question.id, message });
  }
  return { count: problems.length, problems };
}

// normalizeFeedback must stay equal to normalizeFeedback in internal/server/review.go.
export function checkFeedback(text) {
  const feedback = text.trim();
  const length = [...feedback].length;
  if (length === 0) return { feedback, length, error: "Write a comment to request changes." };
  if (length > MAX_FEEDBACK) {
    return {
      feedback,
      length,
      error: `The comment is ${length} characters; the limit is ${MAX_FEEDBACK}.`,
    };
  }
  return { feedback, length, error: "" };
}

// patchState reads the application state out of the row html of a live patch, "" when the row has none.
export function patchState(html) {
  return /\sdata-apply="([^"]*)"/.exec(html)?.[1] ?? "";
}
