import { execFileSync, spawn } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { crc32 } from "node:zlib";

const root = path.resolve(import.meta.dirname, "..");
export const CLANKER = process.env.CLANKER_BIN ?? path.join(root, "bin", "clanker");

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

const POSTING =
  "A fictional posting used only by the browser tests. You will design client libraries, review pull requests and talk to customers about their integrations. The team is friendly and the schedule is flexible.";

// createWorkspace makes a throwaway workspace; stop() removes it and every process started on it.
export function createWorkspace() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "clanker-e2e-ws-"));
  const children = new Set();
  const ws = {
    dir,
    file: (...parts) => path.join(dir, ...parts),
    write(rel, content) {
      fs.mkdirSync(path.dirname(ws.file(rel)), { recursive: true });
      fs.writeFileSync(ws.file(rel), content);
    },
    read: (rel) => fs.readFileSync(ws.file(rel), "utf8"),
    exists: (rel) => fs.existsSync(ws.file(rel)),
    // run runs a clanker command and returns stdout; a failing command throws with its output.
    run(...args) {
      return execFileSync(CLANKER, ["--workspace", dir, ...args], {
        encoding: "utf8",
        stdio: ["ignore", "pipe", "pipe"],
        cwd: dir,
      });
    },
    // tryRun returns the exit code and the output instead of throwing.
    tryRun(...args) {
      try {
        return { code: 0, out: ws.run(...args) };
      } catch (error) {
        return { code: error.status, out: `${error.stdout}${error.stderr}` };
      }
    },
    json: (...args) => JSON.parse(ws.run(...args, "--json")),
    addJob({ company, title, extra = {} }) {
      const input = JSON.stringify({
        url: `https://careers.${company.toLowerCase().replace(/\W+/g, "-")}.example/jobs/${title.toLowerCase().replace(/\W+/g, "-")}`,
        company,
        title,
        description: POSTING,
        location: "Remote, EU",
        remote: "remote",
        ...extra,
      });
      const out = execFileSync(
        CLANKER,
        ["--workspace", dir, "job", "add", "--from", "-", "--json"],
        { input, encoding: "utf8", cwd: dir },
      );
      return JSON.parse(out).added[0].id;
    },
    events: () =>
      ws.exists(".clanker/events.jsonl")
        ? ws
            .read(".clanker/events.jsonl")
            .split("\n")
            .filter(Boolean)
            .map((line) => JSON.parse(line))
        : [],
    // waitEvent plays the listening agent: it drops the events nobody read, starts `clanker events --wait`
    // and returns once it listens. done resolves with the first event and when it came.
    async waitEvent() {
      ws.run("events");
      const child = spawn(CLANKER, ["--workspace", dir, "events", "--wait", "--timeout", "60s"], {
        stdio: ["ignore", "pipe", "ignore"],
        cwd: dir,
      });
      children.add(child);
      let out = "";
      const done = new Promise((resolve) => {
        child.stdout.on("data", (chunk) => {
          out += chunk;
          if (out.includes("\n"))
            resolve({ event: JSON.parse(out.split("\n")[0]), at: Date.now() });
        });
        child.on("exit", () => resolve({ event: null, at: Date.now() }));
      });
      for (let i = 0; i < 200; i++) {
        if (
          ws.exists(".clanker/listener.json") &&
          JSON.parse(ws.read(".clanker/listener.json")).pid === child.pid
        ) {
          return { done, child };
        }
        await sleep(50);
      }
      throw new Error("clanker events --wait did not start listening");
    },
    async startUI() {
      const child = spawn(CLANKER, ["--workspace", dir, "ui", "--no-open"], {
        stdio: ["ignore", "pipe", "pipe"],
        cwd: dir,
      });
      children.add(child);
      const url = await new Promise((resolve, reject) => {
        let seen = "";
        const timer = setTimeout(() => reject(new Error(`the UI did not start: ${seen}`)), 15000);
        child.stdout.on("data", (chunk) => {
          seen += chunk;
          const match = /open (http:\/\/127\.0\.0\.1:\d+\/auth\?token=[0-9a-f]+)/.exec(seen);
          if (match) {
            clearTimeout(timer);
            resolve(match[1]);
          }
        });
        child.on("exit", (code) => reject(new Error(`the UI exited with ${code}: ${seen}`)));
      });
      const base = new URL(url).origin;
      ws.ui = { base, signIn: url, token: new URL(url).searchParams.get("token"), child };
      return ws.ui;
    },
    async stop() {
      for (const child of children) {
        child.removeAllListeners("exit");
        child.kill();
      }
      fs.rmSync(dir, { recursive: true, force: true });
    },
  };
  ws.run("init");
  return ws;
}

