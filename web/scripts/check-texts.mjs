// Every text on a page needs English: t("…"), and texts kept in constants.
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
const files = dir => readdirSync(dir, { withFileTypes: true }).flatMap(f => f.isDirectory() ? files(join(dir, f.name)) : /\.tsx?$/.test(f.name) ? [join(dir, f.name)] : []);
const known = new Set([...readFileSync("lib/texts.ts", "utf8").matchAll(/"((?:[^"\\]|\\.)*)":/g)].map(m => m[1]));
let bad = 0, found = 0;
for (const f of ["app", "components", "lib"].flatMap(files).filter(f => !f.endsWith("texts.ts"))) {
  const code = readFileSync(f, "utf8");
  for (const m of code.matchAll(/\b(?:t|say)\("((?:[^"\\]|\\.)*)"|\/\*t\*\/ ?"((?:[^"\\]|\\.)*)"/g)) {
    found++;
    if (!known.has(m[1] ?? m[2])) { console.error(`${f}: no English for "${m[1] ?? m[2]}"`); bad++; }
  }
  // Text between tags that is not in t(): two or more letters.
  for (const m of code.matchAll(/>([^<>{}=;()&|?:]*[A-Za-z]{2}[^<>{}=;()&|?:]*)<\//g))
    if (f.endsWith(".tsx") && !["Indonesia", "English", "SlipLedger", "WIB", "WITA", "WIT", "+Admin"].includes(m[1].trim())) { console.error(`${f}: plain text "${m[1].trim()}"`); bad++; }
}
if (bad || found < 120) { console.error(`${bad} problems, ${found} texts`); process.exit(1); }
console.log(`${found} texts have English`);
