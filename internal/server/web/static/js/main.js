import { initApply } from "./apply.js";
import { initCV } from "./cv.js";
import { initFilters } from "./filters.js";
import { initJob } from "./job.js";
import { initReview } from "./review.js";
import { initStatus } from "./status.js";
import { startLive } from "./live.js";
import { applyPatch, resyncRows, upsertRow } from "./rows.js";

function listPage() {
  const refresh = initFilters();
  initStatus((html) => {
    upsertRow(html);
    refresh();
  });
  initApply((html) => {
    upsertRow(html);
    refresh();
  });
  startLive({
    onPatch(patch) {
      applyPatch(patch);
      refresh();
    },
    async onResync() {
      await resyncRows();
      refresh();
    },
  });
}

function jobPage() {
  const { id, refresh } = initJob();
  initStatus(refresh);
  initApply(refresh);
  startLive({
    onPatch({ ops }) {
      if (ops.some((op) => op.id === id)) refresh();
    },
    onResync: refresh,
  });
}

// changedState tells whether a patch for the reviewed job moved its application away from the state the page shows;
// the patch that follows the person's own decision, or a page load, carries the same state.
function changedState(op) {
  if (op.op === "remove") return true;
  const template = document.createElement("template");
  template.innerHTML = op.html;
  const state = template.content.querySelector("tr")?.dataset.apply ?? "";
  return state !== document.getElementById("review").dataset.state;
}

function reviewPage() {
  const { id, showStale } = initReview();
  startLive({
    onPatch({ ops }) {
      if (ops.some((op) => op.id === id && changedState(op))) showStale();
    },
    onResync: showStale,
  });
}

if (document.getElementById("cv-form")) initCV();
else if (document.getElementById("review")) reviewPage();
else if (document.getElementById("job-view")) jobPage();
else listPage();
