// Counts the boxes in the tracker of docs/SPEC.md and redraws its bars.
// Run after ticking a box: node scripts/progress.mjs
import { readFileSync, writeFileSync } from "node:fs";
const file = new URL("../docs/SPEC.md", import.meta.url);
let doc = readFileSync(file, "utf8");
const bar = (n, of) => { const p = Math.floor(n / of * 100); return `${"█".repeat(Math.floor(p / 5)).padEnd(20, "░")} ${p}% (${n} of ${of})`; };
const between = name => { const m = doc.match(new RegExp(`<!-- ${name} -->\\n([\\s\\S]*?)<!-- /${name} -->`)); if (!m) throw new Error(`no ${name} in SPEC.md`); return m[1]; };
const rows = text => text.split("\n").map(l => l.match(/✅|⬜/g)).filter(Boolean);
const v1 = rows(between("v1")), later = rows(between("later"));
if (!v1.length || v1.some(r => r.length !== 3) || later.some(r => r.length !== 1)) throw new Error("each v1 row needs 3 boxes, each later row 1");
const done = (list, i) => list.filter(r => r[i] === "✅").length;
const lines = [["Built", v1, 0], ["Tested", v1, 1], ["Live", v1, 2], ["Later", later, 0]].map(([name, list, i]) => `${name.padEnd(7)} ${bar(done(list, i), list.length)}`);
between("bars"); // must be there
doc = doc.replace(/<!-- bars -->[\s\S]*?<!-- \/bars -->/, () => "<!-- bars -->\n```\n" + lines.join("\n") + "\n```\n<!-- /bars -->");
doc = doc.replace(/^\| Progress \|.*$/m, () => `| Progress | Version 1: ${lines.slice(0, 3).map(l => l.replace(/^(\w+).* (\d+%).*$/, "$2 $1").toLowerCase()).join(", ")}. See [section 17](#17-progress-tracker) |`);
writeFileSync(file, doc);
console.log(lines.join("\n"));
