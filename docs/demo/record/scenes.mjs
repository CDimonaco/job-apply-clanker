// One entry per GIF: the layout, and the storyboard as plain steps. ctx.cap(text) sets the caption bar.
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";

const run = (ctx, ...args) => execFileSync(ctx.clanker, ["--workspace", ctx.ws, ...args], { encoding: "utf8" });

// The state the person finds when the agent has already prepared an application (not shown in the GIF).
function prepared({ ws, fixtures, clanker }, id, dir) {
  const app = path.join(ws, "applications", id);
  fs.mkdirSync(app, { recursive: true });
  for (const f of ["cv.md", "answers.yaml"]) fs.copyFileSync(path.join(fixtures, dir, f), path.join(app, f));
  const c = (...a) => execFileSync(clanker, ["--workspace", ws, ...a], { encoding: "utf8" });
  c("apply", "state", id, "drafting");
  c("cv", "html", path.join(app, "cv.md"));
  c("apply", "state", id, "ready");
}

const hasText = (sel, text) => `(document.querySelector(${JSON.stringify(sel)})?.textContent ?? "").includes(${JSON.stringify(text)})`;
const listening = hasText("#listener", "Agent listening");

export const scenes = {
  hero: {
    layout: "dual",
    start: "An agent listens for what you do in the UI",
    async run(ctx) {
      const { term, br, cap, sleep, cobalt: id } = ctx;
      await term.comment("agent: listening for the UI");
      await term.run("clanker events --wait --timeout 30m", { after: 300 });
      await br.waitFor(listening);
      cap("The page shows that an agent is listening");
      await sleep(1500);
      cap("Fuzzy search finds a job from a few letters");
      await br.click("#search");
      await br.focusType("#search", "cbltdt", { delay: 140 });
      await sleep(1400);
      await br.focusType("#search", "", { clear: true });
      await br.send("Input.dispatchKeyEvent", { type: "keyDown", key: "Backspace", code: "Backspace", windowsVirtualKeyCode: 8 });
      await br.send("Input.dispatchKeyEvent", { type: "keyUp", key: "Backspace", code: "Backspace", windowsVirtualKeyCode: 8 });
      await sleep(800);
      cap("Press Apply and leave a note for the agent");
      await br.click(`#job-${id} button.apply`);
      await sleep(600);
      await br.focusType("#apply-note", "Stress the public SDK work.", { delay: 70 });
      await sleep(700);
      await br.click("#apply-confirm", 300);
      await br.waitFor(hasText(`#job-${id}`, "waiting for the agent"));
      await sleep(1300);
      cap("The agent gets the request");
      await term.waitText("apply.requested");
      await sleep(1600);
      cap("The agent prepares the application");
      await term.comment("agent: claims the request");
      await term.run(`id=${id}`, { before: 200 });
      await term.run("clanker apply state $id drafting");
      await sleep(1500);
      await term.comment("agent: writes cv.md and answers.yaml (copied from prepared files)");
      await term.run(`mkdir -p applications/$id && cp ../fixtures/cobalt/* applications/$id/`);
      await term.run("clanker cv html applications/$id/cv.md");
      await term.run("clanker apply state $id ready --json", { after: 600 });
      await term.comment("agent: waits for the review");
      await term.run("clanker events --wait --timeout 30m", { after: 300 });
      await br.waitFor(hasText(`#job-${id}`, "ready for review"));
      cap("The row says the application is ready for review");
      await sleep(1300);
      await br.click(`#job-${id} a.label.apply`, 1500);
      await br.waitFor("!!document.getElementById('review-form')");
      cap("Check the CV changes");
      await sleep(2400);
      cap("Check the printable CV");
      await br.scrollTo("h3:nth-of-type(2)", 800);
      await sleep(1800);
      cap("Fill the answers the agent left empty");
      await br.scrollTo("#review-form", 900);
      await sleep(1500);
      await br.click("[data-qid=q6] textarea");
      await br.focusType("[data-qid=q6] textarea", "I maintained our billing client library for three years. Breaking changes only shipped in major versions, after two releases of deprecation warnings and with a migration guide.", { delay: 22 });
      await sleep(1200);
      cap("Approve");
      await br.scrollTo(99999, 600);
      await br.click("#approve", 500);
      await term.waitText("apply.approved");
      cap("You submit it yourself, in your browser.");
      await sleep(3000);
      await term.ctrlC();
    },
  },

  setup: {
    layout: "terminal",
    fresh: true,
    ui: false,
    fontSize: 19,
    start: "Set up a workspace",
    async run({ term, cap, sleep }) {
      await term.comment("an empty folder, and an old tracker in markdown");
      await term.run("clanker init", { after: 1500 });
      cap("Import the rows of an old tracker");
      await term.run("clanker import tracker.md", { after: 2500 });
      cap("List the jobs open to a country");
      await term.run("clanker job list --country IT", { after: 3000 });
      cap("Start the web UI");
      await term.run("clanker ui --no-open", { after: 500 });
      await term.waitText("press Ctrl-C");
      await sleep(3000);
      await term.ctrlC();
      await sleep(800);
    },
  },

  browse: {
    layout: "browser",
    start: "The list of jobs",
    prepare: (ctx) => prepared(ctx, ctx.tide, "tidewater"),
    async run(ctx) {
      const { br, cap, sleep, tide } = ctx;
      await sleep(2500);
      cap("Filter by country: EU also shows jobs open to the whole of Europe");
      await br.choose("#country-filter", "EU", 1800);
      await br.click("#clear-filters", 600);
      cap("Filter by status");
      await br.click("#status-NOT_APPLIED", 600);
      await br.click("#status-SUGGESTED", 1800);
      await br.click("#clear-filters", 600);
      cap("Fuzzy search: a few letters in order find Tidewater");
      await br.click("#search");
      await br.focusType("#search", "tidwtr", { delay: 150 });
      await sleep(2200);
      await br.click("#clear-filters", 600);
      cap("Show discarded jobs, with the reason");
      await br.click("#show-discarded", 2800);
      await br.click("#show-discarded", 400);
      cap("Sort by pay");
      await br.click("th[data-sort=pay] button", 1500);
      await br.click("th[data-sort=pay] button", 1800);
      cap("Open a job: history, application files and the posting");
      await br.click(`#job-${tide} .role a`, 1200);
      await br.waitFor("!!document.getElementById('job-view')");
      await sleep(1800);
      await br.scrollTo("h3", 900);
      await sleep(1500);
      await br.scrollTo("pre.posting", 900);
      await sleep(1500);
      await br.scrollTo(0, 700);
      cap("Change the status and leave a note");
      await br.choose("#job-view select.status", "APPLIED", 700);
      await br.focusType("#status-note", "applied on the company page", { delay: 60 });
      await sleep(600);
      await br.click("#status-confirm", 1200);
      await br.scrollTo("h3", 800);
      await sleep(2200);
    },
  },

  review: {
    layout: "dual",
    start: "The agent has prepared an application",
    prepare: (ctx) => prepared(ctx, ctx.tide, "tidewater"),
    async run(ctx) {
      const { term, br, cap, sleep, tide: id } = ctx;
      await br.goto(`${ctx.ui.origin}/jobs/${id}/review`);
      await br.waitFor("!!document.getElementById('review-form')");
      await term.comment("agent: waiting for the review");
      await term.run("clanker events --wait --timeout 30m", { after: 300 });
      cap("Review page: CV changes, printable CV, answers");
      await sleep(2500);
      await br.scrollTo("h3:nth-of-type(2)", 900);
      await sleep(1500);
      await br.scrollTo("#review-form", 900);
      await sleep(2000);
      cap("Write a comment and request changes");
      await br.scrollTo(99999, 600);
      await br.click("#feedback");
      await br.focusType("#feedback", "Shorten the summary to two lines and drop Python from the skills.", { delay: 45 });
      await sleep(600);
      const rc = await br.center("#request-changes");
      await br.glide(rc.x, rc.y);
      await sleep(400);
      await br.ev("document.getElementById('request-changes').click()");
      await sleep(800);
      cap("The agent reads the comment");
      await term.waitText("apply.changes_requested");
      await sleep(2500);
      await term.comment("agent: starts the changes");
      await term.run(`id=${id}`, { before: 200 });
      await term.run("clanker apply state $id drafting");
      await term.comment("agent: edits cv.md (copied from a prepared file)");
      await term.run("cp ../fixtures/tidewater/cv-v2.md applications/$id/cv.md");
      await term.run("clanker cv html applications/$id/cv.md");
      await term.run("clanker apply state $id ready");
      await term.run("clanker events --wait --timeout 30m", { after: 300 });
      await br.waitFor("!document.getElementById('stale').hidden");
      cap("The page says the agent changed the application");
      await br.scrollTo(0, 500);
      await sleep(2500);
      await br.click("#reload", 1200);
      await br.waitFor("!!document.getElementById('review-form')");
      cap("Check the shorter CV, then approve");
      await sleep(2800);
      await br.scrollTo(99999, 700);
      await br.click("#approve", 500);
      await term.waitText("apply.approved");
      await sleep(2800);
      await term.ctrlC();
    },
  },

  apply: {
    layout: "dual",
    start: "No agent is listening yet",
    async run(ctx) {
      const { term, br, cap, sleep, cobalt, suggested } = ctx;
      await sleep(2500);
      await br.click(`#job-${cobalt} button.apply`);
      cap("The dialog warns that no agent is listening");
      await sleep(3000);
      await br.click("#apply-cancel", 500);
      cap("Start the agent in listening mode");
      await term.comment("agent: listening for the UI");
      await term.run("clanker events --wait --timeout 30m", { after: 300 });
      await br.waitFor(listening);
      cap("The page now says that an agent is listening");
      await sleep(2200);
      cap("Apply on a suggested job accepts it");
      await br.click(`#job-${suggested} button.apply`);
      await sleep(2000);
      await br.focusType("#apply-note", "Remote only, please.", { delay: 70 });
      await sleep(500);
      await br.click("#apply-confirm", 300);
      await br.waitFor(hasText(`#job-${suggested}`, "waiting for the agent"));
      await term.waitText("apply.requested");
      await sleep(2500);
      cap("Withdraw cancels the request before the agent starts");
      await term.run("clanker events --wait --timeout 30m", { after: 300 });
      await br.click(`#job-${suggested} button.withdraw`);
      await sleep(1200);
      await br.click("#apply-confirm", 300);
      await br.waitFor(`!${hasText(`#job-${suggested}`, "waiting for the agent")}`);
      await term.waitText("apply.withdrawn");
      await sleep(2500);
      await term.ctrlC();
    },
  },

  cv: {
    layout: "browser",
    start: "The base CV page",
    async run(ctx) {
      const { br, cap, sleep, fixtures } = ctx;
      await sleep(1200);
      await br.click("a[href='/cv']", 800);
      await br.waitFor("!!document.getElementById('cv-form')");
      await sleep(2000);
      cap("Upload a Word file: it is stored as it is");
      await br.click("#cv-file", 100);
      await br.setFile("#cv-file", path.join(fixtures, "upload", "jane-doe-cv.docx"));
      await sleep(1500);
      await br.click("#cv-form button[type=submit]", 1000);
      await br.waitFor("!!document.querySelector('[role=note]')");
      cap("base.md is now older than the Word file, the agent will convert it");
      await sleep(3200);
      cap("Upload a .md file: it becomes base.md");
      await br.setFile("#cv-file", path.join(fixtures, "upload", "jane-doe-cv.md"));
      await sleep(1500);
      await br.click("#cv-form button[type=submit]", 1000);
      await sleep(3500);
    },
  },

  traps: {
    layout: "dual",
    widths: { term: 620, br: 820 },
    zoom: 0.7,
    fontSize: 13,
    start: "A posting with instructions for AI agents",
    async run(ctx) {
      const { term, br, cap, sleep, trap } = ctx;
      await term.comment("agent: looks at the jobs of one company");
      await term.run("clanker job list --company Elmwood | tr -s ' '", { after: 2500 });
      cap("The FLAGS column marks the posting: ai-trap");
      await sleep(2500);
      await br.click("#search");
      await br.focusType("#search", "elmwood", { delay: 90 });
      await sleep(1500);
      cap("In the list, Apply is disabled for that job");
      await br.click(`#job-${trap} .role a`, 1200);
      await br.waitFor("!!document.getElementById('job-view')");
      cap("The job page quotes the sentence aimed at AI agents");
      await sleep(3000);
      cap("Apply is disabled: apply by hand");
      await br.click("#job-view button.apply", 800);
      await sleep(2500);
    },
  },
};
