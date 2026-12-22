// Checks PYQ Vault's paper index (data.js) against the files in papers/.
// Fails on: a listed paper that is missing, a file that is not a PDF, and byte-identical
// duplicates (two subjects showing the same paper is almost always a wrong upload).
// Warns on: PDFs nobody links to.
// Run from anywhere: node tools/check-data.mjs
import { createHash } from "node:crypto";
import { readFileSync, readdirSync, existsSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import vm from "node:vm";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const sandbox = { window: {} };
vm.runInNewContext(readFileSync(join(root, "data.js"), "utf8"), sandbox);
const subjects = sandbox.window.PYQ_DATA;
if (!Array.isArray(subjects) || subjects.length === 0) {
  console.error("data.js did not define window.PYQ_DATA");
  process.exit(1);
}

const errors = [];
const warnings = [];
const listed = new Set();

for (const subject of subjects) {
  for (const key of ["code", "name"]) {
    if (!subject[key]) errors.push(`a subject has no ${key}: ${JSON.stringify(subject).slice(0, 80)}`);
  }
  for (const paper of subject.papers ?? []) {
    const file = paper.file;
    listed.add(file);
    const path = join(root, file);
    if (!file?.startsWith("papers/")) {
      errors.push(`${subject.code}: "${file}" is not under papers/`);
    } else if (!existsSync(path)) {
      errors.push(`${subject.code}: ${file} is listed but missing`);
    } else if (readFileSync(path).subarray(0, 5).toString() !== "%PDF-") {
      errors.push(`${subject.code}: ${file} is not a PDF`);
    }
  }
}

const seen = new Map();
for (const name of readdirSync(join(root, "papers")).filter((n) => n.endsWith(".pdf")).sort()) {
  const file = `papers/${name}`;
  if (!listed.has(file)) warnings.push(`${file} is not linked from data.js`);
  const hash = createHash("sha256").update(readFileSync(join(root, file))).digest("hex");
  if (seen.has(hash)) errors.push(`${file} is identical to ${seen.get(hash)}`);
  else seen.set(hash, file);
}

for (const w of warnings) console.log(`::warning::${w}`);
for (const e of errors) console.log(`::error::${e}`);
console.log(`${subjects.length} subjects, ${listed.size} papers listed, ${errors.length} errors, ${warnings.length} warnings`);
process.exit(errors.length ? 1 : 0);
