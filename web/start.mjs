// Runs the web app with one command: node web/start.mjs
// Installs and builds first when something changed, then opens it.
import { spawn, spawnSync } from "node:child_process";
import { createSocket } from "node:dgram";
import { existsSync, readdirSync, statSync } from "node:fs";
import { join } from "node:path";

process.chdir(import.meta.dirname);
const port = process.env.PORT || "3000";
const home = `http://localhost:${port}`;

const run = (command) => {
  const { status } = spawnSync(command, { shell: true, stdio: "inherit" });
  if (status) process.exit(status);
};
const when = (path) => (existsSync(path) ? statSync(path).mtimeMs : 0);
const newest = (path) => (when(path) && statSync(path).isDirectory() ? Math.max(0, ...readdirSync(path).map((f) => newest(join(path, f)))) : when(path));
const title = () => fetch(home, { signal: AbortSignal.timeout(3000) }).then(async (r) => (await r.text()).includes("ani-tv"), () => null);
const open = () => {
  const [cmd, ...args] = { win32: ["cmd", "/c", "start", "", home], darwin: ["open", home] }[process.platform] ?? ["xdg-open", home];
  spawn(cmd, args, { stdio: "ignore", detached: true }).on("error", () => {}).unref();
};

const running = await title();
if (running) {
  console.log(`ani-tv is already running at ${home}`);
  open();
  process.exit();
}
if (running === false) {
  console.error(`Something else is using port ${port}. Set PORT to another number and try again.`);
  process.exit(1);
}
if (spawnSync("go", ["version"]).error) {
  console.error("ani-tv's web app needs Go. Install it from https://go.dev/dl and try again.");
  process.exit(1);
}

if (when("package-lock.json") > when("node_modules/.package-lock.json")) run("npm ci");
const sources = ["app", "golib", "public", "go.mod", "package-lock.json", "next.config.ts", "postcss.config.mjs"];
if (Math.max(...sources.map(newest)) > when(".next/BUILD_ID")) {
  console.log("Building ani-tv. This takes a few minutes the first time.");
  run("npm run build");
}

const server = spawn(process.execPath, ["node_modules/next/dist/bin/next", "start", "-p", port], { stdio: ["inherit", "ignore", "inherit"] });
server.on("exit", (code) => process.exit(code ?? 0));
while (!(await title())) await new Promise((r) => setTimeout(r, 500));

console.log(`\nani-tv is running. Press Ctrl+C to stop it.\n\n  On this computer:  ${home}`);
// Asking for a route sends nothing, and tells the real network from the ones virtual machines add.
const socket = createSocket("udp4").on("error", () => {});
socket.connect(53, "1.1.1.1", (offline) => {
  if (!offline) console.log(`  On your phone:     http://${socket.address().address}:${port}  (same Wi-Fi)`);
  socket.close();
});
open();
