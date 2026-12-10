import { initFilters } from "./filters.js";
import { initStatus } from "./status.js";
import { startLive } from "./live.js";
import { applyPatch, resyncRows, upsertRow } from "./rows.js";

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
