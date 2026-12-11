# Recording the demo GIFs

`node record.mjs <hero|setup|browse|review|apply|cv|traps|all> [--out <dir>] [--work <dir>]` builds the binary, creates a fresh fictional workspace under `--work` (default `/tmp/clanker-demo`), and records each scene into `--out` (default `docs/demo/`).

Needs macOS, Node 22 or later, Google Chrome, `ttyd`, `ffmpeg`, `magick` and `gifsicle`. Nothing is installed. Each scene starts two headless Chrome instances (a `ttyd` terminal and the clanker UI), drives them over the DevTools protocol and stops every process it started by PID when it ends.

`data.mjs` builds the workspace (Jane Doe, fictional companies, 19 jobs) and the files the "agent" copies in; `scenes.mjs` holds the storyboards; `lib.mjs` has the helpers. The agent in the terminal is scripted: it types the real `clanker` commands, and where an LLM would write `cv.md` and `answers.yaml` it copies prepared files and says so in a comment. In the list the recorder widens the role column so the "waiting for the agent" label is not cut off.

Run it under `caffeinate -dims` so the machine does not sleep mid-scene. A scene takes one to five minutes; the GIFs are joined and optimized at the end.
