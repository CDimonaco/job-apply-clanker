import assert from "node:assert/strict";
import fs from "node:fs";
import { after, afterEach, before, beforeEach, describe, it } from "node:test";
import { noProblems } from "./check.js";
import { startEnvironment } from "./env.js";
import { BASE_CV, TAILORED_CV, zip } from "./workspace.js";

describe("base CV page", () => {
  let env, ws, ui, page;

  before(async () => {
    env = await startEnvironment();
    ({ ws, ui } = env);
    ws.write("upload/jane.md", BASE_CV);
    ws.write("upload/jane-2.md", TAILORED_CV);
    ws.write("upload/jane.docx", zip({ "word/document.xml": "<w:document/>" }));
    ws.write("upload/fake.pdf", "this is not a PDF");
  });
  after(() => env?.stop());
  beforeEach(async () => {
    fs.rmSync(ws.file("cv"), { recursive: true, force: true });
    fs.mkdirSync(ws.file("cv"));
    page = await env.browser.newPage();
    await page.goto(`${ui.base}/cv`);
  });
  afterEach(() => page.close());

  const uploaded = (kind) =>
    page.waitFor(`location.search === "?uploaded=${kind}" && document.readyState === "complete"`);

  it("uploads a chosen markdown file through the form", async () => {
    assert.match(await page.text("main, .window-pane"), /No base CV yet/);
    await page.chooseFile("#cv-file", [ws.file("upload/jane.md")]);
    await page.click('#cv-form button[type="submit"]');
    await uploaded("md");
    assert.match(await page.text(".notice"), /base\.md was updated/);
    assert.equal(await page.ev(`document.querySelector("pre.posting").textContent`), BASE_CV);
    assert.equal(ws.read("cv/base.md"), BASE_CV);
    noProblems(page);
  });

  it("keeps the previous file when a new one replaces it", async () => {
    ws.write("cv/base.md", BASE_CV);
    await page.chooseFile("#cv-file", [ws.file("upload/jane-2.md")]);
    await page.click('#cv-form button[type="submit"]');
    await uploaded("md");
    assert.equal(ws.read("cv/base.md"), TAILORED_CV);
    const previous = fs.readdirSync(ws.file("cv/previous"));
    assert.equal(previous.length, 1);
    assert.equal(ws.read(`cv/previous/${previous[0]}`), BASE_CV);
    noProblems(page);
  });

  it("uploads a Word file dropped on the drop area and asks for the conversion", async () => {
    await page.dropFile("#drop", ws.file("upload/jane.docx"));
    await uploaded("docx");
    assert.match(await page.text(".window-pane"), /base\.docx was stored/);
    assert.match(await page.text(".window-pane"), /cv\/base\.md is missing/);
    assert.deepEqual(
      fs.readFileSync(ws.file("cv/base.docx")),
      fs.readFileSync(ws.file("upload/jane.docx")),
    );
    noProblems(page);
  });

  it("refuses a file whose content does not match its name and saves nothing", async () => {
    await page.chooseFile("#cv-file", [ws.file("upload/fake.pdf")]);
    await page.click('#cv-form button[type="submit"]');
    await page.waitFor(`document.querySelector('.window-pane > [role="alert"]')`, "the error");
    assert.equal(
      await page.text('.window-pane > [role="alert"]'),
      "A .pdf file must start with the PDF signature.",
    );
    assert.deepEqual(fs.readdirSync(ws.file("cv")), []);
    noProblems(page, [/status of 400/]);
  });
});
