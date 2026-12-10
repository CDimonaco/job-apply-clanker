const LIST_KEY = "clanker.list";

export function rememberList(search) {
  try {
    sessionStorage.setItem(LIST_KEY, search);
  } catch {
    // the back link then goes to the plain list
  }
}

// initJob points the back link at the list as the person left it and returns the page's id and a refresh
// that reloads the job view from the server.
export function initJob() {
  const view = document.getElementById("job-view");
  const id = view.dataset.id;
  let search = "";
  try {
    search = sessionStorage.getItem(LIST_KEY) ?? "";
  } catch {
    // keep the plain list
  }
  document.getElementById("back").href = `/${search}`;

  async function refresh() {
    const response = await fetch(`/jobs/${encodeURIComponent(id)}/view`, {
      headers: { Accept: "text/html" },
    });
    if (response.status === 404) {
      const notice = document.createElement("p");
      notice.className = "notice";
      notice.setAttribute("role", "alert");
      notice.textContent = "No job with this id";
      view.replaceChildren(notice);
      return;
    }
    if (!response.ok) return;
    const template = document.createElement("template");
    template.innerHTML = await response.text();
    view.replaceChildren(template.content);
  }

  return { id, refresh };
}
