export function normalize(text) {
  return text.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();
}

const wordChar = /[\p{L}\p{N}]/u;

// ponytail: greedy left-to-right match, so the ranking can miss the best alignment; best-alignment DP if results rank badly.
function tokenScore(token, text) {
  let score = 0;
  let at = 0;
  let previous = -2;
  for (let i = 0; i < text.length && at < token.length; i++) {
    if (text[i] !== token[at]) continue;
    score += 1;
    if (i === previous + 1) score += 3;
    if (i === 0 || !wordChar.test(text[i - 1])) score += 2;
    previous = i;
    at++;
  }
  return at === token.length ? score : null;
}

// matchScore is null when a word of the query does not match text as a subsequence, else the summed score.
export function matchScore(query, text) {
  const tokens = normalize(query).split(/\s+/).filter(Boolean);
  const haystack = normalize(text);
  let total = 0;
  for (const token of tokens) {
    const score = tokenScore(token, haystack);
    if (score === null) return null;
    total += score;
  }
  return total;
}
