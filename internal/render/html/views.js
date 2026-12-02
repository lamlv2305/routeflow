// routeflow summary views: canvas, service map, trace, sequence, lanes.
// Input is one endpoint's summary tree (Diagrams[id].Sum) plus Output.Funcs.
// All text from the data goes through esc() before it joins an HTML/SVG string.
(function () {
  'use strict';
  var esc = function (s) { return String(s).replace(/[&<>"']/g, function (c) { return {'&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'}[c]; }); };
  var LAYERS = [['handler', 'H', 'handler'], ['service', 'S', 'service'], ['repository', 'R', 'repository'], ['adapter', 'A', 'adapter'], ['domain', 'F', 'other code']];
  var ctx = document.createElement('canvas').getContext('2d');
  var tw = function (s, f) { if (!ctx) return s.length * 7.6; ctx.font = f; return ctx.measureText(s).width; };
  var MONO = '600 12.5px "JetBrains Mono", ui-monospace, monospace', MONOS = '500 12px "JetBrains Mono", ui-monospace, monospace', UI = '11.5px Inter, system-ui, sans-serif';
  var cv = function (l) { return 'var(--c-' + l + ')'; };
  var tint = function (l, p) { return 'color-mix(in srgb,var(--c-' + l + ') ' + p + '%,var(--panel))'; };
  var CYL = '<svg class="rv-cyl" width="11" height="13" viewBox="0 0 12 14"><ellipse cx="6" cy="3" rx="5" ry="2.2" style="fill:none;stroke:var(--c-io)"/><path d="M1 3v8c0 1.2 2.2 2.2 5 2.2s5-1 5-2.2V3" style="fill:none;stroke:var(--c-io)"/></svg>';
  var icon = function (l) { return l === 'io' ? CYL : '<i class="rv-ic" style="--lc:' + cv(l) + '">' + ((LAYERS.find(function (x) { return x[0] === l; }) || [, 'F'])[1]) + '</i>'; };
  var chipHTML = function (cs) { return (cs || []).map(function (c) { return '<span class="rv-chip">' + esc(c) + '</span>'; }).join(''); };

  // graph turns a summary tree into nodes and edges. Node ids are n1, n2, ... in tree order.
  function graph(sum, funcs, ep) {
    var nodes = [], edges = [], seq = 0;
    nodes.push({id: 'client', kind: 'client', label: ep.Method + ' ' + ep.Path});
    var walk = function (s, parent) {
      var f = funcs[s.f] || {Name: String(s.f)}, id = 'n' + (++seq);
      var name = String(f.Name || s.f), comp = f.Component || f.Pkg || '';
      var layer = LAYERS.some(function (l) { return l[0] === f.Layer; }) ? f.Layer : 'domain';
      nodes.push({id: id, kind: 'func', fid: s.f, method: name.slice(name.lastIndexOf('.') + 1), comp: comp, layer: layer, pos: f.Pos});
      if (parent) {
        var cs = []; if (s.via) cs.push('rpc'); if (s.n > 1) cs.push('×' + s.n); if (s.a) cs.push('impl'); if (s.c) cs.push('if');
        edges.push({s: parent, t: id, chips: cs, dashed: !!s.c || !!s.via});
      }
      (s.s || []).forEach(function (k) {
        var sid = 'n' + (++seq);
        nodes.push({id: sid, kind: 'sink', layer: 'io', sys: k.sys, op: k.op + (k.n > 1 ? ' ×' + k.n : ''), topic: k.topic});
        edges.push({s: id, t: sid, io: true, chips: []});
      });
      (s.k || []).forEach(function (c) { walk(c, id); });
      return id;
    };
    var top = walk(sum, null);
    edges.unshift({s: 'client', t: top, chips: []});
    var rs = ep.Responses || [];
    if (rs.length) {
      nodes.push({id: 'resp', kind: 'resp', resps: rs});
      edges.push({s: top, t: 'resp', dashed: true, chips: []});
    }
    return {nodes: nodes, edges: edges};
  }
  var label = function (n) { return n.kind === 'sink' ? n.sys + ': ' + n.op + (n.topic ? ' → ' + n.topic : '') : n.kind === 'func' ? n.method : n.label || ''; };

  // tree rebuilds parent/child structure from the graph for the row-based views.
  function tree(g) {
    var by = {}, out = {};
    g.nodes.forEach(function (n) { by[n.id] = n; });
    g.edges.forEach(function (e) { (out[e.s] = out[e.s] || []).push(e); });
    var mk = function (id, e, d) {
      var t = {n: by[id], e: e, d: d, kids: [], sinks: []};
      (out[id] || []).forEach(function (x) {
        if (x.io) t.sinks.push({n: by[x.t], e: x, d: d + 1, kids: [], sinks: []});
        else if (by[x.t].kind !== 'resp') t.kids.push(mk(x.t, x, d + 1));
      });
      return t;
    };
    return {root: mk(out.client[0].t, out.client[0], 0), resp: by.resp};
  }

  function neighbours(g, id) {
    var keep = {}; keep[id] = 1;
    [['s', 't'], ['t', 's']].forEach(function (ab) {
      var st = [id], seen = {}; seen[id] = 1;
      while (st.length) { var x = st.pop(); g.edges.forEach(function (e) { if (e[ab[0]] === x && !seen[e[ab[1]]]) { seen[e[ab[1]]] = 1; keep[e[ab[1]]] = 1; st.push(e[ab[1]]); } }); }
    });
    return keep;
  }
  function rpath(p) {
    var d = 'M' + p[0].x + ',' + p[0].y;
    for (var i = 1; i < p.length; i++) {
      var a = p[i - 1], b = p[i], c = p[i + 1];
      if (!c) { d += ' L' + b.x + ',' + b.y; break; }
      var r = Math.min(10, Math.hypot(b.x - a.x, b.y - a.y) / 2, Math.hypot(c.x - b.x, c.y - b.y) / 2);
      var ux = Math.sign(b.x - a.x), uy = Math.sign(b.y - a.y), vx = Math.sign(c.x - b.x), vy = Math.sign(c.y - b.y);
      d += ' L' + (b.x - ux * r) + ',' + (b.y - uy * r) + ' Q' + b.x + ',' + b.y + ' ' + (b.x + vx * r) + ',' + (b.y + vy * r);
    }
    return d;
  }
  var secPts = function (s) { return [s.startPoint].concat(s.bendPoints || [], [s.endPoint]); };
  var DEFS = function (id) { return '<defs><marker id="' + id + '" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0,1 L9,5 L0,9z" style="fill:var(--edge)"/></marker><marker id="' + id + 'h" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0,1 L9,5 L0,9z" style="fill:var(--accent)"/></marker></defs>'; };
  var edgeStyle = function (e) { return e.io ? 'stroke:color-mix(in srgb,var(--c-io) 55%,transparent);stroke-dasharray:2 4;stroke-width:1.5' : 'stroke:var(--edge);stroke-width:1.5' + (e.dashed ? ';stroke-dasharray:6 4' : ''); };
  var respHTML = function (rs) { return rs.map(function (r) { return '<span class="rv-chip" style="color:' + (r.IsErr ? 'var(--bad)' : 'var(--ok)') + '">' + esc(r.Label) + '</span>'; }).join(''); };
  // topicTitle gives a topic sink its tooltip (canvas title attrs otherwise hold the source position).
  var topicTitle = function (n) { return n.topic ? ' title="Open topic ' + esc(n.topic) + ': publishers and consumers"' : ''; };
  function nodeHTML(n) {
    if (n.kind === 'func') return '<span class="rv-pt l"></span>' + icon(n.layer) + '<div><b>' + esc(n.method) + '</b><small>' + esc(n.comp) + '</small></div><span class="rv-pt r"></span>';
    if (n.kind === 'sink') return CYL + '<span>' + esc(label(n)) + '</span>';
    if (n.kind === 'resp') return respHTML(n.resps);
    return esc(n.label);
  }
  var nodeSize = function (n) {
    if (n.kind === 'func') return {w: Math.max(tw(n.method, MONO), tw(n.comp, UI)) + 62, h: 50};
    if (n.kind === 'sink') return {w: tw(label(n), MONOS) + 48, h: 32};
    if (n.kind === 'resp') return {w: n.resps.reduce(function (a, r) { return a + tw(r.Label, MONOS) + 18; }, 20), h: 32};
    return {w: tw(n.label, MONOS) + 34, h: 34};
  };

  // pannable, zoomable world with fit/zoom buttons and an optional minimap.
  function panzoom(box, world, gw, gh, mini) {
    box.replaceChildren();
    var vp = document.createElement('div'); vp.className = 'rv-vp'; vp.appendChild(world); box.appendChild(vp);
    var zb = document.createElement('div'); zb.className = 'rv-zb';
    zb.innerHTML = '<button type="button" aria-label="Zoom in">+</button><button type="button" aria-label="Zoom out">−</button><button type="button" aria-label="Fit" class="rv-fit">fit</button>';
    box.appendChild(zb);
    var mm = null;
    if (mini) { mm = document.createElement('div'); mm.className = 'rv-mm'; mm.innerHTML = mini; box.appendChild(mm); }
    var k = 1, x = 0, y = 0;
    var set = function () {
      world.style.transform = 'translate(' + x + 'px,' + y + 'px) scale(' + k + ')';
      vp.style.backgroundSize = 18 * k + 'px ' + 18 * k + 'px'; vp.style.backgroundPosition = x + 'px ' + y + 'px';
      if (mm) { var s = Math.min(170 / gw, 100 / gh), r = mm.querySelector('.view'); r.setAttribute('x', -x / k * s); r.setAttribute('y', -y / k * s); r.setAttribute('width', vp.clientWidth / k * s); r.setAttribute('height', vp.clientHeight / k * s); }
    };
    // Opening view stays at 100% or more so text is readable; the Fit button shows the whole graph.
    var fit = function (minK) { var W = vp.clientWidth || 800, H = vp.clientHeight || 500; k = Math.max(typeof minK === 'number' ? minK : .2, Math.min(1.05, (W - 60) / gw, (H - 60) / gh)); x = gw * k < W ? (W - gw * k) / 2 : 28; y = gh * k < H ? (H - gh * k) / 2 : 20; set(); };
    var zoom = function (f, px, py) { if (px === undefined) { px = vp.clientWidth / 2; py = vp.clientHeight / 2; } var nk = Math.min(2.5, Math.max(.2, k * f)); x = px - (px - x) * nk / k; y = py - (py - y) * nk / k; k = nk; set(); };
    var bs = zb.querySelectorAll('button');
    bs[0].onclick = function () { zoom(1.25); }; bs[1].onclick = function () { zoom(.8); }; bs[2].onclick = function () { fit(); };
    vp.addEventListener('wheel', function (ev) { ev.preventDefault(); var r = vp.getBoundingClientRect(); zoom(Math.exp(-ev.deltaY * .0015), ev.clientX - r.left, ev.clientY - r.top); }, {passive: false});
    var drag = null;
    vp.onpointerdown = function (ev) { if (ev.button !== 0) return; ev.preventDefault(); drag = {sx: ev.clientX - x, sy: ev.clientY - y, moved: false}; if (vp.setPointerCapture) vp.setPointerCapture(ev.pointerId); };
    vp.onpointermove = function (ev) { if (!drag) return; if (Math.abs(ev.clientX - drag.sx - x) + Math.abs(ev.clientY - drag.sy - y) > 5) { drag.moved = true; vp.classList.add('drag'); } if (drag.moved) { x = ev.clientX - drag.sx; y = ev.clientY - drag.sy; set(); } };
    vp.onpointerup = function (ev) { vp.classList.remove('drag'); var m = drag && drag.moved; drag = null; var el = !m && document.elementFromPoint(ev.clientX, ev.clientY); el = el && el.closest('[data-id]'); if (el) vp.dispatchEvent(new CustomEvent('pick', {detail: el.classList.contains('rv-on') ? null : el})); };
    fit(1);
    return vp;
  }
  // tracer highlights the picked node's callers and callees, and opens its source.
  function tracer(vp, world, g, onPick) {
    var by = {}; g.nodes.forEach(function (n) { by[n.id] = n; });
    vp.addEventListener('pick', function (ev) {
      var el = ev.detail, keep = el ? neighbours(g, el.dataset.id) : null;
      world.querySelectorAll('[data-id]').forEach(function (c) { c.classList.toggle('rv-dim', !!keep && !keep[c.dataset.id]); c.classList.toggle('rv-on', !!el && c === el); });
      world.querySelectorAll('[data-s]').forEach(function (p) {
        var on = !!keep && keep[p.dataset.s] && keep[p.dataset.t];
        p.classList.toggle('rv-dim', !!keep && !on);
        if (p.tagName === 'path' && !p.dataset.io) { p.style.stroke = on ? 'var(--accent)' : ''; p.setAttribute('marker-end', 'url(#' + p.dataset.m + (on ? 'h' : '') + ')'); }
      });
      if (el && by[el.dataset.id].fid) onPick(by[el.dataset.id].fid);
      if (el && by[el.dataset.id].topic) location.hash = '#/topic/' + encodeURIComponent(by[el.dataset.id].topic); // publishers and consumers
    });
  }
  function needELK(box) {
    if (window.ELK) return false;
    box.innerHTML = '<p class="rv-err">This view needs elkjs from cdn.jsdelivr.net, which did not load. Use the Trace, Sequence or Lanes tab offline.</p>';
    return true;
  }
  var uid = 0;

  function canvasView(box, g, onPick) {
    if (needELK(box)) return;
    var m = 'rva' + (++uid);
    return new window.ELK().layout({id: 'r', layoutOptions: {'elk.algorithm': 'layered', 'elk.direction': 'RIGHT', 'elk.edgeRouting': 'ORTHOGONAL', 'elk.layered.spacing.nodeNodeBetweenLayers': '64', 'elk.spacing.nodeNode': '26', 'elk.layered.nodePlacement.strategy': 'BRANDES_KOEPF', 'elk.edgeLabels.inline': 'true'},
      children: g.nodes.map(function (n) { var s = nodeSize(n); return {id: n.id, width: s.w, height: s.h}; }),
      edges: g.edges.map(function (e, i) { return {id: 'e' + i, sources: [e.s], targets: [e.t], labels: e.chips.length ? [{text: e.chips.join(' '), width: e.chips.reduce(function (a, s) { return a + tw(s, '500 10.5px "JetBrains Mono"') + 15; }, 0), height: 18}] : []}; })
    }).then(function (L) {
      var world = document.createElement('div'); world.className = 'rv-world';
      var svg = '<svg width="' + L.width + '" height="' + L.height + '">' + DEFS(m);
      L.edges.forEach(function (e, i) { var ge = g.edges[i]; svg += '<path data-s="' + ge.s + '" data-t="' + ge.t + '" data-m="' + m + '" ' + (ge.io ? 'data-io="1"' : '') + ' d="' + rpath(secPts(e.sections[0])) + '" style="fill:none;' + edgeStyle(ge) + '" ' + (ge.io ? '' : 'marker-end="url(#' + m + ')"') + '/>'; });
      var html = '';
      L.edges.forEach(function (e, i) { (e.labels || []).forEach(function (lb) { html += '<div class="rv-elab" data-s="' + g.edges[i].s + '" data-t="' + g.edges[i].t + '" style="left:' + (lb.x + lb.width / 2) + 'px;top:' + (lb.y + lb.height / 2) + 'px">' + chipHTML(g.edges[i].chips) + '</div>'; }); });
      var s = Math.min(170 / L.width, 100 / L.height), mini = '<svg width="170" height="100">';
      L.children.forEach(function (c) {
        var n = g.nodes.find(function (x) { return x.id === c.id; }), lc = n.kind === 'client' || n.kind === 'resp' ? 'var(--accent)' : cv(n.layer);
        html += '<div class="rv-nd ' + n.kind + (n.topic ? ' rv-click' : '') + '" data-id="' + n.id + '"' + topicTitle(n) + ' style="left:' + c.x + 'px;top:' + c.y + 'px;width:' + c.width + 'px;height:' + c.height + 'px;--lc:' + lc + '"' + (n.pos ? ' title="' + esc(n.pos.File + ':' + n.pos.Line) + '"' : '') + '>' + nodeHTML(n) + '</div>';
        mini += '<rect x="' + c.x * s + '" y="' + c.y * s + '" width="' + Math.max(2, c.width * s) + '" height="' + Math.max(2, c.height * s) + '" rx="1.5" style="fill:' + (n.kind === 'client' || n.kind === 'resp' ? 'var(--muted)' : cv(n.layer)) + ';opacity:.8"/>';
      });
      mini += '<rect class="view" style="fill:color-mix(in srgb,var(--accent) 10%,transparent);stroke:var(--accent);stroke-width:1" rx="2"/></svg>';
      world.innerHTML = svg + '</svg>' + html;
      tracer(panzoom(box, world, L.width, L.height, mini), world, g, onPick);
    });
  }

  function mapView(box, g, onPick) {
    if (needELK(box)) return;
    var m = 'rvb' + (++uid), groups = [], gi = {}, root = [];
    g.nodes.forEach(function (n) {
      if (n.kind === 'client' || n.kind === 'resp') { root.push(n); return; }
      var key = n.kind === 'sink' ? 'io:' + n.sys : 'c:' + (n.comp || n.method);
      if (!(key in gi)) { gi[key] = groups.length; groups.push({io: n.kind === 'sink', name: n.kind === 'sink' ? n.sys : n.comp || n.method, l: n.layer, nodes: []}); }
      groups[gi[key]].nodes.push(n);
    });
    var inW = function (n) { return n.kind === 'sink' ? tw(n.op + (n.topic ? ' → ' + n.topic : ''), MONOS) + 44 : tw(n.method, MONO) + 30; };
    return new window.ELK().layout({id: 'r', layoutOptions: {'elk.algorithm': 'layered', 'elk.direction': 'RIGHT', 'elk.hierarchyHandling': 'INCLUDE_CHILDREN', 'elk.edgeRouting': 'ORTHOGONAL', 'elk.layered.spacing.nodeNodeBetweenLayers': '50', 'elk.spacing.nodeNode': '22'},
      children: root.map(function (n) { return {id: n.id, width: nodeSize(n).w, height: 32}; }).concat(groups.map(function (gr, i) {
        return {id: 'g' + i, layoutOptions: {'elk.padding': '[top=38,left=12,bottom=12,right=12]', 'elk.spacing.nodeNode': '10', 'elk.nodeSize.constraints': 'MINIMUM_SIZE', 'elk.nodeSize.minimum': '(' + (tw(gr.name, '600 12px "JetBrains Mono"') + 110) + ',40)'},
          children: gr.nodes.map(function (n) { return {id: n.id, width: inW(n), height: 30}; })};
      })),
      edges: g.edges.map(function (e, i) { return {id: 'e' + i, sources: [e.s], targets: [e.t]}; })
    }).then(function (L) {
      var world = document.createElement('div'); world.className = 'rv-world';
      var by = {}; g.nodes.forEach(function (n) { by[n.id] = n; });
      var html = '', svg = '<svg width="' + L.width + '" height="' + L.height + '" style="pointer-events:none">' + DEFS(m), grpOf = {};
      L.children.forEach(function (c) {
        if (!c.children) { html += '<div class="rv-nd ' + by[c.id].kind + '" data-id="' + c.id + '" style="left:' + c.x + 'px;top:' + c.y + 'px;width:' + c.width + 'px;height:' + c.height + 'px;--lc:var(--accent)">' + nodeHTML(by[c.id]) + '</div>'; return; }
        var gr = groups[+c.id.slice(1)], lc = gr.io ? 'var(--c-io)' : cv(gr.l);
        html += '<div class="rv-grp" style="left:' + c.x + 'px;top:' + c.y + 'px;width:' + c.width + 'px;height:' + c.height + 'px;--lc:' + lc + '"><div class="rv-gh">' + (gr.io ? CYL : icon(gr.l)) + '<span>' + esc(gr.name) + '</span><em>' + (gr.io ? 'data store' : esc((LAYERS.find(function (x) { return x[0] === gr.l; }) || [])[2] || '')) + '</em></div></div>';
        c.children.forEach(function (k) {
          grpOf[k.id] = c; var n = by[k.id];
          html += '<div class="rv-nd rv-in' + (n.topic ? ' rv-click' : '') + '" data-id="' + n.id + '"' + topicTitle(n) + ' style="left:' + (c.x + k.x) + 'px;top:' + (c.y + k.y) + 'px;width:' + k.width + 'px;--lc:' + lc + ';' + (gr.io ? 'border-radius:999px;' : '') + '"' + (n.pos ? ' title="' + esc(n.pos.File + ':' + n.pos.Line) + '"' : '') + '>' + (gr.io ? CYL + esc(n.op + (n.topic ? ' → ' + n.topic : '')) : esc(n.method)) + '</div>';
        });
      });
      // Edges inside one group come back relative to that group.
      L.edges.concat.apply(L.edges, L.children.map(function (c) { return c.edges || []; })).forEach(function (e) {
        if (!e.sections) return;
        var ge = g.edges[+e.id.slice(1)], gr = grpOf[e.sources[0]], off = gr && gr === grpOf[e.targets[0]] ? gr : null;
        var pts = secPts(e.sections[0]).map(function (p) { return off ? {x: p.x + off.x, y: p.y + off.y} : p; });
        svg += '<path data-s="' + ge.s + '" data-t="' + ge.t + '" data-m="' + m + '" ' + (ge.io ? 'data-io="1"' : '') + ' d="' + rpath(pts) + '" style="fill:none;' + edgeStyle(ge) + '" ' + (ge.io ? '' : 'marker-end="url(#' + m + ')"') + '/>';
      });
      world.innerHTML = html + svg + '</svg>';
      tracer(panzoom(box, world, L.width, L.height), world, g, onPick);
    });
  }

  function rowsOf(T) {
    var out = [];
    var walk = function (t) { var r = {t: t, io: false, start: out.length}; out.push(r); t.sinks.forEach(function (s) { out.push({t: s, io: true, start: out.length, end: out.length + 1}); }); t.kids.forEach(walk); r.end = out.length; };
    walk(T.root);
    return out;
  }
  function traceView(box, g, onPick) {
    // Bars show call order and nesting, not time: the ruler has gridlines but no numbers.
    var T = tree(g), rows = rowsOf(T), N = rows.length, step = Math.max(1, Math.ceil(N / 8)), ticks = '';
    for (var i = step; i < N; i += step) ticks += '<div class="rv-tick" style="left:' + i / N * 100 + '%"></div>';
    var h = '<div class="rv-wf"><div class="rv-r rv-hd"><div class="rv-nm">Call · ' + N + ' steps</div><div class="rv-tl">' + ticks + '<span class="rv-axis">call order →  (not timing)</span></div></div>';
    rows.forEach(function (r) {
      var n = r.t.n, guides = new Array(r.t.d + 1).join('<span class="rv-g"></span>');
      var name = r.io ? CYL + '<b style="font-weight:500">' + esc(n.op) + '</b><small>' + esc(n.sys) + '</small>' : icon(n.layer) + '<b>' + esc(n.method) + '</b><small>' + esc(n.comp) + '</small>';
      var left = r.start / N * 100, w = (r.end - r.start) / N * 100;
      var bar = r.io ? '<div class="rv-bar io" style="left:' + left + '%;width:' + w + '%"></div><div class="rv-bl" style="left:calc(' + (left + w) + '% + 6px)">' + esc(label(n)) + '</div>'
        : '<div class="rv-bar" style="left:' + left + '%;width:' + w + '%;background:' + tint(n.layer, 42) + ';box-shadow:inset 0 0 0 1px color-mix(in srgb,' + cv(n.layer) + ' 70%,transparent)">' + chipHTML(r.t.e.chips) + '</div>';
      h += '<div class="rv-r' + (n.fid ? ' rv-click' : '') + '"' + (n.fid ? ' data-n="' + n.id + '"' : '') + '><div class="rv-nm">' + guides + name + '</div><div class="rv-tl">' + bar + '</div></div>';
    });
    if (T.resp) h += '<div class="rv-r"><div class="rv-nm"><b style="color:var(--muted);font-weight:500">response</b></div><div class="rv-tl"><div class="rv-bl" style="left:6px">' + respHTML(T.resp.resps) + '</div></div></div>';
    box.innerHTML = h + '</div>';
    clickRows(box, g, onPick);
  }
  function clickRows(box, g, onPick) {
    var by = {}; g.nodes.forEach(function (n) { by[n.id] = n; });
    box.querySelectorAll('[data-n]').forEach(function (el) { el.addEventListener('click', function () { onPick(by[el.dataset.n].fid); }); });
  }

  function seqView(box, g, onPick) {
    var T = tree(g), parts = ['Client'], kind = {Client: 'client'}, msgs = [], acts = [];
    var part = function (t) { var n = t.n, p = n.kind === 'sink' ? n.sys : n.comp || n.method; if (parts.indexOf(p) < 0) { parts.push(p); kind[p] = n.layer; } return p; };
    var walk = function (t, from, depth) {
      var me = part(t), r = msgs.length;
      msgs.push({from: from, to: me, label: t.n.method, chips: t.e.chips, n: t.n});
      t.sinks.forEach(function (s) { msgs.push({from: me, to: part(s), label: s.n.op, io: true}); });
      t.kids.forEach(function (k) { walk(k, me, depth + 1); });
      acts.push({p: me, r0: r, r1: msgs.length, depth: depth});
    };
    walk(T.root, 'Client', 0);
    msgs.push({from: part(T.root), to: 'Client', label: T.resp ? T.resp.resps.map(function (r) { return r.Label; }).join(' · ') : 'response', ret: true});
    var CW = 200, X0 = 110, RH = 36, Y0 = 78, W = X0 + (parts.length - 1) * CW + 140, H = Y0 + msgs.length * RH + 30;
    var px = function (p) { return X0 + parts.indexOf(p) * CW; };
    var s = '<svg width="' + W + '" height="' + H + '" style="display:block">' + DEFS('rvs' + (++uid));
    var mk = 'rvs' + uid;
    parts.forEach(function (p) {
      var x = px(p), l = kind[p], w = Math.min(CW - 16, tw(p, '600 12px "JetBrains Mono"') + 44), cl = l === 'client';
      s += '<line x1="' + x + '" y1="52" x2="' + x + '" y2="' + (H - 10) + '" style="stroke:var(--line);stroke-dasharray:4 4"/>';
      s += '<rect x="' + (x - w / 2) + '" y="16" width="' + w + '" height="34" rx="9" style="fill:' + (cl ? 'var(--text)' : tint(l, 14)) + ';stroke:' + (cl ? 'var(--text)' : 'color-mix(in srgb,' + cv(l) + ' 55%,transparent)') + '"/>';
      s += '<text x="' + x + '" y="37" text-anchor="middle" style="fill:' + (cl ? 'var(--bg)' : 'var(--text)') + ';font:600 12px \'JetBrains Mono\',monospace">' + esc(p.length > 24 ? p.slice(0, 23) + '…' : p) + '</text>';
    });
    var depthAt = {};
    acts.sort(function (a, b) { return a.depth - b.depth; }).forEach(function (a) {
      var off = (depthAt[a.p] = (depthAt[a.p] || 0) + 1) - 1, x = px(a.p) - 5 + Math.min(off, 3) * 4, l = kind[a.p];
      s += '<rect x="' + x + '" y="' + (Y0 + a.r0 * RH - 4) + '" width="10" height="' + (a.r1 - a.r0) * RH + '" rx="3" style="fill:' + tint(l, 35) + ';stroke:color-mix(in srgb,' + cv(l) + ' 70%,transparent)"/>';
    });
    msgs.forEach(function (m, i) {
      var y = Y0 + i * RH, x1 = px(m.from), x2 = px(m.to), stroke = m.io ? 'color-mix(in srgb,var(--c-io) 70%,transparent)' : m.ret ? 'var(--muted)' : 'var(--edge)';
      var lab = esc(m.label) + (m.chips || []).map(function (c) { return '  ' + esc(c); }).join('');
      var a = m.n && m.n.fid ? '<g class="rv-click" data-n="' + m.n.id + '">' : '<g>';
      if (x1 === x2) {
        s += a + '<path d="M' + (x1 + 6) + ',' + y + ' h40 v16 h-34" style="fill:none;stroke:' + stroke + ';stroke-width:1.4" marker-end="url(#' + mk + ')"/><text x="' + (x1 + 54) + '" y="' + (y + 12) + '" style="fill:var(--text);font:500 12px \'JetBrains Mono\',monospace">' + lab + '</text></g>';
      } else {
        var dir = Math.sign(x2 - x1);
        s += a + '<line x1="' + (x1 + dir * 6) + '" y1="' + y + '" x2="' + (x2 - dir * 7) + '" y2="' + y + '" style="stroke:' + stroke + ';stroke-width:1.4' + (m.ret || m.io ? ';stroke-dasharray:5 4' : '') + '" marker-end="url(#' + mk + ')"/>';
        s += '<text x="' + (x1 + x2) / 2 + '" y="' + (y - 7) + '" text-anchor="middle" style="fill:' + (m.ret ? 'var(--muted)' : 'var(--text)') + ';font:500 12px \'JetBrains Mono\',monospace;paint-order:stroke;stroke:var(--panel);stroke-width:4px">' + lab + '</text></g>';
      }
    });
    box.innerHTML = s + '</svg>';
    clickRows(box, g, onPick);
  }

  function lanesView(box, g, onPick) {
    var T = tree(g), order = ['client', 'handler', 'service', 'domain', 'adapter', 'repository', 'io'];
    var names = {client: 'Entry', handler: 'Handler', service: 'Service', domain: 'Other code', adapter: 'Adapter', repository: 'Repository', io: 'I/O'};
    var laneOf = function (n) { return n.kind === 'client' || n.kind === 'resp' ? 'client' : n.layer; };
    var items = [{n: g.nodes[0], lane: 'client', row: 0, ind: 0}], r = 0;
    var walk = function (t, parent) {
      var lane = laneOf(t.n), it = {n: t.n, lane: lane, row: r, parent: parent, e: t.e, ind: parent && parent.lane === lane ? Math.min(parent.ind + 1, 3) : 0};
      items.push(it);
      t.sinks.forEach(function (s, i) { items.push({n: s.n, lane: 'io', row: r + i, parent: it, e: s.e, ind: 0}); });
      r += Math.max(1, t.sinks.length);
      t.kids.forEach(function (k) { walk(k, it); });
    };
    walk(T.root, items[0]);
    if (T.resp) items.push({n: T.resp, lane: 'client', row: 1, ind: 0});
    var used = order.filter(function (l) { return items.some(function (i) { return i.lane === l; }); });
    var W = Math.max(box.clientWidth || 900, used.length * 200), lw = W / used.length, RH = 56, top = 46, H = top + Math.max(r, 2) * RH + 20;
    items.forEach(function (i) { i.x = used.indexOf(i.lane) * lw + 14 + i.ind * 14; i.w = lw - 28 - i.ind * 14; i.y = top + i.row * RH; i.h = 42; });
    var s = '<svg width="' + W + '" height="' + H + '" style="position:absolute;left:0;top:0;pointer-events:none">' + DEFS('rvl' + (++uid)), mk = 'rvl' + uid;
    items.forEach(function (b) {
      var a = b.parent, d; if (!a) return;
      if (a.lane === b.lane) d = 'M' + (a.x + 12) + ',' + (a.y + a.h) + ' V' + (b.y + b.h / 2) + ' H' + b.x;
      else { var x1 = a.x + a.w, y1 = a.y + a.h / 2, x2 = b.x, y2 = b.y + b.h / 2, mx = (x1 + x2) / 2; d = 'M' + x1 + ',' + y1 + ' C' + mx + ',' + y1 + ' ' + mx + ',' + y2 + ' ' + (x2 - 2) + ',' + y2; }
      s += '<path d="' + d + '" style="fill:none;' + edgeStyle(b.e || {}) + '" ' + (b.lane === 'io' ? '' : 'marker-end="url(#' + mk + ')"') + '/>';
    });
    var h = '<div style="position:relative;width:' + W + 'px;height:' + H + 'px">';
    used.forEach(function (l, i) { h += '<div class="rv-lane" style="left:' + i * lw + 'px;width:' + lw + 'px;' + (i % 2 ? 'background:color-mix(in srgb,var(--panel2) 60%,transparent);' : '') + '"><div class="rv-lh">' + (l === 'client' ? '' : icon(l)) + names[l] + '</div></div>'; });
    h += s + '</svg>';
    items.forEach(function (i) {
      var n = i.n, lc = n.kind === 'client' || n.kind === 'resp' ? 'var(--accent)' : cv(n.layer);
      var body = n.kind === 'func' ? icon(n.layer) + '<div style="overflow:hidden"><b style="overflow:hidden;text-overflow:ellipsis">' + esc(n.method) + '</b><small style="overflow:hidden;text-overflow:ellipsis">' + esc(n.comp) + '</small></div>' : nodeHTML(n);
      h += '<div class="rv-nd ' + (n.kind === 'func' ? 'rv-click' : n.kind) + '"' + (n.fid ? ' data-n="' + n.id + '"' : '') + ' style="left:' + i.x + 'px;top:' + i.y + 'px;width:' + i.w + 'px;height:' + i.h + 'px;--lc:' + lc + ';overflow:hidden">' + body + '</div>';
    });
    box.innerHTML = h + '</div>';
    clickRows(box, g, onPick);
  }

  var VIEWS = {canvas: canvasView, map: mapView, trace: traceView, sequence: seqView, lanes: lanesView};
  // rfViews.render(kind, box, sum, funcs, ep, onPick) draws one view into box.
  window.rfViews = {
    kinds: [['canvas', 'Canvas', false], ['map', 'Service map', false], ['trace', 'Trace', true], ['sequence', 'Sequence', true], ['lanes', 'Lanes', true]],
    render: function (kind, box, sum, funcs, ep, onPick) {
      if (!sum) { box.innerHTML = '<p class="rv-err">No summary for this endpoint.</p>'; return; }
      var p = VIEWS[kind](box, graph(sum, funcs, ep), onPick);
      if (p && p.catch) p.catch(function (e) { box.innerHTML = '<p class="rv-err">Layout failed: ' + esc(e && e.message || e) + '</p>'; });
    },
    legend: function () {
      return LAYERS.map(function (l) { return '<span>' + icon(l[0]) + l[2] + '</span>'; }).join('') + '<span>' + CYL + 'I/O</span><span><svg width="24" height="8"><line x1="0" y1="4" x2="24" y2="4" style="stroke:var(--edge);stroke-width:1.5;stroke-dasharray:6 4"/></svg>conditional</span>';
    }
  };
})();
