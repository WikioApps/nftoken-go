import test from "node:test";
import assert from "node:assert/strict";
import { checkSelection } from "../web/format.mjs";

function file(contents, name = "sample.txt") {
  return Object.assign(new Blob([contents]), { name });
}

const row = ["example.invalid", "FALSE", "/", "TRUE", "0", "theme", "dark"].join("\t");

test("reads one UTF-8 export with comments, HttpOnly metadata and an empty value", async () => {
  const input = "\ufeff# Example export\r\n\r\n" + row + "\r\n#HttpOnly_" + row.slice(0, -4);
  const report = await checkSelection([file(input, "SAMPLE.TXT")]);
  assert.equal(report.state, "success");
  assert.match(report.detail, /2 data rows/);
});

test("rejects ZIPs and multiple selections before reading them", async () => {
  const unreadable = { name: "first.txt", slice() { assert.fail("file read"); } };
  for (const selection of [[], [unreadable, unreadable], [{ ...unreadable, name: "archive.zip" }]]) {
    assert.equal((await checkSelection(selection)).state, "error");
  }
});

test("rejects binary, malformed UTF-8 and comment-only text", async () => {
  for (const data of [Uint8Array.from([0x50, 0x4b, 3, 4]), Uint8Array.from([0xee]), "# hello\n\n", ""]) {
    assert.equal((await checkSelection([file(data)])).state, "error");
  }
});

test("reports physical line numbers and fixed reasons without input values", async () => {
  const sample = ["# comment", "", row, "private-example-text", row.replace("TRUE", "maybe"),
    row.replace("0", "soon"), row.replace("/", "path"), row + "\textra", row.replace("theme", "")].join("\n");
  const report = await checkSelection([file(sample)]);
  assert.equal(report.state, "error");
  assert.deepEqual(report.issues.map(i => i.line), [4, 5, 6, 7, 8]);
  assert.match(report.detail, /6 need attention/);
  assert.doesNotMatch(JSON.stringify(report), /example|maybe|soon|theme|dark/);
});

test("preserves long rows and UTF-8 characters across read boundaries", async () => {
  // Fill the first chunk with a comment ending halfway through a UTF-8 code point.
  const comment = "#" + "a".repeat(65534) + "é\r\n";
  const longRow = row + "x".repeat(66000);
  const report = await checkSelection([file(comment + longRow + "\n" + row)]);
  assert.equal(report.state, "success");
  assert.match(report.detail, /2 data rows/);
});

test("cancelled selections stop before a read", async () => {
  const controller = new AbortController();
  controller.abort();
  assert.equal(await checkSelection([file(row)], controller.signal), null);
});
