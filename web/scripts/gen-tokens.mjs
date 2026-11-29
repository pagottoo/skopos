// Regenerates web/src/styles/tokens.css from docs/design-system/tokens.json.
// Usage (from web/): node scripts/gen-tokens.mjs
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../..");
const t = JSON.parse(fs.readFileSync(path.join(root, "docs/design-system/tokens.json"), "utf8"));
const themes = t.color.themes.map((x) => x.id);
const val = (k, id) => (typeof k.value === "string" ? k.value : k.value[id] ?? k.value[themes[0]]);

let out = "/* Skopos — generated from tokens.json */\n/* Source of truth: docs/design-system/tokens.json. Do not edit by hand; regenerate. */\n\n";
out += t.type.fonts.map((f) => `@font-face {\n  font-family: "${f.family}";\n  src: url("./fonts/${path.basename(f.file)}") format("woff2");\n  font-weight: ${f.weight};\n  font-style: normal;\n  font-display: swap;\n}`).join("\n") + "\n\n";
themes.forEach((id, i) => {
  out += `${i ? "" : ":root, "}[data-theme="${id}"] {\n  color-scheme: ${id};\n` +
    [...t.color.tokens, ...(t.shadow?.tokens ?? [])].map((k) => `  --${k.name}: ${val(k, id)};`).join("\n") + "\n}\n\n";
});
const flat = ["spacing", "radius", "size", "zIndex"].flatMap((f) => t[f]?.tokens ?? []);
out += ":root {\n" + flat.map((k) => `  --${k.name}: ${k.value};`).join("\n") + "\n" +
  Object.entries(t.type.families).map(([k, s]) => `  --font-${k}: ${s};`).join("\n") + "\n}\n\n";
for (const g of t.type.groups) for (const s of g.styles) {
  out += `.${s.name} { font-family: var(--font-${s.family || g.family}); font-size: ${s.fontSize}; line-height: ${s.lineHeight}; font-weight: ${s.fontWeight};${s.letterSpacing ? ` letter-spacing: ${s.letterSpacing};` : ""} }\n`;
}
fs.writeFileSync(path.join(root, "web/src/styles/tokens.css"), out);
console.log("wrote web/src/styles/tokens.css");
