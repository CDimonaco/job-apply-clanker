// A row key is {company, title, id}, the lowercased sort fields the server puts on each row.
export function compareKeys(a, b) {
  for (const field of ["company", "title", "id"]) {
    if (a[field] < b[field]) return -1;
    if (a[field] > b[field]) return 1;
  }
  return 0;
}

// insertIndex is where key goes in keys, which are already in order: before the first larger one.
export function insertIndex(keys, key) {
  const at = keys.findIndex((existing) => compareKeys(existing, key) > 0);
  return at === -1 ? keys.length : at;
}
