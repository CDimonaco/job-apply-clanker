import { spawn } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

// startBrowser runs a headless Chrome with a throwaway profile and returns a factory for pages.
export async function startBrowser(chrome, shots) {
  const profile = fs.mkdtempSync(path.join(os.tmpdir(), "clanker-e2e-chrome-"));
  const args = [
    "--headless=new",
    "--remote-debugging-port=0",
    `--user-data-dir=${profile}`,
    "--no-first-run",
    "--no-default-browser-check",
    "--window-size=1280,900",
    "about:blank",
  ];
  if (process.env.CI || process.getuid?.() === 0) args.push("--no-sandbox");
  const child = spawn(chrome, args, { stdio: ["ignore", "ignore", "pipe"] });
  const port = await new Promise((resolve, reject) => {
    let seen = "";
    const timer = setTimeout(() => reject(new Error(`Chrome did not start: ${seen}`)), 20000);
    child.stderr.on("data", (chunk) => {
      seen += chunk;
      const match = /DevTools listening on ws:\/\/127\.0\.0\.1:(\d+)/.exec(seen);
      if (match) {
        clearTimeout(timer);
        resolve(match[1]);
      }
    });
    child.on("exit", (code) => reject(new Error(`Chrome exited with ${code}: ${seen}`)));
  });
  const pages = new Set();

  return {
    port,
    async newPage() {
      const target = await (
        await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, { method: "PUT" })
      ).json();
      const page = await openPage(port, target, shots);
      pages.add(page);
      return page;
    },
    async stop() {
      for (const page of pages) await page.close().catch(() => {});
      child.removeAllListeners("exit");
      child.kill();
      await new Promise((resolve) =>
        child.exitCode === null ? child.once("exit", resolve) : resolve(),
      );
      fs.rmSync(profile, { recursive: true, force: true });
    },
  };
}

