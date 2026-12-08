// Runs against the built container and ChromeDriver in CI. Uses synthetic text only.
import assert from "node:assert/strict";
import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { setTimeout } from "node:timers/promises";
import test from "node:test";

const driver = process.env.WEBDRIVER_URL ?? "http://127.0.0.1:9515";
const base = process.env.TEST_APP_URL ?? "http://127.0.0.1:18080";

async function command(path, body, method = "POST") {
  const response = await fetch(driver + path, {
    method, headers: { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const { value } = await response.json();
  if (!response.ok) throw new Error(value.message);
  return value;
}

test("the mobile picker checks a single local file while offline", async (t) => {
  const { sessionId } = await command("/session", { capabilities: { alwaysMatch: {
    browserName: "chrome",
    "goog:chromeOptions": {
      args: ["--headless", "--no-sandbox", "--disable-dev-shm-usage"],
      mobileEmulation: { deviceMetrics: { width: 360, height: 780, pixelRatio: 2, mobile: true } },
    },
  } } });
  const session = "/session/" + sessionId;
  t.after(() => command(session, undefined, "DELETE"));
  const run = (script, ...args) => command(session + "/execute/sync", { script, args });
  await command(session + "/url", { url: base + "/check/" });
  const input = await command(session + "/element", { using: "css selector", value: "#file" });
  const inputID = input["element-6066-11e4-a52e-4f735466cecf"];
  assert.equal(await run("return document.querySelector('#file').multiple"), false);
  assert.ok(await run("return document.documentElement.scrollWidth <= window.innerWidth"));

  await command(session + "/goog/cdp/execute", {
    cmd: "Network.emulateNetworkConditions",
    params: { offline: true, latency: 0, downloadThroughput: 0, uploadThroughput: 0 },
  });
  await run("performance.clearResourceTimings()");
  const folder = await mkdtemp(join(tmpdir(), "file-check-"));
  t.after(() => rm(folder, { recursive: true, force: true }));
  async function choose(name, data) {
    const path = join(folder, name);
    await writeFile(path, data);
    await command(session + "/element/" + inputID + "/value", { text: path });
  }
  async function expectReport(selector, text) {
    for (let i = 0; i < 60; i++) {
      if (await run("return document.querySelector(arguments[0])?.textContent", selector) === text) return;
      await setTimeout(50);
    }
    assert.fail("Missing report: " + text);
  }

  const row = "example.invalid\tFALSE\t/\tTRUE\t0\ttheme\tprivate-fixture\n";
  await choose("sample.txt", row);
  await expectReport("#summary", "Format looks right");
  await choose("sample.txt", row + "private-invalid-line");
  await expectReport("#issues li", "Line 2 — Expected seven tab-separated fields.");
  assert.doesNotMatch(await run("return document.body.innerText"), /private-fixture|private-invalid-line/);
  await choose("sample.zip", Buffer.from([0x50, 0x4b, 3, 4]));
  await expectReport("#summary", "Expected a text export");
  await run(`const data = new DataTransfer();
    for (const name of ["a.txt", "b.txt"]) data.items.add(new File(["test"], name));
    document.dispatchEvent(new DragEvent("drop", { dataTransfer: data }));`);
  await expectReport("#summary", "Choose one file");
  const resources = await run("return performance.getEntriesByType('resource').map(entry => new URL(entry.name).pathname)");
  assert.deepEqual(resources.filter(path => path !== "/favicon.ico"), []);
});
