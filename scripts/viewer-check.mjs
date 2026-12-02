// Checks a generated index.html without a browser.
//  1. Every diagram in the inlined payload (flowcharts with their click lines,
//     sequences, component graph) parses with real Mermaid 11.
//  2. The viewer script runs in jsdom with a stubbed `mermaid` global: sidebar,
//     hash routing, tabs, drawer, call tree. Any uncaught error fails the check.
// Usage: MERMAID_NODE_MODULES=/path/to/node_modules node scripts/viewer-check.mjs routeflow-out/index.html
// The node_modules dir must contain mermaid@11 and jsdom.
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { pathToFileURL } from 'node:url';
import path from 'node:path';

const nm = process.env.MERMAID_NODE_MODULES;
if (!nm) { console.error('MERMAID_NODE_MODULES not set'); process.exit(2); }
const file = process.argv[2];
if (!file) { console.error('usage: viewer-check.mjs index.html'); process.exit(2); }
const require = createRequire(path.join(nm, 'x.js'));
const { JSDOM, VirtualConsole } = require('jsdom');

const html = readFileSync(file, 'utf8');
const m = html.match(/<script id="rf-data" type="application\/json">([\s\S]*?)<\/script>/);
if (!m) { console.error('no rf-data script'); process.exit(1); }
const data = JSON.parse(m[1]);
const fails = [];
const fail = (msg) => { fails.push(msg); console.log('FAIL ' + msg); };

