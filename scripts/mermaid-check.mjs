// Parses every ```mermaid block in the given files with Mermaid 11 (no browser needed).
// Usage: MERMAID_NODE_MODULES=/path/to/node_modules node scripts/mermaid-check.mjs file.md...
// The node_modules dir must contain mermaid@11 and jsdom.
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { pathToFileURL } from 'node:url';
import path from 'node:path';

const nm = process.env.MERMAID_NODE_MODULES;
if (!nm) { console.error('MERMAID_NODE_MODULES not set'); process.exit(2); }
const require = createRequire(path.join(nm, 'x.js'));
const { JSDOM } = require('jsdom');
const dom = new JSDOM('<!doctype html><html><body></body></html>', { pretendToBeVisual: true });
for (const k of ['window', 'document', 'navigator', 'Element', 'HTMLElement', 'SVGElement', 'DOMParser', 'MutationObserver']) {
  if (!(k in globalThis)) Object.defineProperty(globalThis, k, { value: dom.window[k] ?? dom.window, configurable: true });
}
const mermaid = (await import(pathToFileURL(path.join(nm, 'mermaid/dist/mermaid.core.mjs')).href)).default;
mermaid.initialize({ startOnLoad: false, securityLevel: 'loose' });

let failed = 0, total = 0;
for (const file of process.argv.slice(2)) {
  const text = readFileSync(file, 'utf8');
  const blocks = file.endsWith('.mmd') ? [text] : [...text.matchAll(/```mermaid\n([\s\S]*?)```/g)].map(m => m[1]);
  for (const b of blocks) {
    total++;
    try { await mermaid.parse(b); }
    catch (e) { failed++; console.log(`FAIL ${file}: ${String(e.message || e).split('\n').slice(0, 4).join(' | ')}`); }
  }
}
console.log(failed ? `${failed}/${total} diagrams failed` : `OK ${total} diagrams`);
process.exit(failed ? 1 : 0);