async function openPage(port, target, shots) {
  const ws = new WebSocket(target.webSocketDebuggerUrl);
  await new Promise((resolve, reject) => {
    ws.onopen = resolve;
    ws.onerror = reject;
  });
  let nextId = 0;
  const pending = new Map();
  const problems = [];
  let onLoad = () => {};
  ws.onmessage = (message) => {
    const data = JSON.parse(message.data);
    if (data.id && pending.has(data.id)) {
      const { resolve, reject } = pending.get(data.id);
      pending.delete(data.id);
      if (data.error) reject(new Error(`${data.error.message} ${data.error.data ?? ""}`));
      else resolve(data.result);
      return;
    }
    const { method, params } = data;
    if (method === "Page.loadEventFired") onLoad();
    else if (method === "Runtime.exceptionThrown") {
      problems.push(
        `exception: ${params.exceptionDetails.exception?.description ?? params.exceptionDetails.text}`,
      );
    } else if (method === "Runtime.consoleAPICalled" && params.type === "error") {
      problems.push(`console.error: ${params.args.map((a) => a.value ?? a.description).join(" ")}`);
    } else if (method === "Log.entryAdded" && params.entry.level === "error") {
      problems.push(`log: ${params.entry.text} ${params.entry.url ?? ""}`.trim());
    }
  };
  const send = (method, params = {}) =>
    new Promise((resolve, reject) => {
      const id = ++nextId;
      pending.set(id, { resolve, reject });
      ws.send(JSON.stringify({ id, method, params }));
    });
  for (const domain of ["Runtime", "Log", "Page", "DOM"]) await send(`${domain}.enable`);

  const page = {
    problems,
    send,
    // ev evaluates an expression in the page and returns its value.
    async ev(expression) {
      const result = await send("Runtime.evaluate", {
        expression,
        returnByValue: true,
        awaitPromise: true,
      });
      if (result.exceptionDetails) {
        throw new Error(result.exceptionDetails.exception?.description ?? "evaluation failed");
      }
      return result.result.value;
    },
    // goto resolves on the load event, when the module scripts have run and their listeners are attached.
    async goto(url) {
      let timer;
      const loaded = new Promise((resolve, reject) => {
        onLoad = resolve;
        timer = setTimeout(() => reject(new Error(`${url} did not load`)), 15000);
      });
      try {
        const { errorText } = await send("Page.navigate", { url });
        if (errorText) throw new Error(`${url}: ${errorText}`);
        await loaded;
      } finally {
        clearTimeout(timer);
      }
    },
    // waitFor polls an expression until it is truthy and returns its value.
    async waitFor(expression, what = expression, timeout = 8000) {
      const start = Date.now();
      let last;
      while (Date.now() - start < timeout) {
        try {
          last = await page.ev(expression);
          if (last) return last;
        } catch (error) {
          last = error.message;
        }
        await sleep(50);
      }
      throw new Error(`timed out waiting for ${what} (last value: ${JSON.stringify(last)})`);
    },
    async point(selector) {
      return page.ev(`(() => {
        const e = document.querySelector(${JSON.stringify(selector)});
        if (!e) throw new Error("no element for " + ${JSON.stringify(selector)});
        e.scrollIntoView({ block: "center" });
        const b = e.getBoundingClientRect();
        return { x: b.x + b.width / 2, y: b.y + b.height / 2 };
      })()`);
    },
    // click sends real mouse events to the middle of the element. Right after a scroll Chrome may still route
    // the press or the release to what was there before, the CV iframe in its own process included. When no
    // click event fired the page did nothing, so it is safe to try again; one on another element is an error.
    async click(selector) {
      // Chrome holds back the input of a tab in the background.
      await send("Page.bringToFront");
      const target = JSON.stringify(selector);
      for (let i = 0; i < 50; i++) {
        const at = await page.point(selector);
        await page.ev(`(() => {
          window.e2eClick = "none";
          document.addEventListener("click", (event) => {
            const hit = event.target.closest(${target}) === document.querySelector(${target});
            window.e2eClick = hit ? "hit" : event.target.outerHTML.slice(0, 120);
          }, { capture: true, once: true });
        })()`);
        await send("Input.dispatchMouseEvent", { type: "mouseMoved", ...at });
        for (const type of ["mousePressed", "mouseReleased"]) {
          await send("Input.dispatchMouseEvent", { type, ...at, button: "left", clickCount: 1 });
        }
        // A click that opened another page took the variable, or the whole context, with it.
        const result = await page.ev("window.e2eClick ?? 'hit'").catch(() => "hit");
        if (result === "hit") return;
        if (result !== "none") throw new Error(`the click on ${selector} landed on ${result}`);
        await sleep(20);
      }
      throw new Error(`the click on ${selector} never reached the page`);
    },
    // type replaces the content of a field with text, as the keyboard would.
    async type(selector, text) {
      await page.ev(
        `(() => { const e = document.querySelector(${JSON.stringify(selector)}); e.focus(); e.select(); })()`,
      );
      if (text === "") {
        await send("Input.dispatchKeyEvent", {
          type: "keyDown",
          key: "Backspace",
          code: "Backspace",
          windowsVirtualKeyCode: 8,
        });
        await send("Input.dispatchKeyEvent", {
          type: "keyUp",
          key: "Backspace",
          code: "Backspace",
          windowsVirtualKeyCode: 8,
        });
      } else {
        await send("Input.insertText", { text });
      }
    },
    async press(key) {
      const codes = { Enter: 13, Escape: 27 };
      const text = key === "Enter" ? "\r" : undefined;
      await send("Input.dispatchKeyEvent", {
        type: "keyDown",
        key,
        code: key,
        windowsVirtualKeyCode: codes[key],
        text,
      });
      await send("Input.dispatchKeyEvent", {
        type: "keyUp",
        key,
        code: key,
        windowsVirtualKeyCode: codes[key],
      });
    },
    async text(selector) {
      return page.ev(`document.querySelector(${JSON.stringify(selector)})?.innerText ?? null`);
    },
    // chooseFile puts files on a file input, like the picker does.
    async chooseFile(selector, files) {
      const { root } = await send("DOM.getDocument");
      const { nodeId } = await send("DOM.querySelector", { nodeId: root.nodeId, selector });
      await send("DOM.setFileInputFiles", { files, nodeId });
    },
    // dropFile drags a file from the desktop onto the element.
    async dropFile(selector, file) {
      const { x, y } = await page.point(selector);
      const data = { items: [], files: [file], dragOperationsMask: 1 };
      for (const type of ["dragEnter", "dragOver", "drop"]) {
        await send("Input.dispatchDragEvent", { type, x, y, data });
      }
    },
    // frameText reads the text of the iframe whose address contains part.
    async frameText(part) {
      const targets = await (await fetch(`http://127.0.0.1:${port}/json`)).json();
      const frame = targets.find((t) => t.type === "iframe" && t.url.includes(part));
      if (!frame) return null;
      const socket = new WebSocket(frame.webSocketDebuggerUrl);
      await new Promise((resolve) => (socket.onopen = resolve));
      const value = await new Promise((resolve) => {
        socket.onmessage = (m) => resolve(JSON.parse(m.data).result?.result?.value ?? null);
        socket.send(
          JSON.stringify({
            id: 1,
            method: "Runtime.evaluate",
            params: {
              expression: "document.readyState === 'complete' ? document.body.innerText : null",
              returnByValue: true,
            },
          }),
        );
      });
      socket.close();
      return value;
    },
    async shot(name) {
      if (!shots) return;
      fs.mkdirSync(shots, { recursive: true });
      const { data } = await send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(path.join(shots, `${name}.png`), Buffer.from(data, "base64"));
    },
    async close() {
      ws.close();
      await fetch(`http://127.0.0.1:${port}/json/close/${target.id}`).catch(() => {});
    },
  };
  return page;
}
