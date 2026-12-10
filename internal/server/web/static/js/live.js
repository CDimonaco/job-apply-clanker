import { parsePatch } from "./patch.js";

// startLive follows /stream: onPatch gets each parsed patch, onResync runs after a reconnect.
export function startLive({ onPatch, onResync }) {
  const offline = document.getElementById("offline");
  const source = new EventSource("/stream");
  let wasOffline = false;

  source.addEventListener("open", () => {
    offline.hidden = true;
    if (wasOffline) {
      wasOffline = false;
      Promise.resolve(onResync()).catch(() => {});
    }
  });
  source.addEventListener("error", () => {
    wasOffline = true;
    offline.hidden = false;
  });
  source.addEventListener("patch", (event) => onPatch(parsePatch(event.data)));
}
