// Usage: node record.mjs <scene|all> [--out <dir>] [--work <dir>]
// Records the demo GIFs from a throwaway workspace. See README.md.
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { buildWorkspace } from "./data.mjs";
import { Browser, Recorder, Terminal, sleep, startUI, stopAll } from "./lib.mjs";
import { scenes } from "./scenes.mjs";

const here = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(here, "../../..");
const args = process.argv.slice(2);
const opt = (name, fallback) => (args.includes(name) ? args[args.indexOf(name) + 1] : fallback);
const out = path.resolve(opt("--out", path.join(here, "..")));
const work = path.resolve(opt("--work", "/tmp/clanker-demo"));
const names = args[0] && !args[0].startsWith("--") && args[0] !== "all" ? [args[0]] : Object.keys(scenes);

execFileSync("make", ["build"], { cwd: root, stdio: "ignore" });
const clanker = path.join(root, "bin", "clanker");

for (const name of names) {
  const scene = scenes[name];
  const ws = path.join(work, "jobs");
  const fixtures = path.join(work, "fixtures");
  const data = buildWorkspace(ws, clanker, fixtures);
  if (scene.fresh) {
    fs.rmSync(ws, { recursive: true, force: true });
    fs.mkdirSync(ws);
    fs.copyFileSync(path.join(fixtures, "tracker.md"), path.join(ws, "tracker.md"));
  }
  if (scene.prepare) scene.prepare({ ws, clanker, fixtures, ...data });
  const ui = scene.ui === false ? null : await startUI(clanker, ws);
  const W = scene.layout === "dual" ? { term: 480, br: 960, ...scene.widths } : { term: 1280, br: 1280 };
  const H = scene.layout === "dual" ? 720 : 720;
  const ctx = { ws, clanker, fixtures, ui, ...data, sleep };
  const panes = [];
  try {
    if (scene.layout !== "browser") {
      ctx.term = await Terminal.launch({ port: 9411, ttydPort: 7711, dir: path.join(work, "chrome-term"), cwd: ws, binDir: path.dirname(clanker), width: W.term, height: H, fontSize: scene.fontSize ?? 13 });
      panes.push({ browser: ctx.term.browser, width: W.term });
    }
    if (scene.layout !== "terminal") {
      ctx.br = await Browser.launch({ port: 9412, dir: path.join(work, "chrome-ui"), width: W.br, height: H, zoom: scene.layout === "dual" ? (scene.zoom ?? 0.74) : 1 });
      await ctx.br.showPointer();
      await ctx.br.goto(ui.url);
      await ctx.br.waitFor("document.readyState === 'complete'");
      panes.push({ browser: ctx.br, width: W.br });
    }
    const rec = new Recorder({ dir: path.join(work, "frames-" + name), panes, fps: scene.fps ?? 7 });
    ctx.cap = (text) => (rec.caption = text);
    ctx.cap(scene.start ?? "");
    rec.start();
    await scene.run(ctx);
    await rec.stop(2000);
    const r = rec.finish(path.join(out, name + ".gif"), { width: scene.width ?? (W.term + (scene.layout === "dual" ? W.br : 0)) , colors: scene.colors ?? 64 });
    console.log(`${name}.gif ${(r.bytes / 1e6).toFixed(2)} MB, ${r.seconds.toFixed(1)} s`);
  } finally {
    stopAll();
    await sleep(500);
  }
}
