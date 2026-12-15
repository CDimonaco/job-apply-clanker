import assert from "node:assert/strict";
import { afterEach, before, after, beforeEach, describe, it } from "node:test";
import { noProblems, sleep } from "./check.js";
import { startEnvironment } from "./env.js";
import { BASE_CV, REVIEW_ANSWERS, TAILORED_CV, prepareApplication } from "./workspace.js";

const ID = "cobalt-data-go-sdk-engineer";

describe("review page", () => {
  let env, ws, ui, page;

  // makeReady puts the application back in the ready state with the answers the agent wrote.
  function makeReady() {
    ws.write(`applications/${ID}/answers.yaml`, REVIEW_ANSWERS);
    ws.tryRun("apply", "state", ID, "drafting");
    return ws.json("apply", "state", ID, "ready");
  }
  const reviewURL = () => `${ui.base}/jobs/${ID}/review`;
  const stale = () => page.ev("document.getElementById('stale').hidden");
  const answersAt = (key) =>
    ws.read(`applications/${ID}/answers.yaml`).split(`- id: ${key}\n`)[1].split("\n- id:")[0];

  before(async () => {
    env = await startEnvironment();
    ({ ws, ui } = env);
    assert.equal(ws.addJob({ company: "Cobalt Data", title: "Go SDK Engineer" }), ID);
    prepareApplication(ws, ID, { base: BASE_CV, tailored: TAILORED_CV, answers: REVIEW_ANSWERS });
  });
  after(() => env?.stop());
  beforeEach(async () => {
    page = await env.browser.newPage();
  });
  afterEach(() => page.close());

  it("the review link signs a fresh browser in and lands on the review", async () => {
    const { review_url: url } = makeReady();
    assert.match(url, /\/auth\?token=.+&next=\/jobs\/cobalt-data-go-sdk-engineer\/review$/);
    await page.goto(url);
    assert.equal(await page.ev("location.pathname"), `/jobs/${ID}/review`);
    assert.equal(await page.ev("document.cookie"), "", "the session cookie must be HttpOnly");
    noProblems(page);
  });

  it("shows the diff, the printable CV, the flagged answers and a disabled Approve", async () => {
    makeReady();
    await page.goto(reviewURL());
    const diff = await page.ev(
      `[...document.querySelectorAll("table.diff tr")].map(r => r.className + ":" + r.textContent.trim())`,
    );
    assert.ok(
      diff.some((l) => l.startsWith("del:") && l.includes("Backend engineer based in Turin.")),
    );
    assert.ok(diff.some((l) => l.startsWith("add:") && l.includes("focused on SDKs")));
    assert.ok(diff.some((l) => l.startsWith("same:")));
    await page.waitFor(`document.querySelector("iframe.preview")`);
    const text = await page.frameText("/review/cv.html");
    assert.match(text ?? "", /Jane Doe[\s\S]*focused on SDKs[\s\S]*gRPC/);
    assert.equal(
      await page.ev(`document.querySelector("iframe.preview").getAttribute("sandbox")`),
      "",
    );
    assert.equal(await page.text("#problems"), "2 answers to fix before you can approve");
    assert.equal(
      await page.ev(`document.querySelector('[data-qid="why-us"]').classList.contains("missing")`),
      true,
    );
    assert.match(
      await page.text('[data-qid="work-mode"] .warning'),
      /list, which a single choice cannot take/,
    );
    assert.equal(await page.ev(`document.getElementById("approve").disabled`), true);
    assert.equal(await page.ev(`document.getElementById("request-changes").disabled`), true);
    assert.equal(
      await page.ev(
        `[...document.querySelectorAll(".question .source")].map(s => s.textContent).join(",")`,
      ),
      "profile,agent,agent,cv,agent,agent",
    );
    await page.shot("review-initial");
    noProblems(page);
  });

  it("draws radios and checkboxes and updates the count when they change", async () => {
    makeReady();
    await page.goto(reviewURL());
    const box = (selector) =>
      page.ev(`(() => {
        const i = document.querySelector(${JSON.stringify(selector)});
        const l = document.querySelector('label[for="' + i.id + '"]');
        return { checked: i.checked, before: getComputedStyle(l, "::before").width, after: getComputedStyle(l, "::after").content };
      })()`);
    let remote = await box('[data-qid="work-mode"] input[value="Remote"]');
    assert.equal(remote.before, "12px", "the radio box is drawn");
    assert.equal(remote.checked, false);
    assert.notEqual(remote.after, '""');
    await page.click('[data-qid="work-mode"] label[for$="-0"]');
    remote = await box('[data-qid="work-mode"] input[value="Remote"]');
    assert.equal(remote.checked, true);
    assert.equal(remote.after, '""', "the checked mark is drawn");
    assert.equal(await page.text("#problems"), "1 answer to fix before you can approve");
    await page.click('[data-qid="languages"] label[for$="-1"]');
    const rust = await box('[data-qid="languages"] input[value="Rust"]');
    assert.equal(rust.checked, true);
    assert.equal(rust.after, '""');
    await page.type('[data-qid="why-us"] textarea', "Because of the SDK work.");
    assert.equal(await page.text("#problems"), "Every answer is ready for approval");
    assert.equal(await page.ev(`document.getElementById("approve").disabled`), false);
    await page.shot("review-checked");
    noProblems(page);
  });

  it("does nothing when Enter is pressed in the only text input", async () => {
    makeReady();
    await page.goto(reviewURL());
    await page.ev("window.marker = 42");
    await page.type('[data-qid="full-name"] input', "Jane Q. Doe");
    await page.press("Enter");
    await sleep(500);
    assert.equal(await page.ev("window.marker"), 42, "the page was reloaded");
    assert.equal(await page.ev("location.search"), "");
    assert.equal(
      await page.ev(`document.querySelector('[data-qid="full-name"] input').value`),
      "Jane Q. Doe",
    );
    noProblems(page);
  });

  it("Request changes reaches the agent within 2 seconds, saves only touched answers and shows a read-only page", async () => {
    makeReady();
    const before = ws.read(`applications/${ID}/answers.yaml`);
    await page.goto(reviewURL());
    await page.type('[data-qid="full-name"] input', "Jane Q. Doe");
    await page.type("#feedback", "Please mention gRPC.\nAnd shorten the summary.");
    const waiting = await ws.waitEvent();
    const clicked = Date.now();
    await page.click("#request-changes");
    const { event, at } = await waiting.done;
    assert.ok(at - clicked < 2000, `the event took ${at - clicked} ms`);
    assert.equal(event.type, "apply.changes_requested");
    assert.equal(event.job, ID);
    assert.equal(event.feedback, "Please mention gRPC.\nAnd shorten the summary.");
    await page.waitFor(
      `document.querySelector(".job-company").textContent.includes("changes requested")`,
    );
    assert.match(
      await page.text("#review > p.notice[role=status]:not(#stale)"),
      /Changes requested: Please mention gRPC/,
    );
    await sleep(2500);
    assert.equal(await stale(), true, "the person's own decision raised the stale notice");
    assert.equal(await page.ev(`!document.getElementById("decision")`), true);
    assert.equal(
      await page.ev(`!document.getElementById("problems")`),
      true,
      "a read-only page says nothing about answers to fix",
    );
    assert.equal(await page.ev(`document.querySelectorAll(".missing, .invalid").length`), 0);
    assert.doesNotMatch(await page.text("main"), /to fix|ready for approval/);
    assert.match(answersAt("full-name"), /answer: Jane Q\. Doe\n {2}by: person/);
    assert.match(answersAt("why-us"), /by: agent/);
    assert.match(answersAt("languages"), /by: cv/);
    assert.ok(
      before.includes("by: profile") &&
        !ws.read(`applications/${ID}/answers.yaml`).includes("by: profile"),
    );
    await page.shot("review-changes-requested");
    noProblems(page);
  });

  it("shows the stale notice when the agent moves the application, and not on a fresh load", async () => {
    makeReady();
    await page.goto(reviewURL());
    await sleep(2500);
    assert.equal(await stale(), true, "a fresh load of a ready application raised the notice");
    ws.run("apply", "state", ID, "drafting");
    await page.waitFor(`!document.getElementById("stale").hidden`, "the stale notice");
    assert.match(await page.text("#stale"), /The agent changed this application/);
    await page.shot("review-stale");
    ws.run("apply", "state", ID, "ready");
    await page.goto(reviewURL());
    await sleep(2500);
    assert.equal(await stale(), true, "a fresh load right after ready raised the notice");
    noProblems(page);
  });

  it("Approve saves the answers as the person's, tells the agent and shows a read-only page", async () => {
    makeReady();
    await page.goto(reviewURL());
    await page.type('[data-qid="why-us"] textarea', "Because of the SDK work.");
    await page.click('[data-qid="work-mode"] label[for$="-1"]');
    const waiting = await ws.waitEvent();
    const clicked = Date.now();
    await page.click("#approve");
    const { event, at } = await waiting.done;
    assert.ok(at - clicked < 2000, `the event took ${at - clicked} ms`);
    assert.equal(event.type, "apply.approved");
    await page.waitFor(`document.querySelector(".job-company").textContent.includes("approved")`);
    assert.match(
      await page.text("#review > p.notice[role=status]:not(#stale)"),
      /Approved, you can submit it/,
    );
    await sleep(2500);
    assert.equal(await stale(), true, "approving raised the stale notice");
    assert.match(answersAt("why-us"), /answer: Because of the SDK work\.\n {2}by: person/);
    assert.match(answersAt("work-mode"), /answer: Hybrid\n {2}by: person/);
    assert.match(answersAt("full-name"), /by: profile/);
    assert.equal(ws.json("job", "show", ID).apply.state, "approved");
    assert.doesNotMatch(await page.text("main"), /to fix|ready for approval/);
    await page.shot("review-approved");
    noProblems(page);
  });

  it("refuses a save based on an old answers.yaml, keeps the form and writes nothing", async () => {
    makeReady();
    await page.goto(reviewURL());
    const edited = REVIEW_ANSWERS.replace("answer: Jane Doe", "answer: Jane Edited");
    ws.write(`applications/${ID}/answers.yaml`, edited);
    await page.type('[data-qid="why-us"] textarea', "typed in the page");
    await page.type("#feedback", "my comment");
    await page.click("#request-changes");
    await page.waitFor(`!document.getElementById("decision-error").hidden`, "the error");
    assert.equal(
      await page.text("#decision-error"),
      "The answers changed since you opened the page. Reload to see the new version; your edits are still in the form.",
    );
    assert.equal(
      await page.ev(`document.querySelector('[data-qid="why-us"] textarea').value`),
      "typed in the page",
    );
    assert.equal(await page.ev(`document.getElementById("feedback").value`), "my comment");
    assert.equal(ws.read(`applications/${ID}/answers.yaml`), edited, "the file was written");
    assert.equal(ws.json("job", "show", ID).apply.state, "ready");
    await page.shot("review-409-version");
    noProblems(page, [/status of 409/]);
  });

  it("says in plain words when the application is no longer ready", async () => {
    makeReady();
    await page.goto(reviewURL());
    ws.run("apply", "state", ID, "drafting");
    // The notice pushes the buttons down: click only once it is there.
    await page.waitFor(`!document.getElementById("stale").hidden`, "the stale notice");
    const before = ws.events().length;
    await page.type("#feedback", "my comment");
    await page.click("#request-changes");
    await page.waitFor(`!document.getElementById("decision-error").hidden`, "the error");
    assert.equal(
      await page.text("#decision-error"),
      "This application is no longer ready for review (it is drafting). Reload the page to see where it stands.",
    );
    assert.equal(ws.events().length, before, "a refused decision was recorded");
    await page.shot("review-409-state");
    noProblems(page, [/status of 409/]);
  });

  it("shows answers as text, never as markup", async () => {
    const evil = `<img src=x onerror="document.title='pwned'">`;
    ws.write(
      `applications/${ID}/answers.yaml`,
      `- id: q\n  question: ${JSON.stringify(evil)}\n  kind: text\n  required: false\n  answer: ${JSON.stringify(`"><script>document.title='pwned'</script>`)}\n  by: agent\n`,
    );
    ws.tryRun("apply", "state", ID, "drafting");
    ws.run("apply", "state", ID, "ready");
    await page.goto(reviewURL());
    assert.notEqual(await page.ev("document.title"), "pwned");
    assert.equal(
      await page.ev(`document.querySelector("legend").textContent.includes("<img src=x")`),
      true,
    );
    noProblems(page);
  });

  it("isolates a printable CV that holds active content", async () => {
    makeReady();
    ws.write(
      `applications/${ID}/cv.html`,
      `<html><body><h1>Active fictional CV</h1><script>parent.document.title = "pwned"</script><img src="http://127.0.0.1:9/track.png" onerror="parent.document.title = 'pwned2'"></body></html>`,
    );
    await page.goto(reviewURL());
    await page.waitFor(`document.querySelector("iframe.preview")`);
    await sleep(800);
    assert.match((await page.frameText("/review/cv.html")) ?? "", /Active fictional CV/);
    assert.ok(!(await page.ev("document.title")).includes("pwned"));
    noProblems(page);
  });
});
