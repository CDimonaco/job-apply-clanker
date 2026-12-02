export const MAX_NOTE = 500;

export function normalizeNote(text) {
  return text.replace(/[\t\n\v\f\r ]+/g, " ").trim();
}

export function checkNote(text) {
  const note = normalizeNote(text);
  const length = [...note].length;
  if (length > MAX_NOTE) {
    return { note, length, error: `The note is ${length} characters; the limit is ${MAX_NOTE}.` };
  }
  return { note, length, error: "" };
}