// prepareApplication writes the files of an application the agent would have prepared.
export function prepareApplication(ws, id, { base, tailored, answers }) {
  ws.write("cv/base.md", base);
  ws.write(`applications/${id}/cv.md`, tailored);
  ws.run("cv", "html", `applications/${id}/cv.md`);
  ws.write(`applications/${id}/answers.yaml`, answers);
}

export const BASE_CV =
  "# Jane Doe\n\nBackend engineer based in Turin.\n\n- Built Go services at Fabrikam Labs.\n- Wrote internal tooling in Python.\n\n## Skills\n\nGo, PostgreSQL\n";
export const TAILORED_CV =
  "# Jane Doe\n\nBackend engineer based in Turin, focused on SDKs.\n\n- Built Go services and client libraries at Fabrikam Labs.\n- Wrote internal tooling in Python.\n\n## Skills\n\nGo, PostgreSQL, gRPC\n";

// REVIEW_ANSWERS holds one question of each kind: an empty required textarea and a list given to a single choice need fixing.
export const REVIEW_ANSWERS = `- id: full-name
  question: Full name
  kind: text
  required: true
  answer: Jane Doe
  by: profile
- id: why-us
  question: Why Cobalt Data?
  kind: textarea
  required: true
  answer: ""
  by: agent
- id: work-mode
  question: Preferred work mode
  kind: choice
  options: [Remote, Hybrid, Onsite]
  required: true
  answer: [Remote, Hybrid]
  by: agent
- id: languages
  question: Languages you write
  kind: multichoice
  options: [Go, Rust, Python]
  required: false
  answer: [Go]
  by: cv
- id: relocate
  question: Willing to relocate?
  kind: boolean
  required: false
  answer: "No"
  by: agent
- id: cv-upload
  question: Upload your CV
  kind: file
  required: true
  answer: cv.pdf
  by: agent
`;

// zip builds a zip file with stored entries, enough for a fictional Word document.
export function zip(entries) {
  const parts = [];
  const central = [];
  let offset = 0;
  for (const [name, content] of Object.entries(entries)) {
    const nameBuf = Buffer.from(name);
    const data = Buffer.from(content);
    const crc = crc32(data);
    const local = Buffer.alloc(30);
    local.writeUInt32LE(0x04034b50, 0);
    local.writeUInt16LE(20, 4);
    local.writeUInt32LE(crc, 14);
    local.writeUInt32LE(data.length, 18);
    local.writeUInt32LE(data.length, 22);
    local.writeUInt16LE(nameBuf.length, 26);
    parts.push(local, nameBuf, data);
    const entry = Buffer.alloc(46);
    entry.writeUInt32LE(0x02014b50, 0);
    entry.writeUInt16LE(20, 4);
    entry.writeUInt16LE(20, 6);
    entry.writeUInt32LE(crc, 16);
    entry.writeUInt32LE(data.length, 20);
    entry.writeUInt32LE(data.length, 24);
    entry.writeUInt16LE(nameBuf.length, 28);
    entry.writeUInt32LE(offset, 42);
    central.push(entry, nameBuf);
    offset += local.length + nameBuf.length + data.length;
  }
  const centralBuf = Buffer.concat(central);
  const end = Buffer.alloc(22);
  end.writeUInt32LE(0x06054b50, 0);
  end.writeUInt16LE(Object.keys(entries).length, 8);
  end.writeUInt16LE(Object.keys(entries).length, 10);
  end.writeUInt32LE(centralBuf.length, 12);
  end.writeUInt32LE(offset, 16);
  return Buffer.concat([...parts, centralBuf, end]);
}
