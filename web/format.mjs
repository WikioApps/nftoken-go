// Only counts, line numbers and fixed diagnostic messages leave this module.
const chunkSize = 64 * 1024;
const maxDiagnostics = 5;
const binaryControls = /[\x00-\x08\x0b\x0c\x0e-\x1f\x7f]/;

function rowError(line) {
  const fields = line.split("\t", 8);
  if (fields.length !== 7) return "Expected seven tab-separated fields.";
  if (!fields[0] || /\s/.test(fields[0])) return "Check the domain in field 1.";
  if (!["TRUE", "FALSE"].includes(fields[1]) || !["TRUE", "FALSE"].includes(fields[3])) {
    return "Fields 2 and 4 must be TRUE or FALSE.";
  }
  if (!fields[2].startsWith("/")) return "The path in field 3 must start with a slash.";
  if (!/^\d+$/.test(fields[4])) return "Use a whole number of seconds or 0 in field 5.";
  if (!fields[5]) return "The name in field 6 is empty.";
  return "";
}

function failure(title, detail) {
  return { state: "error", title, detail, issues: [] };
}

const textFileError = () => failure("Expected a text export", "Choose an uncompressed UTF-8 .txt file.");

export async function checkSelection(files, signal) {
  if (files.length !== 1) return failure("Choose one file", "Select a single .txt export for each check.");
  const file = files[0];
  if (!file.name.toLowerCase().endsWith(".txt")) return textFileError();

  let lineNumber = 0;
  let records = 0;
  let invalid = 0;
  const issues = [];

  function inspect(raw) {
    lineNumber++;
    let line = raw.endsWith("\r") ? raw.slice(0, -1) : raw;
    if (line.startsWith("#HttpOnly_")) {
      line = line.slice("#HttpOnly_".length);
    } else if (!line.trim() || line.startsWith("#")) {
      return;
    }
    records++;
    const reason = line.includes("\r") ? "Use LF or CRLF line endings." : rowError(line);
    if (reason) {
      invalid++;
      if (issues.length < maxDiagnostics) issues.push({ line: lineNumber, reason });
    }
  }

  // Split at newlines without re-scanning an unfinished row on every read.
  let fragments = [];
  function consume(chunk) {
    let start = 0;
    for (let end = chunk.indexOf("\n"); end !== -1; end = chunk.indexOf("\n", start)) {
      const last = chunk.slice(start, end);
      if (fragments.length) {
        fragments.push(last);
        inspect(fragments.join(""));
        fragments = [];
      } else {
        inspect(last);
      }
      start = end + 1;
    }
    if (start < chunk.length) fragments.push(chunk.slice(start));
  }

  const decoder = new TextDecoder("utf-8", { fatal: true });
  for (let offset = 0; offset < file.size; offset += chunkSize) {
    if (signal?.aborted) return null;
    let bytes;
    try {
      bytes = await file.slice(offset, offset + chunkSize).arrayBuffer();
    } catch {
      return failure("Could not read the file", "Choose it again from this device.");
    }
    if (signal?.aborted) return null;
    let chunk;
    try {
      chunk = decoder.decode(bytes, { stream: true });
    } catch {
      return textFileError();
    }
    if (binaryControls.test(chunk)) return textFileError();
    consume(chunk);
  }
  try {
    consume(decoder.decode());
  } catch {
    return textFileError();
  }
  if (fragments.length) inspect(fragments.join(""));
  if (!records) return failure("No data rows found", "The export is empty or contains only comments.");
  if (invalid) {
    const detail = `Checked ${records} ${records === 1 ? "row" : "rows"}. ${invalid} ${invalid === 1 ? "needs" : "need"} attention.`;
    return {
      state: "error", title: "Check the file layout",
      detail: invalid > maxDiagnostics ? `${detail} Showing the first ${maxDiagnostics} issues.` : detail,
      issues,
    };
  }
  return {
    state: "success", title: "Format looks right",
    detail: `${records} data ${records === 1 ? "row passed" : "rows passed"} the format check.`, issues,
  };
}
