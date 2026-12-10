import { parsePatch } from "./patch.js";

// showListener sets the line about the waiting agent from the JSON of a listener message.
function showListener(text) {
  const line = document.getElementById("listener");
  if (!line) return;
  try {
    const { state, text: words } = JSON.parse(text);
    if (typeof state !== "string" || typeof words !== "string") return;
    line.dataset.state = state;
    line.textContent = words;
  } catch {
    // keep the line as it is
  }
}

async function refreshListener() {
  const response = await fetch("/listener");
  if (response.ok) showListener(await response.text());
}

// startLive follows /stream: onPatch gets each parsed patch, onResync runs after a reconnect.
export function startLive({ onPatch, onResync }) {
  const offline = document.getElementById("offline");
  const source = new EventSource("/stream");
  const resync = () => Promise.all([refreshListener(), onResync()]);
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
  source.addEventListener("patch", (event) => onPatch(parsePatch(event.data)));
  source.addEventListener("listener", (event) => showListener(event.data));
}
