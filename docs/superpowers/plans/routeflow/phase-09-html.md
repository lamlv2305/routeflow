# Phase 9 — HTML Viewer

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Spec:** `docs/specs.md`

Roadmap: `00-roadmap.md` (D10, D11). Uses Phase 7 renderers and Phase 8 summaries.

**Goal:** One `index.html` with all data inlined that works from `file://` (spec §5).

**Done when:** opening `routeflow-out/index.html` from disk shows the overview, every endpoint renders both diagrams, and clicking a node opens the source drawer.

---

### Task 1: Data payload + source embedding

**Files:** Create `internal/render/html/data.go`, `internal/render/html/data_test.go`. Modify `cmd/routeflow/main.go` (`-no-source` → `Config.NoSource`).

**Interfaces:**
- Produces:
  ```go
  type Page struct {
      Output    *model.Output
      Diagrams  map[string]Diagrams          // endpoint ID →
      Overview  Overview
      Root      string                       // abs module dir, for vscode:// links
  }
  type Diagrams struct { Flow, Seq, Tree, Markdown string } // Flow includes the click lines
  type Overview struct { Stats map[string]int; CRUD string; Components string }
  func Build(out *model.Output, root string, opt expand.Options, maxSeq int, noSource bool) *Page
  func (p *Page) JSON() ([]byte, error) // json.Marshal, then "</" → "<\/" so it is safe inside <script>
  ```
- `Func.Source` = lines `Pos.Line..EndLine` read from `filepath.Join(root, Pos.File)` (cache each file once) unless `noSource`.
- Flow text for HTML = flowchart + `clicks` lines (from Phase 7 `Flowchart`). SQL detail is already in `Sink.Detail`.

- [ ] Step 1: Tests: `TestPageJSONSafe` (a func source containing `</script>` → payload has no `</script>`); `TestNoSource` (all `Source` empty); `TestClicksOnlyInHTML` (`Diagrams.Flow` has `click`, the `.md` file does not).
- [ ] Step 2: Implement.
- [ ] Step 3: Commit `feat(html): build viewer data payload`.

### Task 2: Viewer page

**Files:** Create `internal/render/html/index.html` (template, `//go:embed`), `internal/render/html/app.js`, `internal/render/html/app.css` (both embedded and inlined into the page), `internal/render/html/write.go`, `internal/render/html/write_test.go`.

**Interfaces:**
- Produces: `func Write(dir string, p *Page) error` → `<dir>/index.html`.
- Page = one file: inline CSS, inline JS, `<script id="rf-data" type="application/json">…</script>`, Mermaid 11 from `https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.min.js`. Init per D10.
- JS features (spec §5), vanilla, no build step:
  - Sidebar: search over path, handler, touched tables, middleware; method chips (toggle); endpoints grouped by `Resource`.
  - Endpoint view: header (handler, `vscode://file/<Root>/<File>:<Line>` link, middleware, touches, responses), tabs Flowchart · Sequence · Call tree · Markdown.
  - Canvas: wheel zoom (CSS `transform: scale`), drag to pan, Fit, 1:1, Copy Mermaid (`navigator.clipboard`), Download SVG (Blob of `svg.outerHTML`).
  - `window.rfShow(funcID)` opens a drawer: source with line numbers + keyword highlight (one regex over Go keywords, strings, comments), or full SQL for sink nodes. Call tree items call the same function.
  - Overview (`#/`): stat cards (endpoints, funcs, sinks by kind), CRUD matrix, component graph.
  - Hash routing `#/ep/<id>/<flow|seq|tree|md>`; back/forward works (`hashchange`).
  - Render with `mermaid.render(id, text)` on tab open; show the parse error text in place of the diagram if it fails.

- [ ] Step 1: Tests: `TestWriteIndex` (file exists, contains `id="rf-data"`, `securityLevel:'loose'`, payload parses back with `json.Unmarshal` after reversing `<\/`).
- [ ] Step 2: Implement.
- [ ] Step 3: Extend D11 check: `TestViewerLoads` (opt-in, same env var) loads `index.html` in headless Chrome with `--dump-dom` after a `--virtual-time-budget=5000` wait; DOM must contain the sidebar entries and no `.rf-error` element.
- [ ] Step 4: Manual check: `go run ./cmd/routeflow -dir testdata/shop && open routeflow-out/index.html`; click a service node → drawer shows `service.go` source.
- [ ] Step 5: Commit `feat(html): add viewer page`.
