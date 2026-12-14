// Every reason and note in the data must have German wording (the site is in
// German; the matcher writes English).
"use strict";
const fs = require("fs");
const path = require("path");
const root = path.join(__dirname, "..", "..");
require("vm").runInThisContext(fs.readFileSync(path.join(root, "web", "de.js"), "utf8").replace(/^"use strict";/, "") + "\nglobalThis.de = de;");

const english = /\b(the|not|found|road|street|route|placed|drawn|only|where|text|end|ends|of)\b/;
const files = [];
for (const dir of ["data/network", "data/network/laender"]) {
  const d = path.join(root, dir);
  if (!fs.existsSync(d)) continue;
  for (const f of fs.readdirSync(d)) if (f.endsWith("-sections.json") || f.startsWith("federal-")) files.push(path.join(d, f));
}
const missing = new Map();
const check = (s) => {
  if (!s) return;
  const t = de(s).replace(/„[^“]*“/g, "").replace(/"[^"]*"/g, "");
  if (english.test(t)) missing.set(s.replace(/\d+(\.\d+)?/g, "N").replace(/"[^"]*"/g, '"X"'), s);
};
for (const f of files) {
  let d = JSON.parse(fs.readFileSync(f, "utf8"));
  if (!Array.isArray(d)) d = d.sections || [];
  for (const s of d) {
    check(s.reason);
    for (const e of s.elements || []) check(e.note);
    for (const p of s.points || []) check(p.note);
  }
}
if (missing.size) {
  console.log("no German wording for:\n" + [...missing.keys()].join("\n"));
  process.exit(1);
}
console.log(`de.js: all notes in ${files.length} files have German wording`);
