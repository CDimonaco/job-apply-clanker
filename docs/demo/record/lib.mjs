// Helpers shared by the scenes: processes, Chrome over CDP, the terminal, the recorder.
import { spawn, execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";

export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const CHROME = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";

// Every process the run starts is remembered here and stopped by PID in stopAll.
const started = [];
export function track(child, what) {
  started.push({ pid: child.pid, what });
  return child;
}
export function stopAll() {
  for (const { pid } of started.reverse()) {
    try {
      process.kill(pid, "SIGTERM");
    } catch {
      // already gone
    }
  }
  started.length = 0;
}
for (const sig of ["SIGINT", "SIGTERM"]) process.on(sig, () => { stopAll(); process.exit(1); });
process.on("exit", stopAll);

async function waitHttp(url, tries = 100) {
  for (let i = 0; i < tries; i++) {
    try {
      return await fetch(url);
    } catch {
      await sleep(100);
    }
  }
  throw new Error("no answer from " + url);
}

// A tab of a headless Chrome of its own (one foreground tab: background tabs cannot be captured).
export class Browser {
  static async launch({ port, dir, width, height, zoom = 1 }) {
    const vw = Math.round(width / zoom), vh = Math.round(height / zoom);
    fs.rmSync(dir, { recursive: true, force: true });
    const child = track(
      spawn(CHROME, ["--headless=new", `--remote-debugging-port=${port}`, `--user-data-dir=${dir}`, `--window-size=${vw},${vh}`, "--force-device-scale-factor=1", "--hide-scrollbars", "--no-first-run", "--disable-gpu", "--disable-renderer-backgrounding", "--disable-background-timer-throttling", "--disable-backgrounding-occluded-windows", "--disable-features=CalculateNativeWinOcclusion", "about:blank"], { stdio: "ignore" }),
      "chrome " + port,
    );
    await waitHttp(`http://127.0.0.1:${port}/json/version`);
    const list = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
    const tab = list.find((t) => t.type === "page");
    const b = new Browser(tab.webSocketDebuggerUrl, vw, vh, zoom, child.pid);
    b.port = port;
    await b.ready;
    return b;
  }

  constructor(wsUrl, width, height, zoom, pid) {
    this.pid = pid;
    this.zoom = zoom;
    this.width = width;
    this.height = height;
    this.pending = new Map();
    this.nextId = 0;
    this.mouse = { x: width / 2, y: height / 2 };
    this.ws = new WebSocket(wsUrl);
    this.ws.onmessage = (m) => {
      const d = JSON.parse(m.data);
      if (d.id && this.pending.has(d.id)) {
        const { res, rej } = this.pending.get(d.id);
        this.pending.delete(d.id);
        d.error ? rej(new Error(JSON.stringify(d.error))) : res(d.result);
      }
    };
    this.ready = new Promise((r) => (this.ws.onopen = r)).then(async () => {
      await this.send("Page.enable");
      await this.send("Runtime.enable");
      await this.send("Emulation.setDeviceMetricsOverride", { width, height, deviceScaleFactor: 1, mobile: false });
    });
  }

  send(method, params = {}) {
    return new Promise((res, rej) => {
      const id = ++this.nextId;
      this.pending.set(id, { res, rej });
      this.ws.send(JSON.stringify({ id, method, params }));
    });
  }

  async ev(expression) {
    const r = await this.send("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true });
    if (r.exceptionDetails) throw new Error(JSON.stringify(r.exceptionDetails));
    return r.result.value;
  }

  async goto(url) {
    await this.send("Page.navigate", { url });
    await sleep(900);
  }

  // A capture that hangs (during a navigation) gives the previous frame again.
  async shot() {
    const grab = (async () => {
      const m = await this.send("Page.getLayoutMetrics");
      return this.send("Page.captureScreenshot", { format: "png", optimizeForSpeed: true, clip: { x: m.cssVisualViewport.pageX, y: m.cssVisualViewport.pageY, width: this.width, height: this.height, scale: this.zoom } });
    })();
    let r = await Promise.race([grab.catch(() => null), sleep(1500).then(() => null)]);
    for (let i = 0; !r && !this.lastShot && i < 40; i++) {
      await sleep(250);
      r = await this.send("Page.captureScreenshot", { format: "png", clip: { x: 0, y: 0, width: this.width, height: this.height, scale: this.zoom } }).catch(() => null);
    }
    if (!r) console.error(new Date().toISOString().slice(11, 19), "capture timed out on port", this.port);
    if (r) this.lastShot = Buffer.from(r.data, "base64");
    return this.lastShot;
  }

  // Draws a round pointer that follows the mouse, because headless screenshots have no cursor.
  async showPointer() {
    const src = `(() => {
      const dot = document.createElement("div");
      dot.style.cssText = "position:fixed;z-index:2147483647;width:22px;height:22px;margin:-11px 0 0 -11px;border-radius:50%;background:rgba(235,70,40,.5);border:2px solid #fff;box-shadow:0 0 0 1px #000;pointer-events:none;display:none;transition:transform .12s";
      document.addEventListener("DOMContentLoaded", () => document.documentElement.appendChild(dot));
      const css = document.createElement("style");
      css.textContent = "#jobs-table td:nth-child(2) { max-width: 26rem !important; }";
      document.addEventListener("DOMContentLoaded", () => document.head.appendChild(css));
      addEventListener("mousemove", (e) => { dot.style.display = "block"; dot.style.left = e.clientX + "px"; dot.style.top = e.clientY + "px"; }, true);
      addEventListener("mousedown", () => (dot.style.transform = "scale(.6)"), true);
      addEventListener("mouseup", () => (dot.style.transform = ""), true);
    })()`;
    await this.send("Page.addScriptToEvaluateOnNewDocument", { source: src });
  }

  async waitFor(expression, timeout = 15000) {
    const end = Date.now() + timeout;
    while (Date.now() < end) {
      try {
        if (await this.ev(expression)) return;
      } catch {
        // the page is still loading
      }
      await sleep(150);
    }
    throw new Error("timed out waiting for " + expression);
  }

  async glide(x, y, ms = 350) {
    const steps = Math.max(4, Math.round(ms / 40));
    const { x: x0, y: y0 } = this.mouse;
    for (let i = 1; i <= steps; i++) {
      const t = i / steps;
      const e = t * t * (3 - 2 * t);
      await this.send("Input.dispatchMouseEvent", { type: "mouseMoved", x: x0 + (x - x0) * e, y: y0 + (y - y0) * e });
      await sleep(ms / steps);
    }
    this.mouse = { x, y };
  }

  async center(sel) {
    return this.ev(`(() => { const e = document.querySelector(${JSON.stringify(sel)}); if (!e) throw new Error("no ${sel.replace(/"/g, "'")}"); let b = e.getBoundingClientRect(); if (b.top < 20 || b.bottom > innerHeight - 20) { scrollBy(0, b.top - innerHeight / 2); b = e.getBoundingClientRect(); } return { x: b.x + b.width / 2, y: b.y + b.height / 2 }; })()`);
  }

  async click(sel, pause = 350) {
    const { x, y } = await this.center(sel);
    await this.glide(x, y);
    await sleep(120);
    for (const type of ["mousePressed", "mouseReleased"]) {
      await this.send("Input.dispatchMouseEvent", { type, x, y, button: "left", clickCount: 1 });
      await sleep(70);
    }
    await sleep(pause);
  }

  async focusType(sel, text, { clear = false, delay = 80 } = {}) {
    await this.ev(`(() => { const e = document.querySelector(${JSON.stringify(sel)}); e.focus(); ${clear ? "e.select();" : ""} })()`);
    await typeKeys(this, text, delay);
  }

  async scroll(dy, ms = 600) {
    const steps = 12;
    for (let i = 0; i < steps; i++) {
      await this.send("Input.dispatchMouseEvent", { type: "mouseWheel", x: this.mouse.x, y: this.mouse.y, deltaX: 0, deltaY: dy / steps });
      await sleep(ms / steps);
    }
  }

  async setFile(sel, file) {
    await this.send("DOM.enable");
    const { root } = await this.send("DOM.getDocument", { depth: 0 });
    const { nodeId } = await this.send("DOM.querySelector", { nodeId: root.nodeId, selector: sel });
    await this.send("DOM.setFileInputFiles", { files: [file], nodeId });
  }

  // Scrolls the page smoothly until the element is near the top (or to a number of pixels).
  async scrollTo(target, ms = 700) {
    const y = typeof target === "number" ? target : await this.ev(`(() => { const e = document.querySelector(${JSON.stringify(target)}); return Math.max(0, e.getBoundingClientRect().top + scrollY - 70); })()`);
    const y0 = await this.ev("scrollY");
    const steps = 14;
    for (let i = 1; i <= steps; i++) {
      const t = i / steps;
      await this.ev(`scrollTo(0, ${y0 + (y - y0) * t * t * (3 - 2 * t)})`);
      await sleep(ms / steps);
    }
  }

  // Sets a <select> the way a person would choose from it (the native popup cannot be captured).
  async choose(sel, value, pause = 500) {
    const { x, y } = await this.center(sel);
    await this.glide(x, y);
    await sleep(250);
    await this.ev(`(() => { const e = document.querySelector(${JSON.stringify(sel)}); e.value = ${JSON.stringify(value)}; e.dispatchEvent(new Event("change", { bubbles: true })); })()`);
    await sleep(pause);
  }
}

export async function typeKeys(target, text, delay = 80) {
  for (const ch of text) {
    const enter = ch === "\n";
    const params = enter ? { key: "Enter", code: "Enter", windowsVirtualKeyCode: 13, text: "\r" } : { key: ch, text: ch };
    await target.send("Input.dispatchKeyEvent", { type: "keyDown", ...params });
    await target.send("Input.dispatchKeyEvent", { type: "keyUp", ...params, text: undefined });
    await sleep(delay * (0.6 + Math.random() * 0.8));
  }
}

// A real zsh in a ttyd page, with a short prompt and the clanker binary on PATH.
export class Terminal {
  static async launch({ port, ttydPort, dir, cwd, binDir, width, height, fontSize = 13 }) {
    const theme = JSON.stringify({ background: "#16181d", foreground: "#e6e6e6", cursor: "#f5c542", green: "#7ec16e", brightGreen: "#9bd98c", blue: "#6aa5ff", brightBlack: "#8a8f98", cyan: "#5fcfd1", yellow: "#e5c07b", red: "#e06c75" });
    const ttyd = track(
      spawn("ttyd", ["-p", String(ttydPort), "-W", "-i", "127.0.0.1", "-w", cwd, "-t", `fontSize=${fontSize}`, "-t", "fontFamily=Menlo, Monaco, monospace", "-t", `theme=${theme}`, "-t", "rendererType=dom", "-t", "cursorBlink=true", "-t", "disableLeaveAlert=true", "zsh", "-f", "-o", "interactive_comments"], {
        stdio: "ignore",
        env: { ...process.env, PATH: `${binDir}:${process.env.PATH}`, PS1: "%F{cyan}jobs%f %F{green}$%f ", PROMPT_EOL_MARK: "", LANG: "en_US.UTF-8", CLANKER_WORKSPACE: "" },
      }),
      "ttyd " + ttydPort,
    );
    await waitHttp(`http://127.0.0.1:${ttydPort}/`);
    const browser = await Browser.launch({ port, dir, width, height });
    await browser.goto(`http://127.0.0.1:${ttydPort}/`);
    await browser.waitFor("!!window.term && term.buffer.active.length > 0");
    const t = new Terminal(browser, ttyd.pid);
    await sleep(500);
    await t.type("clear\n", 20);
    await sleep(300);
    return t;
  }

  constructor(browser, pid) {
    this.browser = browser;
    this.pid = pid;
  }

  async type(text, delay = 45) {
    await this.browser.ev("document.querySelector('.xterm-helper-textarea').focus()");
    await typeKeys(this.browser, text, delay);
  }

  // Types a command line, as a person would, and presses Enter.
  async run(cmd, { before = 500, after = 400 } = {}) {
    await sleep(before);
    await this.type(cmd + "\n");
    await sleep(after);
  }

  async comment(text) {
    await this.run("# " + text, { before: 400, after: 250 });
  }

  async ctrlC() {
    await this.browser.send("Input.dispatchKeyEvent", { type: "keyDown", key: "c", code: "KeyC", modifiers: 2, windowsVirtualKeyCode: 67, text: "\x03" });
    await this.browser.send("Input.dispatchKeyEvent", { type: "keyUp", key: "c", code: "KeyC", modifiers: 2, windowsVirtualKeyCode: 67 });
  }

  text() {
    return this.browser.ev("(() => { const b = term.buffer.active; let s = ''; for (let i = 0; i < b.length; i++) { s += b.getLine(i).translateToString(true); if (!(b.getLine(i + 1)?.isWrapped)) s += '\\n'; } return s; })()");
  }

  async waitText(needle, timeout = 20000) {
    const end = Date.now() + timeout;
    while (Date.now() < end) {
      if ((await this.text()).includes(needle)) return;
      await sleep(150);
    }
    throw new Error("terminal never showed " + needle);
  }
}

// The clanker UI of the workspace, as a child process; returns the sign-in link.
export async function startUI(clanker, ws) {
  const child = track(spawn(clanker, ["ui", "--no-open"], { cwd: ws, stdio: ["ignore", "pipe", "ignore"] }), "clanker ui");
  let out = "";
  child.stdout.on("data", (d) => (out += d));
  for (let i = 0; i < 100; i++) {
    const m = out.match(/open (http:\/\/127\.0\.0\.1:\d+\/auth\?token=\w+)/);
    if (m) return { url: m[1], origin: new URL(m[1]).origin };
    await sleep(100);
  }
  throw new Error("clanker ui did not start");
}

// Frames of the panes are captured on every tick with the caption of the moment, then joined into a GIF.
export class Recorder {
  constructor({ dir, panes, fps = 7 }) {
    this.dir = dir;
    this.panes = panes; // [{ browser, width }]
    this.fps = fps;
    this.frames = [];
    this.caption = "";
    this.running = false;
    fs.rmSync(dir, { recursive: true, force: true });
    fs.mkdirSync(dir, { recursive: true });
  }

  start() {
    this.running = true;
    this.t0 = Date.now();
    this.loop = (async () => {
      while (this.running) {
        const t = Date.now();
        const n = this.frames.length;
        const shots = await Promise.all(this.panes.map((p) => p.browser.shot()));
        shots.forEach((s, i) => fs.writeFileSync(path.join(this.dir, `${String(n).padStart(5, "0")}-${i}.png`), s));
        this.frames.push({ at: t - this.t0, caption: this.caption });
        await sleep(Math.max(0, 1000 / this.fps - (Date.now() - t)));
      }
    })();
  }

  async stop(holdMs = 2000) {
    this.running = false;
    await this.loop;
    this.holdMs = holdMs;
  }

  // Joins the panes and the caption bar of every frame, then makes the GIF.
  finish(out, { width, height, colors = 64 }) {
    const total = this.panes.reduce((w, p) => w + p.width, 0);
    const bar = 56;
    const caps = [...new Set(this.frames.map((f) => f.caption))];
    caps.forEach((c, i) =>
      execFileSync("magick", ["-size", `${total}x${bar}`, "xc:#0f1115", "-fill", "#f2f2f2", "-font", "/System/Library/Fonts/HelveticaNeue.ttc", "-pointsize", "26", "-gravity", "West", "-annotate", "+24+0", c, path.join(this.dir, `cap-${i}.png`)]),
    );
    const list = [];
    this.frames.forEach((f, n) => {
      const parts = this.panes.map((_, i) => path.join(this.dir, `${String(n).padStart(5, "0")}-${i}.png`));
      const o = path.join(this.dir, `out-${String(n).padStart(5, "0")}.png`);
      execFileSync("magick", [path.join(this.dir, `cap-${caps.indexOf(f.caption)}.png`), "(", ...parts, "+append", ")", "-append", o]);
      const next = Math.min(this.frames[n + 1]?.at ?? f.at + this.holdMs, f.at + Math.max(1500, this.frames[n + 1] ? 0 : this.holdMs));
      list.push(`file '${o}'\nduration ${((next - f.at) / 1000).toFixed(3)}`);
    });
    list.push(`file '${path.join(this.dir, `out-${String(this.frames.length - 1).padStart(5, "0")}.png`)}'`);
    fs.writeFileSync(path.join(this.dir, "list.txt"), list.join("\n"));
    const vf = `fps=${this.fps},scale=${width}:-1:flags=lanczos,split[a][b];[a]palettegen=max_colors=${colors}:stats_mode=diff[p];[b][p]paletteuse=dither=none:diff_mode=rectangle`;
    execFileSync("ffmpeg", ["-y", "-v", "error", "-f", "concat", "-safe", "0", "-i", path.join(this.dir, "list.txt"), "-vf", vf, out]);
    execFileSync("gifsicle", ["-O3", "--lossy=30", "-b", out]);
    return { seconds: (this.frames.at(-1).at + this.holdMs) / 1000, bytes: fs.statSync(out).size };
  }
}
