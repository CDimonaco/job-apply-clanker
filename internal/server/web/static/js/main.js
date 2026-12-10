import { initFilters } from "./filters.js";
import { initJob } from "./job.js";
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

if (document.getElementById("job-view")) jobPage();
else listPage();
