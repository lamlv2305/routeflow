// routeflow viewer. Vanilla JS, no build step. All data comes from #rf-data.
// Data is only ever inserted with textContent / createElement; innerHTML is used only for
// Mermaid's own SVG and for views.js output, which escapes every data value.
(function () {
  'use strict';

  var D = JSON.parse(document.getElementById('rf-data').textContent);
  var out = D.Output || {};
  var funcs = out.Funcs || {};
  var eps = out.Endpoints || [];
  var byId = {};
  eps.forEach(function (e) { byId[e.ID] = e; });
  var topics = out.Topics || [];
  var byTopic = {};
  topics.forEach(function (t) { byTopic[t.Name] = t; });
  var CRUD_KINDS = { http: 1, grpc: 1, connect: 1 };
  var rpcByPath = {};
  eps.forEach(function (e) { if (e.Kind === 'grpc') rpcByPath[e.Path] = e.ID; });

  var METHOD_ORDER = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE'];
  var VIEWS = window.rfViews ? window.rfViews.kinds : [];
  var TABS = VIEWS.map(function (v) { return [v[0], v[1]]; }).concat([['flow', 'Detail flowchart'], ['seq', 'Detail sequence'], ['tree', 'Call tree'], ['md', 'Markdown']]);
  var DIAGRAM_TABS = { flow: 'Flow', seq: 'Seq' };
  var THEMES = [['midnight', 'Midnight'], ['daylight', 'Daylight'], ['blueprint', 'Blueprint'], ['ember', 'Ember']];
  var state = { q: '', methods: {} };
  // pref reads/writes a saved UI switch; memory wins when storage is unavailable (file://, private mode).
  var prefs = {};
  function pref(key, val) {
    if (val !== undefined) { prefs[key] = val; try { localStorage.setItem(key, val); } catch (e) {} return val; }
    if (key in prefs) return prefs[key];
    try { return localStorage.getItem(key); } catch (e) { return null; }
  }
  var renderSeq = 0;

  // el('div', {className: 'x', onclick: fn}, child, 'text', ...)
  function el(tag, attrs) {
    var n = document.createElement(tag);
    if (attrs) {
      Object.keys(attrs).forEach(function (k) {
        var v = attrs[k];
        if (v === undefined || v === null) return;
        if (k === 'text') n.textContent = v;
        else if (k.slice(0, 2) === 'on') n.addEventListener(k.slice(2), v);
        else if (k === 'className' || k === 'href' || k === 'title' || k === 'type') n[k] = v;
        else n.setAttribute(k, v);
      });
    }
    for (var i = 2; i < arguments.length; i++) {
      var c = arguments[i];
      if (c === null || c === undefined || c === false) continue;
      n.appendChild(typeof c === 'string' ? document.createTextNode(c) : c);
    }
    return n;
  }

  function vscodeLink(pos) {
    if (!pos || !pos.File) return null;
    var text = pos.File + ':' + pos.Line;
    if (!D.Root) return el('span', { className: 'rf-loc', text: text });
    return el('a', { className: 'rf-loc', href: 'vscode://file/' + D.Root.replace(/^\//, '') + '/' + pos.File + ':' + pos.Line, text: text });
  }

  function methodBadge(m) {
    return el('span', { className: 'rf-m rf-m-' + String(m || '').toLowerCase(), text: m || '?' });
  }

  function statusClass(s) {
    if (s >= 500) return 'rf-bad';
    if (s >= 400) return 'rf-warn';
    if (s >= 200 && s < 300) return 'rf-ok';
    return '';
  }

  // ---------- sidebar ----------

  function searchText(ep) {
    var parts = [ep.Method, ep.Path, ep.Handler, ep.Resource, ep.Group, ep.Doc].concat(ep.Topics || [], ep.Schedule || [], ep.Publishes || []);
    (ep.Middleware || []).forEach(function (m) { parts.push(m); });
    (ep.Touches || []).forEach(function (t) { parts.push(t.System + ' ' + t.Op); });
    return parts.join(' ').toLowerCase();
  }

  function matches(ep) {
    var ms = Object.keys(state.methods).filter(function (k) { return state.methods[k]; });
    if (ms.length && ms.indexOf(ep.Method) < 0) return false;
    var text = searchText(ep);
    return state.q.split(/\s+/).every(function (w) { return !w || text.indexOf(w) >= 0; });
  }

  function buildChips() {
    var seen = {};
    eps.forEach(function (e) { seen[e.Method] = true; });
    var ms = Object.keys(seen).sort(function (a, b) {
      var ia = METHOD_ORDER.indexOf(a), ib = METHOD_ORDER.indexOf(b);
      return (ia < 0 ? 99 : ia) - (ib < 0 ? 99 : ib) || (a < b ? -1 : 1);
    });
    var box = document.getElementById('rf-chips');
    ms.forEach(function (m) {
      var b = el('button', { type: 'button', className: 'rf-chip', text: m, 'aria-pressed': 'false' });
      b.addEventListener('click', function () {
        state.methods[m] = !state.methods[m];
        b.setAttribute('aria-pressed', String(!!state.methods[m]));
        renderList();
      });
      box.appendChild(b);
    });
  }

  // dotPrefix is the dotted prefix every name shares ("shop." for shop.order.x, shop.user.y).
  function dotPrefix(names) {
    if (names.length < 2) return '';
    var p = names[0].slice(0, names[0].lastIndexOf('.') + 1);
    names.forEach(function (n) { while (p && n.indexOf(p) !== 0) p = p.slice(0, p.slice(0, -1).lastIndexOf('.') + 1); });
    return p;
  }
  var SUB_PREFIX = dotPrefix(eps.filter(function (e) { return e.Kind === 'consumer'; }).map(function (e) { return e.Path; }));

  function shortName(e) { return e.Kind === 'consumer' && SUB_PREFIX ? e.Path.slice(SUB_PREFIX.length) : e.Path; }

  function epLink(e) {
    return el('a', { className: 'rf-item', href: '#/ep/' + encodeURIComponent(e.ID) + '/' + TABS[0][0], 'data-id': e.ID, title: e.Path + ' · ' + e.Handler },
      methodBadge(e.Method), el('span', { className: 'rf-path', text: shortName(e) }));
  }

  // section is a sidebar accordion group: closed by default, one open at a time (native
  // <details name>). While searching every group with results opens.
  function section(key, title, n, body) {
    var d = el('details', { className: 'rf-sec', name: state.q ? null : 'rf-sec', 'data-key': key },
      el('summary', { className: 'rf-sec-head' }, el('span', { className: 'rf-chev', 'aria-hidden': 'true' }), el('span', { className: 'rf-sec-t', text: title }), el('span', { className: 'rf-sec-n', text: String(n) })));
    d.open = !!state.q || pref('rf-sec-open') === key;
    d.addEventListener('toggle', function () {
      if (d.open) pref('rf-sec-open', key);
      else if (pref('rf-sec-open') === key) pref('rf-sec-open', '');
    });
    body.forEach(function (x) { d.appendChild(x); });
    return d;
  }

  function sub(name) { return el('div', { className: 'rf-group-name', text: name }); }

  var SECTIONS = { crud: 'CRUD', pubsub: 'Publisher & Consumer', job: 'Job' };

  // openSection shows the menu with one group open, for cards and breadcrumbs.
  function openSection(key) {
    pref('rf-sec-open', key);
    if (!sideOpen()) { pref('rf-side', 'on'); route(); }
    renderList();
    var d = document.querySelector('.rf-sec[data-key="' + key + '"]');
    if (d) { d.open = true; d.querySelector('summary').focus(); }
  }

  // pageHead writes the breadcrumb and title row. trail is [[sectionKey, label], ...].
  function pageHead(m, trail, h1) {
    if (trail && trail.length) {
      var nav = el('nav', { className: 'rf-crumbs', 'aria-label': 'Breadcrumb' });
      trail.forEach(function (c, i) {
        if (i) nav.appendChild(el('span', { className: 'rf-crumb-sep', 'aria-hidden': 'true', text: '›' }));
        nav.appendChild(c[0] ? el('button', { type: 'button', className: 'rf-crumb', text: c[1], onclick: function () { openSection(c[0]); } }) : el('span', { className: 'rf-crumb', text: c[1] }));
      });
      m.appendChild(nav);
    }
    m.appendChild(h1);
  }

  function trailOf(ep) {
    if (ep.Kind === 'consumer') return [['pubsub', SECTIONS.pubsub], [null, 'Consumers']];
    if (ep.Kind === 'job') return [['job', SECTIONS.job], [null, ep.Router === 'cli' ? 'Command' : 'Scheduled']];
    return [['crud', SECTIONS.crud], [null, ep.Resource || '(other)']];
  }

  function renderList() {
    var list = document.getElementById('rf-list');
    list.replaceChildren();
    var shown = eps.filter(matches);

    var groups = {};
    shown.filter(function (e) { return CRUD_KINDS[e.Kind]; }).forEach(function (e) {
      var g = e.Resource || '(other)';
      (groups[g] = groups[g] || []).push(e);
    });
    var crud = [], n = 0;
    Object.keys(groups).sort().forEach(function (g) {
      var sec = el('div', { className: 'rf-group' }, sub(g));
      groups[g].forEach(function (e) { sec.appendChild(epLink(e)); n++; });
      crud.push(sec);
    });

    var subs = shown.filter(function (e) { return e.Kind === 'consumer'; });
    var q = state.q.split(/\s+/).filter(Boolean);
    var ts = topics.filter(function (t) {
      var text = t.Name.toLowerCase();
      return !Object.keys(state.methods).some(function (k) { return state.methods[k]; }) && q.every(function (w) { return text.indexOf(w) >= 0; });
    });
    var pc = [];
    if (subs.length) {
      var g1 = el('div', { className: 'rf-group' }, sub(SUB_PREFIX ? 'Consumers · ' + SUB_PREFIX + '*' : 'Consumers'));
      subs.forEach(function (e) { g1.appendChild(epLink(e)); });
      pc.push(g1);
    }
    if (ts.length) {
      var g2 = el('div', { className: 'rf-group' }, sub('Topics'));
      ts.forEach(function (t) {
        g2.appendChild(el('a', { className: 'rf-item', href: '#/topic/' + encodeURIComponent(t.Name), 'data-topic': t.Name,
          title: t.Name + ' · ' + t.Publishers.length + ' publishers, ' + t.Consumers.length + ' consumers' },
          methodBadge('TOPIC'), el('span', { className: 'rf-path', text: t.Name }),
          el('span', { className: 'rf-count', text: t.Publishers.length + '→' + t.Consumers.length })));
      });
      pc.push(g2);
    }

    var jobs = shown.filter(function (e) { return e.Kind === 'job'; });
    var jb = [];
    if (jobs.length) {
      var g3 = el('div', { className: 'rf-group' });
      jobs.forEach(function (e) {
        var a = epLink(e);
        a.title = e.Path + ' · ' + ((e.Schedule || []).join(', ') || e.Handler);
        g3.appendChild(a);
      });
      jb.push(g3);
    }

    if (!n && !pc.length && !jb.length) list.appendChild(el('p', { className: 'rf-muted', text: 'Nothing matches this search or method filter. Clear the search box or the method chips to see everything.' }));
    if (n) list.appendChild(section('crud', SECTIONS.crud, n, crud));
    if (pc.length) list.appendChild(section('pubsub', SECTIONS.pubsub, subs.length + ts.length, pc));
    if (jobs.length) list.appendChild(section('job', SECTIONS.job, jobs.length, jb));
    markActive();
  }

  function markActive() {
    var cur = (location.hash.match(/^#\/ep\/([^/]+)/) || [])[1];
    cur = cur ? decodeURIComponent(cur) : null;
    var topic = (location.hash.match(/^#\/topic\/([^/]+)/) || [])[1];
    topic = topic ? decodeURIComponent(topic) : null;
    document.querySelectorAll('.rf-item').forEach(function (a) {
      a.classList.toggle('rf-active', (cur && a.getAttribute('data-id') === cur) || (topic && a.getAttribute('data-topic') === topic));
    });
    var act = document.querySelector('.rf-item.rf-active');
    var sec = act && act.closest('details');
    if (sec && !sec.open) sec.open = true;
  }

  // ---------- diagram canvas ----------

  // clickMap maps diagram ids to rfShow args. Explicit click lines win; any other
  // node inside a subgraph opens that subgraph's func, since Mermaid draws nodes
  // outside their cluster's <g>.
  function clickMap(text) {
    var m = {}, inside = {}, open = [];
    String(text).split('\n').forEach(function (l) {
      var r = l.match(/^\s*click\s+(\S+)\s+call\s+rfShow\("(.*)"\)\s*$/);
      if (r) { m[r[1]] = r[2]; return; }
      if ((r = l.match(/^\s*subgraph\s+([A-Za-z_]\w*)/))) { open.push(r[1]); return; }
      if (/^\s*end\s*$/.test(l)) { open.pop(); return; }
      if (open.length && (r = l.match(/^\s*([A-Za-z_]\w*)\s*[[({>]/))) inside[r[1]] = open[open.length - 1];
    });
    Object.keys(inside).forEach(function (n) { if (!m[n] && m[inside[n]]) m[n] = m[inside[n]]; });
    return m;
  }

  // Mermaid DOM ids look like "<svgid>-flowchart-n12-3" or "<svgid>-sg2"; our ids have no "-".
  function funcFor(g, map) {
    var ids = [g.id, g.getAttribute('data-id')];
    for (var i = 0; i < ids.length; i++) {
      if (!ids[i]) continue;
      if (map[ids[i]]) return map[ids[i]];
      var parts = ids[i].split('-');
      for (var j = parts.length - 1; j >= 0; j--) if (map[parts[j]]) return map[parts[j]];
    }
    return null;
  }

  function canvas(text, name) {
    var view = el('div', { className: 'rf-canvas', tabindex: '0' });
    var stage = el('div', { className: 'rf-stage' });
    view.appendChild(stage);
    var t = { s: 1, x: 0, y: 0, w: 0, h: 0 };
    var map = clickMap(text);
    var status = el('span', { className: 'rf-muted rf-status' });

    function apply() { stage.style.transform = 'translate(' + t.x + 'px,' + t.y + 'px) scale(' + t.s + ')'; }
    function fit() {
      if (!t.w || !t.h) return;
      var vw = view.clientWidth || 800, vh = view.clientHeight || 600;
      t.s = Math.min(vw / t.w, vh / t.h, 1) * 0.96;
      t.x = (vw - t.w * t.s) / 2;
      t.y = Math.max(8, (vh - t.h * t.s) / 2);
      apply();
    }
    function actual() { t.s = 1; t.x = 8; t.y = 8; apply(); }
    function zoom(f, px, py) {
      var s = Math.min(8, Math.max(0.05, t.s * f));
      f = s / t.s;
      t.x = px - (px - t.x) * f;
      t.y = py - (py - t.y) * f;
      t.s = s;
      apply();
    }

    view.addEventListener('wheel', function (e) {
      e.preventDefault();
      var r = view.getBoundingClientRect();
      zoom(Math.exp(-e.deltaY * 0.0015), e.clientX - r.left, e.clientY - r.top);
    }, { passive: false });

    var drag = null;
    function onMove(e) {
      var dx = e.clientX - drag.x, dy = e.clientY - drag.y;
      if (Math.abs(dx) + Math.abs(dy) > 3) drag.moved = true;
      t.x = drag.tx + dx; t.y = drag.ty + dy;
      apply();
    }
    function onUp() {
      window.removeEventListener('mousemove', onMove);
      window.removeEventListener('mouseup', onUp);
      view.classList.remove('rf-grabbing');
      // Keep the flag until the click event of this same gesture has fired.
      var d = drag;
      drag = null;
      if (d.moved) { view.dataset.dragged = '1'; setTimeout(function () { delete view.dataset.dragged; }, 0); }
    }
    view.addEventListener('mousedown', function (e) {
      if (e.button !== 0) return;
      e.preventDefault();
      drag = { x: e.clientX, y: e.clientY, tx: t.x, ty: t.y, moved: false };
      view.classList.add('rf-grabbing');
      window.addEventListener('mousemove', onMove);
      window.addEventListener('mouseup', onUp);
    });

    stage.addEventListener('click', function (e) {
      if (view.dataset.dragged) return;
      var g = e.target.closest && e.target.closest('g.node, g.cluster');
      while (g && stage.contains(g)) {
        var fid = funcFor(g, map);
        if (fid) { window.rfShow(fid); return; }
        g = g.parentElement && g.parentElement.closest('g.node, g.cluster');
      }
    });

    function svgEl() { return stage.querySelector('svg'); }
    function svgText() {
      var svg = svgEl();
      if (!svg) return '';
      if (!svg.getAttribute('xmlns')) svg.setAttribute('xmlns', 'http://www.w3.org/2000/svg');
      return svg.outerHTML;
    }

    var bar = el('div', { className: 'rf-toolbar' },
      el('button', { type: 'button', className: 'rf-btn', text: 'Fit', onclick: fit }),
      el('button', { type: 'button', className: 'rf-btn', text: '1:1', onclick: actual }),
      el('button', { type: 'button', className: 'rf-btn', text: '+', title: 'Zoom in', onclick: function () { zoom(1.25, view.clientWidth / 2, view.clientHeight / 2); } }),
      el('button', { type: 'button', className: 'rf-btn', text: '−', title: 'Zoom out', onclick: function () { zoom(0.8, view.clientWidth / 2, view.clientHeight / 2); } }),
      el('button', { type: 'button', className: 'rf-btn', text: 'Copy Mermaid', onclick: function () { copy(text, status); } }),
      el('button', { type: 'button', className: 'rf-btn', text: 'Download SVG', onclick: function () {
        var s = svgText();
        if (s) download(name + '.svg', s, 'image/svg+xml');
      } }),
      status);

    var wrap = el('div', { className: 'rf-canvas-wrap' }, bar, view);

    wrap.render = function () {
      if (!window.mermaid) {
        stage.replaceChildren(el('pre', { className: 'rf-error', text: 'Mermaid did not load (are you offline?). Diagram source:\n\n' + text }));
        return Promise.resolve();
      }
      var id = 'rfm' + (++renderSeq);
      return Promise.resolve().then(function () { return window.mermaid.render(id, text); }).then(function (res) {
        stage.innerHTML = res.svg;
        var svg = svgEl();
        if (!svg) return;
        var vb = svg.viewBox && svg.viewBox.baseVal;
        t.w = (vb && vb.width) || parseFloat(svg.getAttribute('width')) || 800;
        t.h = (vb && vb.height) || parseFloat(svg.getAttribute('height')) || 600;
        svg.setAttribute('width', t.w);
        svg.setAttribute('height', t.h);
        svg.style.maxWidth = 'none';
        stage.querySelectorAll('g.node, g.cluster').forEach(function (g) {
          if (funcFor(g, map)) g.classList.add('rf-click');
        });
        fit();
      }).catch(function (err) {
        ['d' + id, id].forEach(function (x) { var n = document.getElementById(x); if (n) n.remove(); });
        stage.replaceChildren(el('pre', { className: 'rf-error', text: 'Mermaid error: ' + String((err && err.message) || err) }));
      });
    };
    return wrap;
  }

  function copy(text, status) {
    function done(msg) { status.textContent = msg; setTimeout(function () { status.textContent = ''; }, 1500); }
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(function () { done('Copied'); }, function () { done('Copy failed'); });
    } else {
      var ta = el('textarea', {}); ta.value = text; document.body.appendChild(ta); ta.select();
      try { document.execCommand('copy'); done('Copied'); } catch (e) { done('Copy failed'); }
      ta.remove();
    }
  }

  function download(name, text, type) {
    var url = URL.createObjectURL(new Blob([text], { type: type }));
    var a = el('a', { href: url, download: name });
    document.body.appendChild(a); a.click(); a.remove();
    setTimeout(function () { URL.revokeObjectURL(url); }, 1000);
  }

  // ---------- call tree ----------

  // Inline Markdown used by the call tree: `code` and *em*.
  function inline(parent, s) {
    s.split(/(`[^`]*`)/).forEach(function (part) {
      if (!part) return;
      if (part[0] === '`' && part[part.length - 1] === '`' && part.length > 1) {
        parent.appendChild(el('code', { text: part.slice(1, -1) }));
        return;
      }
      part.split(/(\*[^*\s][^*]*\*)/).forEach(function (p) {
        if (!p) return;
        if (p.length > 2 && p[0] === '*' && p[p.length - 1] === '*') parent.appendChild(el('em', { text: p.slice(1, -1) }));
        else parent.appendChild(document.createTextNode(p));
      });
    });
  }

  function callTree(text, ids) {
    var root = el('ul', { className: 'rf-tree' });
    var stack = [root];
    var lastLi = null;
    String(text).split('\n').forEach(function (line, i) {
      var m = line.match(/^( *)- (.*)$/);
      if (!m) return;
      var depth = m[1].length / 2;
      while (stack.length - 1 > depth) stack.pop();
      while (stack.length - 1 < depth && lastLi) {
        var ul = el('ul');
        lastLi.appendChild(ul);
        stack.push(ul);
      }
      var fid = ids && ids[i];
      var item = el('span', { className: 'rf-tree-item' });
      inline(item, m[2]);
      if (fid && funcs[fid]) {
        item.classList.add('rf-click');
        item.setAttribute('role', 'button');
        item.setAttribute('tabindex', '0');
        item.title = fid;
        item.addEventListener('click', function () { window.rfShow(fid); });
        item.addEventListener('keydown', function (e) { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); window.rfShow(fid); } });
      }
      lastLi = el('li', {}, item);
      stack[stack.length - 1].appendChild(lastLi);
    });
    return root;
  }

  // ---------- views ----------

  function main() {
    var m = document.getElementById('rf-main'); m.replaceChildren(); m.scrollTop = 0;
    info(null);
    var on = sideOpen();
    m.appendChild(el('button', { type: 'button', className: 'rf-btn rf-side-btn', 'aria-controls': 'rf-side', 'aria-expanded': String(on),
      'aria-label': on ? 'Hide menu' : 'Show menu', title: (on ? 'Hide' : 'Show') + ' menu ( [ )', text: on ? '«' : '☰', onclick: toggleSide }));
    return m;
  }

  // Both toggles re-render so views size to the new width.
  function toggleSide() { pref('rf-side', sideOpen() ? 'off' : 'on'); route(); }
  function toggleInfo() { pref('rf-info', infoOpen() ? 'off' : 'on'); route(); }

  function sideOpen() { return pref('rf-side') !== 'off'; }
  function applySide() { document.querySelector('.rf-app').classList.toggle('rf-side-off', !sideOpen()); }

  // info fills the right-hand details panel; null hides it (overview).
  function infoOpen() { return pref('rf-info') !== 'off'; }
  function info(content) {
    var p = document.getElementById('rf-info'), on = !!content && infoOpen();
    p.replaceChildren();
    if (content) p.appendChild(content);
    p.hidden = !on;
    document.querySelector('.rf-app').classList.toggle('rf-info-on', on);
  }

  function row(dl, label, value) {
    if (!value) return;
    dl.appendChild(el('dt', { text: label }));
    dl.appendChild(el('dd', {}, value));
  }

  // breakable lets long paths wrap after / . _ - instead of mid-word.
  function breakable(text) {
    var span = el('span');
    String(text).split(/(?<=[\/._-])/).forEach(function (part, i) {
      if (i) span.appendChild(document.createElement('wbr'));
      span.appendChild(document.createTextNode(part));
    });
    return span;
  }

  function copyBtn(text) {
    var st = el('span', { className: 'rf-muted rf-status', role: 'status' });
    return el('span', { className: 'rf-copy-wrap' },
      el('button', { type: 'button', className: 'rf-copy', title: 'Copy', 'aria-label': 'Copy ' + text, text: 'Copy', onclick: function () { copy(text, st); } }), st);
  }

  var TOUCH_KINDS = [['db', 'Database'], ['cache', 'Cache'], ['mq', 'Messaging'], ['rpc', 'Service calls'], ['http', 'HTTP calls'], ['storage', 'Storage']];

  // touches writes one row per kind of I/O; calls to RPCs served here link to them.
  function touches(dl, ts) {
    var by = {};
    ts.forEach(function (t) { (by[t.Kind] = by[t.Kind] || []).push(t); });
    var kinds = TOUCH_KINDS.filter(function (k) { return by[k[0]]; });
    Object.keys(by).sort().forEach(function (k) { if (!TOUCH_KINDS.some(function (x) { return x[0] === k; })) kinds.push([k, k]); });
    kinds.forEach(function (k) {
      row(dl, k[1], list(by[k[0]].map(function (t) {
        var c = el('code', {}, breakable(k[0] === 'rpc' ? t.Op : t.System + ': ' + t.Op));
        return k[0] === 'rpc' && rpcByPath[t.Op] ? el('a', { href: '#/ep/' + encodeURIComponent(rpcByPath[t.Op]) + '/' + TABS[0][0], title: 'Open ' + t.Op }, c) : c;
      })));
    });
  }

  function list(items, cls) {
    if (!items || !items.length) return null;
    var span = el('span', { className: 'rf-tags' });
    items.forEach(function (x) { span.appendChild(typeof x === 'string' ? el('code', { className: cls || '', text: x }) : x); });
    return span;
  }

  function showEndpoint(ep, tab) {
    var m = main();
    var f = funcs[ep.Func];
    var d = (D.Diagrams || {})[ep.ID] || {};
    var toggle = el('button', { type: 'button', className: 'rf-btn rf-info-btn', 'aria-controls': 'rf-info', 'aria-expanded': String(infoOpen()),
      text: 'Details', title: (infoOpen() ? 'Hide' : 'Show') + ' details ( ] )', onclick: toggleInfo });
    pageHead(m, trailOf(ep), el('h1', { className: 'rf-title' }, methodBadge(ep.Method), el('span', { className: 'rf-path', text: ep.Path }), toggle));
    var dl = el('dl', { className: 'rf-meta' });
    row(dl, 'Handler', el('span', { className: 'rf-val' }, el('code', {}, breakable(ep.Handler)), copyBtn(ep.Handler), f ? el('div', {}, vscodeLink(f.Pos)) : null));
    row(dl, 'Registered', el('span', { className: 'rf-val' }, vscodeLink(ep.Registered), ep.Router ? ' (' + ep.Router + ')' : '',
      ep.Registered ? copyBtn(ep.Registered.File + ':' + ep.Registered.Line) : null));
    if (ep.CRUD) row(dl, 'CRUD', ep.CRUD + (ep.Resource ? ' · ' + ep.Resource : ''));
    row(dl, 'About', ep.Doc);
    row(dl, 'Schedule', list(ep.Schedule));
    row(dl, 'Group', ep.Group);
    row(dl, 'Consumes', list((ep.Topics || []).map(topicLink)));
    row(dl, 'Publishes', list((ep.Publishes || []).map(topicLink)));
    row(dl, 'Middleware', list(ep.Middleware));
    touches(dl, ep.Touches || []);
    row(dl, 'Responses', list((ep.Responses || []).map(function (r) {
      return el('code', { className: statusClass(r.Status), text: r.Label });
    })));
    var panel = el('div', {}, el('div', { className: 'rf-info-head', text: 'Details' }), dl);
    info(panel);

    var tabs = el('nav', { className: 'rf-tabs', role: 'tablist' });
    TABS.forEach(function (tb) {
      tabs.appendChild(el('a', { href: '#/ep/' + encodeURIComponent(ep.ID) + '/' + tb[0], className: 'rf-tab' + (tb[0] === tab ? ' rf-tab-on' : ''),
        role: 'tab', 'aria-selected': String(tb[0] === tab), 'data-tab': tb[0], text: tb[1], title: tb[1] + ' ( ' + (TABS.indexOf(tb) + 1) + ' )' }));
    });
    m.appendChild(tabs);

    var panel = el('section', { className: 'rf-panel', role: 'tabpanel', 'data-tab': tab });
    m.appendChild(panel);
    var view = VIEWS.filter(function (v) { return v[0] === tab; })[0];
    if (view) {
      var fig = el('div', { className: 'rv-fig' + (view[2] ? ' rv-scroll' : '') });
      panel.appendChild(fig);
      var lg = el('div', { className: 'rf-legend' });
      lg.innerHTML = window.rfViews.legend(); // fixed markup from views.js, no data
      panel.appendChild(lg);
      window.rfViews.render(tab, fig, d.Sum, funcs, ep, function (fid) { window.rfShow(fid); });
    } else if (DIAGRAM_TABS[tab]) {
      var text = d[DIAGRAM_TABS[tab]];
      if (!text) { panel.appendChild(el('p', { className: 'rf-muted', text: 'No diagram for this tab: the handler was not resolved or has no steps. The Call tree tab may still show it.' })); return; }
      var c = canvas(text, ep.ID + '-' + tab);
      panel.appendChild(c);
      c.render();
    } else if (tab === 'tree') {
      panel.appendChild(el('p', { className: 'rf-muted', text: 'Click an item to see its function source.' }));
      panel.appendChild(callTree(d.Tree || '', d.TreeFuncs));
    } else {
      var st = el('span', { className: 'rf-muted rf-status' });
      panel.appendChild(el('div', { className: 'rf-toolbar' },
        el('button', { type: 'button', className: 'rf-btn', text: 'Copy', onclick: function () { copy(d.Markdown || '', st); } }),
        el('button', { type: 'button', className: 'rf-btn', text: 'Download .md', onclick: function () { download(ep.ID + '.md', d.Markdown || '', 'text/markdown'); } }),
        st));
      panel.appendChild(el('pre', { className: 'rf-md', text: d.Markdown || '' }));
    }
  }

  function topicLink(name) {
    if (!byTopic[name]) return el('code', { text: name });
    return el('a', { href: '#/topic/' + encodeURIComponent(name) }, el('code', { text: name }));
  }

  // serviceOf names who an entry belongs to: the gRPC service, the HTTP resource, or its kind.
  function serviceOf(e) {
    if (e.Kind === 'grpc' || e.Kind === 'connect') { var p = e.Path.split('/'); return p[1] ? p[1].slice(p[1].lastIndexOf('.') + 1) : e.Path; }
    if (e.Kind === 'consumer') return 'Consumers';
    if (e.Kind === 'job') return 'Jobs';
    return 'HTTP ' + (e.Resource || '(other)');
  }

  function epCard(e, note) {
    return el('a', { className: 'rf-tcard', href: '#/ep/' + encodeURIComponent(e.ID) + '/' + TABS[0][0], title: e.Path },
      methodBadge(e.Method), el('span', { className: 'rf-path', text: e.Kind === 'consumer' ? shortName(e) : e.Path.slice(e.Path.lastIndexOf('/') + 1) || e.Path }),
      note ? el('span', { className: 'rf-count', text: note }) : null);
  }

  function showTopic(t) {
    var m = main();
    pageHead(m, [['pubsub', SECTIONS.pubsub], [null, 'Topics']], el('h1', { className: 'rf-title' }, methodBadge('TOPIC'), el('span', { className: 'rf-path', text: t.Name })));

    var pubs = el('div', { className: 'rf-tcol' }, el('div', { className: 'rf-group-name', text: 'Publishers (' + t.Publishers.length + ')' }));
    if (!t.Publishers.length) pubs.appendChild(el('p', { className: 'rf-muted', text: 'None found in analysed flows.' }));
    var groups = {};
    t.Publishers.forEach(function (id) { var e = byId[id]; if (e) (groups[serviceOf(e)] = groups[serviceOf(e)] || []).push(e); });
    var names = Object.keys(groups).sort();
    names.forEach(function (g) {
      var d = el('details', { className: 'rf-tgroup' }, el('summary', {}, el('span', { className: 'rf-chev', 'aria-hidden': 'true' }), el('span', { className: 'rf-sec-t', text: g }), el('span', { className: 'rf-sec-n', text: String(groups[g].length) })));
      d.open = names.length <= 3;
      groups[g].forEach(function (e) { d.appendChild(epCard(e)); });
      pubs.appendChild(d);
    });

    var subs = el('div', { className: 'rf-tcol' }, el('div', { className: 'rf-group-name', text: 'Consumers (' + t.Consumers.length + ')' }));
    if (!t.Consumers.length) subs.appendChild(el('p', { className: 'rf-muted', text: 'None found in analysed flows.' }));
    t.Consumers.forEach(function (id) {
      var e = byId[id];
      if (e) subs.appendChild(epCard(e, (e.Topics || []).length > 1 ? 'reads ' + e.Topics.length + ' topics' : ''));
    });

    m.appendChild(el('div', { className: 'rf-tflow' }, pubs,
      el('div', { className: 'rf-tmid' }, el('span', { className: 'rf-tarrow', text: '→' }), el('code', { className: 'rf-tname', text: t.Name }), el('span', { className: 'rf-tarrow', text: '→' })),
      subs));
    if (t.Name === '?') m.appendChild(el('p', { className: 'rf-muted', text: 'These entries publish to a topic routeflow could not resolve.' }));
  }

  // eventTable lists each topic with who publishes to it and who reads it.
  function eventTable() {
    var tbl = el('table', { className: 'rf-table rf-events' });
    tbl.appendChild(el('thead', {}, el('tr', {}, el('th', { text: 'Topic' }), el('th', { text: 'Published by' }), el('th', { text: 'Consumed by' }))));
    var tb = el('tbody');
    function chips(ids, kind) {
      var td = el('td');
      var seen = {};
      ids.forEach(function (id) {
        var e = byId[id];
        if (!e) return;
        var name = kind === 'pub' ? serviceOf(e) : shortName(e);
        if (kind === 'pub' && e.Kind === 'consumer') name = shortName(e);
        if (seen[name]) { seen[name].n++; seen[name].c.textContent = name + ' ×' + seen[name].n; return; }
        var c = el('a', { className: 'rf-pill', href: '#/ep/' + encodeURIComponent(id) + '/' + TABS[0][0], title: e.Path, text: name });
        seen[name] = { n: 1, c: c };
        td.appendChild(c);
      });
      if (!ids.length) td.appendChild(el('span', { className: 'rf-muted', text: 'none found' }));
      return td;
    }
    topics.forEach(function (t) {
      tb.appendChild(el('tr', {}, el('td', {}, el('a', { href: '#/topic/' + encodeURIComponent(t.Name) }, el('code', { text: t.Name === '?' ? 'unresolved topic' : t.Name }))),
        chips(t.Publishers, 'pub'), chips(t.Consumers, 'sub')));
    });
    tbl.appendChild(tb);
    return tbl;
  }

  function showOverview() {
    var m = main();
    var ov = D.Overview || {};
    m.appendChild(el('h1', { className: 'rf-title' }, el('span', { text: out.Module || 'module' })));

    var cards = el('div', { className: 'rf-cards' });
    function card(key, label, n, note) {
      cards.appendChild(el('button', { type: 'button', className: 'rf-card', title: 'Show ' + label + ' in the menu', onclick: function () { openSection(key); } },
        el('div', { className: 'rf-card-l', text: label }), el('div', { className: 'rf-card-n', text: String(n) }), el('div', { className: 'rf-card-note', text: note })));
    }
    var crud = eps.filter(function (e) { return CRUD_KINDS[e.Kind]; });
    var subs = eps.filter(function (e) { return e.Kind === 'consumer'; });
    var jobs = eps.filter(function (e) { return e.Kind === 'job'; });
    var cli = jobs.filter(function (e) { return e.Router === 'cli'; }).length;
    card('crud', 'Endpoints', crud.length, (ov.CRUD || []).length + ' resources');
    if (subs.length || topics.length) card('pubsub', 'Consumers', subs.length, topics.length + ' topics');
    if (jobs.length) card('job', 'Jobs', jobs.length, (jobs.length - cli) + ' scheduled · ' + cli + ' commands');
    m.appendChild(cards);

    if ((out.Warnings || []).length) {
      var det = el('details', { className: 'rf-fold rf-warn-box' }, el('summary', { text: out.Warnings.length + ' analysis warnings: some handlers or routes could not be resolved' }));
      var ul = el('ul', { className: 'rf-warnings' });
      out.Warnings.forEach(function (w) { ul.appendChild(el('li', { text: w })); });
      det.appendChild(ul);
      m.appendChild(det);
    }

    if (topics.length) {
      m.appendChild(el('h2', { text: 'Event flow' }));
      m.appendChild(el('p', { className: 'rf-muted', text: 'Who publishes to each topic and who reads it. Publishers are grouped by service; ×N counts the RPCs or routes in that service.' }));
      m.appendChild(eventTable());
    }

    function fold(title, build) {
      var d = el('details', { className: 'rf-fold' }, el('summary', {}, el('span', { className: 'rf-chev', 'aria-hidden': 'true' }), el('span', { text: title })));
      var built = false;
      d.addEventListener('toggle', function () { if (d.open && !built) { built = true; build(d); } });
      m.appendChild(d);
    }

    if ((ov.CRUD || []).length) fold('CRUD matrix · ' + ov.CRUD.length + ' resources', function (d) {
      var q = el('input', { type: 'search', className: 'rf-filter', placeholder: 'Filter resources', 'aria-label': 'Filter resources' });
      var tbl = el('table', { className: 'rf-table' });
      tbl.appendChild(el('thead', {}, el('tr', {}, el('th', { text: 'Resource' }), el('th', { text: 'Create' }), el('th', { text: 'Read' }), el('th', { text: 'Update' }), el('th', { text: 'Delete' }))));
      var tb = el('tbody');
      ov.CRUD.forEach(function (r) {
        tb.appendChild(el('tr', { 'data-r': r.Resource.toLowerCase() }, el('td', {}, el('code', { text: r.Resource })),
          el('td', { text: r.Create ? String(r.Create) : '' }), el('td', { text: r.Read ? String(r.Read) : '' }),
          el('td', { text: r.Update ? String(r.Update) : '' }), el('td', { text: r.Delete ? String(r.Delete) : '' })));
      });
      tbl.appendChild(tb);
      q.addEventListener('input', function () {
        var v = q.value.trim().toLowerCase();
        tb.querySelectorAll('tr').forEach(function (tr) { tr.hidden = v && tr.getAttribute('data-r').indexOf(v) < 0; });
      });
      d.appendChild(q);
      d.appendChild(tbl);
    });

    if (ov.Components && ov.Components.trim().split('\n').length > 1) fold('Component graph', function (d) {
      d.appendChild(el('p', { className: 'rf-muted', text: 'Edge label = number of call sites.' }));
      var c = canvas(ov.Components, 'components');
      c.classList.add('rf-canvas-small');
      d.appendChild(c);
      c.render();
    });

    fold('All entries · ' + eps.length, function (d) {
      var et = el('table', { className: 'rf-table' });
      et.appendChild(el('thead', {}, el('tr', {}, el('th', { text: 'Kind' }), el('th', { text: 'Path' }), el('th', { text: 'Handler' }), el('th', { text: 'Touches' }))));
      var eb = el('tbody');
      eps.forEach(function (e) {
        eb.appendChild(el('tr', {}, el('td', {}, methodBadge(e.Method)),
          el('td', {}, el('a', { href: '#/ep/' + encodeURIComponent(e.ID) + '/' + TABS[0][0], text: e.Path })),
          el('td', {}, el('code', { text: e.Handler })),
          el('td', { text: (e.Touches || []).map(function (t) { return t.System + ': ' + t.Op; }).join(', ') })));
      });
      et.appendChild(eb);
      d.appendChild(et);
    });
  }

  // ---------- drawer ----------

  var GO_RE = /(\/\/[^\n]*|\/\*[\s\S]*?\*\/)|("(?:[^"\\\n]|\\.)*"|`[^`]*`|'(?:[^'\\\n]|\\.)*')|\b(break|case|chan|const|continue|default|defer|else|fallthrough|for|func|go|goto|if|import|interface|map|package|range|return|select|struct|switch|type|var|nil|true|false|iota)\b|\b(\d+(?:\.\d+)?)\b/g;

  // highlight returns one array of [class, text] tokens per source line.
  function highlight(src) {
    var lines = [[]];
    function push(cls, text) {
      text.split('\n').forEach(function (part, i) {
        if (i > 0) lines.push([]);
        if (part) lines[lines.length - 1].push([cls, part]);
      });
    }
    var last = 0, m;
    GO_RE.lastIndex = 0;
    while ((m = GO_RE.exec(src))) {
      if (m.index > last) push('', src.slice(last, m.index));
      push(m[1] ? 'rf-c' : m[2] ? 'rf-s' : m[3] ? 'rf-k' : 'rf-n', m[0]);
      last = GO_RE.lastIndex;
    }
    if (last < src.length) push('', src.slice(last));
    return lines;
  }

  function sinksOf(steps, acc) {
    (steps || []).forEach(function (s) {
      if (s.Call && s.Call.Sink) acc.push(s.Call.Sink);
      sinksOf(s.Then, acc); sinksOf(s.Else, acc); sinksOf(s.Body, acc);
      (s.Cases || []).forEach(function (c) { sinksOf(c.Body, acc); });
    });
    return acc;
  }

  function closeDrawer() { document.getElementById('rf-drawer').hidden = true; }

  // fid is a FuncID or a click-line alias ("f12").
  window.rfShow = function (fid) {
    if (!funcs[fid] && D.Aliases && D.Aliases[fid]) fid = D.Aliases[fid];
    var f = funcs[fid];
    var drawer = document.getElementById('rf-drawer');
    var body = document.getElementById('rf-drawer-body');
    var loc = document.getElementById('rf-drawer-loc');
    body.replaceChildren();
    document.getElementById('rf-drawer-title').textContent = f ? (f.Component || f.Pkg) + ' · ' + f.Name : String(fid);
    loc.textContent = '';
    loc.removeAttribute('href');
    if (!f) {
      body.appendChild(el('p', { className: 'rf-muted', text: 'Function not found in the output.' }));
      drawer.hidden = false;
      return;
    }
    var l = vscodeLink(f.Pos);
    if (l) { loc.textContent = l.textContent; if (l.href) loc.href = l.href; }
    if (f.Layer) body.appendChild(el('p', {}, el('span', { className: 'rf-layer rf-layer-' + f.Layer, text: f.Layer }), ' ', el('code', { className: 'rf-fid', text: f.ID })));

    var sql = sinksOf(f.Body, []).filter(function (s) { return s.Detail; });
    if (sql.length) {
      body.appendChild(el('h3', { text: 'SQL' }));
      sql.forEach(function (s) {
        body.appendChild(el('div', { className: 'rf-sql' }, el('div', { className: 'rf-muted', text: s.System + ': ' + s.Op }), el('pre', { text: s.Detail })));
      });
    }

    body.appendChild(el('h3', { text: 'Source' }));
    if (!f.Source) {
      body.appendChild(el('p', { className: 'rf-muted', text: 'Source not embedded (built with -no-source, or file not readable).' }));
    } else {
      var pre = el('pre', { className: 'rf-src' });
      highlight(f.Source).forEach(function (toks, i) {
        var line = el('div', { className: 'rf-line' }, el('span', { className: 'rf-ln', text: String(f.Pos.Line + i) }));
        var code = el('span', { className: 'rf-code' });
        toks.forEach(function (t) { code.appendChild(t[0] ? el('span', { className: t[0], text: t[1] }) : document.createTextNode(t[1])); });
        line.appendChild(code);
        pre.appendChild(line);
      });
      body.appendChild(pre);
    }
    drawer.hidden = false;
    body.scrollTop = 0;
  };

  // ---------- routing ----------

  function route() {
    var m = location.hash.match(/^#\/ep\/([^/]+)(?:\/([a-z]+))?\/?$/);
    var ep = m && byId[decodeURIComponent(m[1])];
    var tab = m && m[2];
    if (!tab || !TABS.some(function (t) { return t[0] === tab; })) tab = TABS[0][0];
    var tm = location.hash.match(/^#\/topic\/([^/]+)\/?$/);
    var topic = tm && byTopic[decodeURIComponent(tm[1])];
    applySide();
    if (ep) showEndpoint(ep, tab);
    else if (topic) showTopic(topic);
    else showOverview();
    var title = document.querySelector('#rf-main > .rf-title'), btn = document.querySelector('#rf-main > .rf-side-btn');
    if (title && btn) title.insertBefore(btn, title.firstChild); // toggle sits in the title row
    markActive();
  }

  document.getElementById('rf-module').textContent = out.Module || '';
  document.getElementById('rf-search').addEventListener('input', function (e) {
    state.q = e.target.value.trim().toLowerCase();
    renderList();
  });
  document.getElementById('rf-drawer-close').addEventListener('click', closeDrawer);
  document.addEventListener('keydown', function (e) {
    if (e.key === 'Escape') { closeDrawer(); return; }
    var t = e.target, typing = t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.tagName === 'SELECT' || t.isContentEditable);
    if (typing || e.metaKey || e.ctrlKey || e.altKey) return;
    if (e.key === '/') { e.preventDefault(); if (!sideOpen()) toggleSide(); document.getElementById('rf-search').focus(); }
    else if (e.key === '[') toggleSide();
    else if (e.key === ']' && document.querySelector('.rf-info-btn')) toggleInfo();
    else if (/^[1-9]$/.test(e.key)) {
      var tab = document.querySelectorAll('.rf-tab')[+e.key - 1];
      if (tab) location.hash = tab.getAttribute('href');
    }
  });
  window.addEventListener('hashchange', route);
  var themes = document.getElementById('rf-theme');
  function setTheme(id) {
    document.documentElement.dataset.th = id;
    try { localStorage.setItem('rf-theme', id); } catch (e) {}
    themes.value = id;
    if (window.rfMermaidInit) window.rfMermaidInit();
  }
  THEMES.forEach(function (t) { themes.appendChild(el('option', { value: t[0], text: t[1] })); });
  themes.addEventListener('change', function () { setTheme(themes.value); route(); });
  setTheme(document.documentElement.dataset.th || 'midnight');
  buildChips();
  renderList();
  route();
})();
