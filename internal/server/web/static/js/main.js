import { initStatus } from "./status.js";
import { startLive } from "./live.js";
import { applyPatch, resyncRows, upsertRow } from "./rows.js";

function afterChange() {}

initStatus((html) => {
  upsertRow(html);
  afterChange();
});
startLive({
  onPatch(patch) {
    applyPatch(patch);
    afterChange();
  },
  async onResync() {
    await resyncRows();
    afterChange();
  },
});
