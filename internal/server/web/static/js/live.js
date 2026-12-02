import { parsePatch } from "./patch.js";
import { applyPatch, replaceTbody } from "./rows.js";

async function resync() {
  const response = await fetch("/rows", { headers: { Accept: "text/html" } });
  if (response.ok) replaceTbody(await response.text());
}

export function startLive() {
  const offline = document.getElementById("offline");
  const source = new EventSource("/stream");
  let wasOffline = false;

  source.addEventListener("open", () => {
    offline.hidden = true;
    if (wasOffline) {
      wasOffline = false;
      resync().catch(() => {});
    }
  });
  source.addEventListener("error", () => {
    wasOffline = true;
    offline.hidden = false;
  });
  source.addEventListener("patch", (event) => applyPatch(parsePatch(event.data)));
}
