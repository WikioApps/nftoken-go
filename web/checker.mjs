import { checkSelection } from "./format.mjs";

const picker = document.querySelector("#file");
const dropArea = document.querySelector("#drop-area");
const result = document.querySelector("#result");
const title = document.querySelector("#summary");
const detail = document.querySelector("#detail");
const issues = document.querySelector("#issues");
let current;

function show(report) {
  title.textContent = report.title;
  detail.textContent = report.detail;
  issues.replaceChildren();
  for (const issue of report.issues ?? []) {
    const item = document.createElement("li");
    item.textContent = `Line ${issue.line} — ${issue.reason}`;
    issues.append(item);
  }
  issues.hidden = !issues.childElementCount;
  result.dataset.state = report.state;
  result.hidden = false;
}

async function check(files) {
  current?.abort();
  const request = new AbortController();
  current = request;
  show({ state: "working", title: "Checking file…", detail: "Reading on this device." });
  try {
    const report = await checkSelection(files, request.signal);
    if (!request.signal.aborted) show(report);
  } catch {
    if (!request.signal.aborted) {
      show({ state: "error", title: "Could not finish the check", detail: "Choose the file again in an up-to-date browser." });
    }
  } finally {
    if (current === request) current = undefined;
  }
}

picker.addEventListener("change", () => {
  const files = Array.from(picker.files);
  picker.value = "";
  if (files.length) check(files);
});

document.addEventListener("dragover", (event) => {
  event.preventDefault();
  dropArea.classList.add("dragging");
});
document.addEventListener("dragleave", (event) => {
  if (!event.relatedTarget) dropArea.classList.remove("dragging");
});
document.addEventListener("drop", (event) => {
  event.preventDefault();
  dropArea.classList.remove("dragging");
  check(Array.from(event.dataTransfer.files));
});