// ---- 1. parse every diagram with real Mermaid ----
{
  const dom = new JSDOM('<!doctype html><html><body></body></html>', { pretendToBeVisual: true });
  for (const k of ['window', 'document', 'navigator', 'Element', 'HTMLElement', 'SVGElement', 'DOMParser', 'MutationObserver', 'CSSStyleSheet', 'getComputedStyle', 'SVGSVGElement', 'XMLSerializer']) {
    if (!(k in globalThis)) Object.defineProperty(globalThis, k, { value: dom.window[k] ?? dom.window, configurable: true });
  }
  // jsdom has no layout; fake text sizes so mermaid.render can run too.
  dom.window.SVGElement.prototype.getBBox = function () { return { x: 0, y: 0, width: 80, height: 20 }; };
  dom.window.SVGElement.prototype.getComputedTextLength = function () { return 80; };
  // When intersectPolygon finds no edge/shape intersection it returns the node object
  // itself; Mermaid then btoa()s it, label and all, which throws on non-Latin1 chars.
  // The fake sizes here make that common. index.html carries the same UTF-8 fallback
  // in case a browser hits it too (not verified in a real browser).
  let btoaFallbacks = 0;
  const realBtoa = globalThis.btoa;
  globalThis.btoa = (s) => {
    try { return realBtoa(s); } catch { btoaFallbacks++; return Buffer.from(s, 'utf8').toString('base64'); }
  };
  const mermaid = (await import(pathToFileURL(path.join(nm, 'mermaid/dist/mermaid.core.mjs')).href)).default;
  mermaid.initialize({ startOnLoad: false, securityLevel: 'loose', maxTextSize: 5000000, maxEdges: 20000 });
  const diagrams = [['overview components', data.Overview.Components]];
  for (const [id, d] of Object.entries(data.Diagrams)) diagrams.push([id + ' flow', d.Flow], [id + ' seq', d.Seq]);
  let clicks = 0, n = 0;
  for (const [name, text] of diagrams) {
    if (!text) continue;
    clicks += (text.match(/^\s*click /gm) || []).length;
    try { await mermaid.parse(text); }
    catch (e) { fail(`parse ${name}: ${String(e.message || e).split('\n').slice(0, 3).join(' | ')}`); continue; }
    // Render too, and check every flowchart click target exists in the SVG under the id
    // format the viewer resolves ("<svg>-sgN" for clusters, "<svg>-flowchart-<id>-<n>" for nodes).
    try {
      const id = 'chk' + (++n);
      const { svg } = await mermaid.render(id, text);
      const domIds = new Set([...svg.matchAll(/<g class="(?:node|cluster)[^"]*" id="([^"]*)"/g)].map((x) => x[1]));
      for (const [, target] of text.matchAll(/^\s*click (\S+) call /gm)) {
        const ok = [...domIds].some((d) => d.split('-').includes(target));
        if (!ok) fail(`render ${name}: click target ${target} has no element`);
      }
    } catch (e) { fail(`render ${name}: ${String(e.message || e).split('\n')[0]}`); }
  }
  console.log(`parsed and rendered ${diagrams.length} diagrams (${clicks} click lines, ${btoaFallbacks} jsdom btoa fallbacks)`);
  if (!clicks) fail('no click lines in payload');
}

// ---- 2. run the viewer with a stubbed mermaid ----
const errors = [];
const vc = new VirtualConsole();
vc.on('jsdomError', (e) => errors.push(String(e.stack || e)));
vc.on('error', (...a) => errors.push(a.join(' ')));
process.on('unhandledRejection', (e) => errors.push('unhandled rejection: ' + (e && e.stack || e)));

const renders = [];
const dom = new JSDOM(html, {
  url: 'file:///tmp/routeflow-out/index.html',
  runScripts: 'dangerously',
  pretendToBeVisual: true,
  virtualConsole: vc,
  beforeParse(w) {
    w.addEventListener('error', (e) => errors.push('window error: ' + (e.error && e.error.stack || e.message)));
    // No canvas in jsdom; views.js falls back to estimated text widths.
    w.HTMLCanvasElement.prototype.getContext = () => null;
    // A fake SVG with a cluster and a node whose DOM ids follow Mermaid's formats.
    w.mermaid = {
      initialize() {},
      render: async (id, text) => {
        renders.push(text);
        return { svg: `<svg id="${id}" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300"><g class="clusters"><g class="cluster" id="${id}-sg1"><rect width="10" height="10"></rect></g></g><g class="nodes"><g class="node" id="${id}-flowchart-n1-0"><rect width="5" height="5"></rect></g></g></svg>` };
      },
    };
  },
});
const w = dom.window;
const doc = w.document;
const tick = () => new Promise((r) => setTimeout(r, 20));
const go = async (hash) => { w.location.hash = hash; await tick(); await tick(); };
const check = (cond, msg) => { if (!cond) fail(msg); };

await tick();
const eps = data.Output.Endpoints;
const epItems = () => doc.querySelectorAll('.rf-item[data-id]').length;
check(epItems() === eps.length, `sidebar lists ${epItems()} of ${eps.length} endpoints`);
const topics = data.Output.Topics || [];
check(doc.querySelectorAll('.rf-item[data-topic]').length === topics.length, 'sidebar does not list every topic');
const secs = [...doc.querySelectorAll('.rf-sec-head .rf-sec-t')].map((x) => x.textContent);
check([...doc.querySelectorAll('.rf-sec')].every((d) => !d.open), 'menu sections should start closed');
for (const [kind, name] of [['http', 'CRUD'], ['consumer', 'Publisher & Consumer'], ['job', 'Job']]) {
  if (eps.some((e) => e.Kind === kind)) check(secs.includes(name), `sidebar has no ${name} section`);
}
check(doc.querySelectorAll('.rf-card').length >= 2, 'overview has no stat cards');

// Search and method chips.
const search = doc.getElementById('rf-search');
search.value = eps[0].Path;
search.dispatchEvent(new w.Event('input'));
const shown = doc.querySelectorAll('.rf-item').length;
check(shown >= 1 && shown <= eps.length, `search for ${eps[0].Path} shows ${shown}`);
search.value = 'no-such-endpoint-xyz';
search.dispatchEvent(new w.Event('input'));
check(doc.querySelectorAll('.rf-item').length === 0, 'search does not filter');
search.value = '';
search.dispatchEvent(new w.Event('input'));
const chip = doc.querySelector('.rf-chip');
chip.click();
const byMethod = eps.filter((e) => e.Method === chip.textContent).length;
check(epItems() === byMethod, `method chip ${chip.textContent} shows wrong count`);
chip.click();

// Every endpoint, every tab.
for (const ep of eps) {
  for (const tab of ['canvas', 'map', 'trace', 'sequence', 'lanes', 'flow', 'seq', 'tree', 'md']) {
    await go(`#/ep/${encodeURIComponent(ep.ID)}/${tab}`);
    const on = doc.querySelector('.rf-tab-on');
    check(on && on.getAttribute('data-tab') === tab, `${ep.ID}: tab ${tab} not selected`);
    check(doc.querySelector('.rf-title .rf-path')?.textContent === ep.Path, `${ep.ID}: header path`);
  }
}

const ep = eps.find((e) => data.Diagrams[e.ID]?.Flow.includes('click ')) || eps[0];
const d = data.Diagrams[ep.ID];

// Summary views. jsdom has no elkjs, so canvas/map must show the offline note; the others draw.
for (const tab of ['trace', 'sequence', 'lanes']) {
  await go(`#/ep/${encodeURIComponent(ep.ID)}/${tab}`);
  check(doc.querySelectorAll('.rv-fig [data-n]').length > 0, `${tab} view drew no clickable rows`);
  check(!doc.querySelector('.rv-err'), `${tab} view error: ` + doc.querySelector('.rv-err')?.textContent);
}
await go(`#/ep/${encodeURIComponent(ep.ID)}/canvas`);
check(w.ELK || doc.querySelector('.rv-err')?.textContent.includes('elkjs'), 'canvas without elkjs shows no note');
await go(`#/ep/${encodeURIComponent(ep.ID)}/trace`);
doc.querySelector('.rv-fig [data-n]').click();
check(!doc.getElementById('rf-drawer').hidden && doc.getElementById('rf-drawer-title').textContent.includes(data.Output.Funcs[ep.Func].Name), 'trace row did not open its func');
doc.getElementById('rf-drawer-close').click();

await go(`#/ep/${encodeURIComponent(ep.ID)}/seq`);
check(doc.querySelector('.rf-panel')?.getAttribute('data-tab') === 'seq', 'seq panel not shown');
check(renders[renders.length - 1] === d.Seq, 'seq tab did not render the sequence diagram');

// Click the cluster in the flowchart: should open the drawer for sg1's func.
await go(`#/ep/${encodeURIComponent(ep.ID)}/flow`);
check(renders[renders.length - 1] === d.Flow, 'flow tab did not render the flowchart with clicks');
const sg1 = (d.Flow.match(/^\s*click sg1 call rfShow\("(.*)"\)/m) || [])[1];
const cluster = doc.querySelector('.rf-stage g.cluster');
check(cluster && cluster.classList.contains('rf-click'), 'cluster not marked clickable');
cluster?.querySelector('rect').dispatchEvent(new w.MouseEvent('click', { bubbles: true }));
const drawer = doc.getElementById('rf-drawer');
check(!drawer.hidden, 'clicking a cluster did not open the drawer');
const fsg = data.Output.Funcs[data.Aliases[sg1]];
check(fsg && doc.getElementById('rf-drawer-title').textContent.includes(fsg.Name), 'drawer shows the wrong func for sg1');
doc.getElementById('rf-drawer-close').click();
check(drawer.hidden, 'drawer did not close');

// Click a plain node: opens its own click target, else the func of its subgraph.
{
  let sg = null, want = null;
  for (const l of d.Flow.split('\n')) {
    const s = l.match(/^\s*subgraph (\w+)/);
    if (s) sg = s[1];
    else if (/^\s*end\s*$/.test(l)) sg = null;
    else if (sg && /^\s*n1\s*[[({>]/.test(l)) want = sg;
  }
  want = (d.Flow.match(/^\s*click n1 call rfShow\("(.*)"\)/m) || [])[1] || (d.Flow.match(new RegExp(`^\\s*click ${want} call rfShow\\("(.*)"\\)`, 'm')) || [])[1];
  const fn = data.Output.Funcs[data.Aliases[want]];
  doc.querySelector('.rf-stage g.node rect').dispatchEvent(new w.MouseEvent('click', { bubbles: true }));
  check(!drawer.hidden && fn && doc.getElementById('rf-drawer-title').textContent.includes(fn.Name), 'clicking node n1 did not open its func');
  doc.getElementById('rf-drawer-close').click();
}

// rfShow directly.
const fid = ep.Func;
w.rfShow(fid);
check(!drawer.hidden, 'rfShow did not open the drawer');
const src = doc.querySelector('#rf-drawer .rf-src');
check(src && src.textContent.includes('func'), 'drawer has no source text');
check(doc.querySelector('#rf-drawer .rf-ln')?.textContent === String(data.Output.Funcs[fid].Pos.Line), 'line numbers do not start at Pos.Line');
check(doc.querySelectorAll('#rf-drawer .rf-k').length > 0, 'no keyword highlighting');
check(doc.getElementById('rf-drawer-loc').getAttribute('href')?.startsWith('vscode://file/'), 'no vscode link in drawer');

// SQL detail of a func that has one.
const sqlFunc = Object.values(data.Output.Funcs).find((f) => JSON.stringify(f.Body || []).includes('"Detail"'));
if (sqlFunc) {
  w.rfShow(sqlFunc.ID);
  check(doc.querySelectorAll('#rf-drawer .rf-sql').length > 0, `no SQL shown for ${sqlFunc.ID}`);
}

// Call tree items open the drawer.
await go(`#/ep/${encodeURIComponent(ep.ID)}/tree`);
const items = doc.querySelectorAll('.rf-tree-item.rf-click');
check(items.length === d.TreeFuncs.length, `call tree has ${items.length} clickable items, want ${d.TreeFuncs.length}`);
doc.getElementById('rf-drawer-close').click();
items[items.length - 1]?.click();
check(!drawer.hidden && doc.getElementById('rf-drawer-title').textContent.includes(data.Output.Funcs[d.TreeFuncs[d.TreeFuncs.length - 1]].Name), 'tree item did not open its func');

await go(`#/ep/${encodeURIComponent(ep.ID)}/md`);
check(doc.querySelector('.rf-md')?.textContent === d.Markdown, 'markdown tab text differs');

// Header vscode link.
await go(`#/ep/${encodeURIComponent(ep.ID)}/flow`);
check([...doc.querySelectorAll('.rf-meta a.rf-loc')].some((a) => a.href.startsWith('vscode://file/')), 'header has no vscode link');

// Topic pages link publishers and consumers.
for (const t of topics) {
  await go(`#/topic/${encodeURIComponent(t.Name)}`);
  check(doc.querySelectorAll('.rf-tcard').length === t.Publishers.length + t.Consumers.length, `topic ${t.Name} shows wrong cards`);
}

// Both side menus toggle.
await go(`#/ep/${encodeURIComponent(ep.ID)}/canvas`);
const app = doc.querySelector('.rf-app');
doc.querySelector('.rf-side-btn').click(); await tick();
check(app.classList.contains('rf-side-off'), 'menu did not hide');
doc.querySelector('.rf-side-btn').click(); await tick();
check(!app.classList.contains('rf-side-off'), 'menu did not show');
const infoOn = app.classList.contains('rf-info-on');
doc.querySelector('.rf-info-btn').click(); await tick();
check(app.classList.contains('rf-info-on') !== infoOn, 'details did not toggle');
doc.querySelector('.rf-info-btn').click(); await tick();

await go('#/');
check(doc.querySelector('.rf-title')?.textContent.includes(data.Output.Module || 'module') && doc.querySelector('.rf-card'), 'overview not shown for #/');
// Keyboard: [ toggles the menu.
doc.dispatchEvent(new w.KeyboardEvent('keydown', { key: '[', bubbles: true })); await tick();
check(app.classList.contains('rf-side-off'), '[ did not hide the menu');
doc.dispatchEvent(new w.KeyboardEvent('keydown', { key: '[', bubbles: true })); await tick();
await tick();

check(!doc.querySelector('.rf-error'), 'rf-error shown: ' + doc.querySelector('.rf-error')?.textContent);
for (const e of errors) fail('error: ' + e);
console.log(fails.length ? `${fails.length} checks failed` : `OK viewer: ${eps.length} endpoints, ${renders.length} renders`);
process.exit(fails.length ? 1 : 0);
