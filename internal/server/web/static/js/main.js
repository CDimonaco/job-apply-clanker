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
  startLive({
    onPatch({ ops }) {
      if (ops.some((op) => op.id === id)) refresh();
    },
    onResync: refresh,
  });
}

function reviewPage() {
  const { id, showStale } = initReview();
  startLive({
    onPatch({ ops }) {
      if (ops.some((op) => op.id === id)) showStale();
    },
    onResync: showStale,
  });
}

if (document.getElementById("cv-form")) initCV();
else if (document.getElementById("review")) reviewPage();
else if (document.getElementById("job-view")) jobPage();
else listPage();
