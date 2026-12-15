import fs from "node:fs";
import { startBrowser } from "./browser.js";
import { CLANKER, createWorkspace } from "./workspace.js";

const chrome = process.env.CHROME;

if (!chrome || !fs.existsSync(chrome) || !fs.existsSync(CLANKER)) {
  throw new Error(
    'the browser tests need a built clanker and the pinned Chrome: run them with "make e2e"',
  );
}

// startEnvironment makes a workspace and a browser signed in to the UI that serves it.
export async function startEnvironment() {
  const ws = createWorkspace();
  let browser;
  const stop = async () => {
    await browser?.stop();
    await ws.stop();
  };
  try {
    browser = await startBrowser(chrome, process.env.E2E_SHOTS);
    const ui = await ws.startUI();
    const signIn = await browser.newPage();
    await signIn.goto(ui.signIn);
    await signIn.close();
    return { ws, browser, ui, stop };
  } catch (error) {
    await stop();
    throw error;
  }
}
