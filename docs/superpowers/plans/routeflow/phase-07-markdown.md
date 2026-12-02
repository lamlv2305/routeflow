# Phase 7 — Expansion and Markdown Output

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Spec:** `docs/specs.md`

Roadmap: `00-roadmap.md` (D6, D7, D11, Review Focus 2–5). Uses Phases 4–6.

**Goal:** Inline each endpoint's call tree within budgets, then render a flowchart, a sequence diagram, a call tree, the endpoint `.md` and the index `README.md` (spec §4.1–4.4).

**Done when:** `routeflow -dir testdata/shop` writes `endpoints/*.md` + `README.md`, and the opt-in Mermaid check (D11) passes on all diagrams.

---

### Task 1: Expansion

**Files:** Create `internal/expand/expand.go`, `internal/expand/expand_test.go`.

**Interfaces:**
- Produces:
  ```go
  type Options struct { Depth, MaxNodes int; HideLeaf bool }
  type Frame struct {
      Func  *model.Func
      Steps []*XStep
  }
  type XStep struct {
      Step     *model.Step        // the source step (read-only, shared)
      Then, Else, Body []*XStep
      Cases    []XCase
      Callees  []*Frame           // expanded targets; >1 = alternatives
      Decor    []*model.Func      // decorators passed through on the way to Callees
      After    []*Frame           // closures drawn right after the call (§3.7)
      Note     string             // "recursive" | "depth" | "budget" | "collapsed" | "dynamic"
      Status   int                // response status after propagation (Phase 8); = Call.Status here
  }
  type XCase struct { Label string; Body []*XStep }
  func Endpoint(out *model.Output, ep *model.Endpoint, opt Options) *Frame
  ```
- Walk from `ep.Func`. For a call step:
  - module → `Callees=[frame(Callee)]`; interface → one frame per `Target.Func`, `Decor` from `Target.Decorators`.
  - callee `Leaf` → no frame, `Note:"collapsed"` (spec §3.4); with `HideLeaf` the step is dropped (D7).
  - callee ID already on the current path stack → `Note:"recursive"`.
  - depth > `Depth` → `Note:"depth"`.
  - node count ≥ `MaxNodes` → `Note:"budget"`, stop expanding (count = XSteps created).
  - closure / callback / dynamic: `After` holds frames of `Call.Closures` (Phase 8 refines callbacks).
- Each endpoint builds fresh `XStep`s; `model.Func`/`model.Step` are never mutated (Review Focus 4).

- [ ] Step 1: Tests (hand-built `model.Output`, no loader needed):
  ```go
  TestExpandModule       // handler→service→repo gives 3 nested frames
  TestExpandRecursion    // A calls B calls A → B's call to A has Note "recursive"; returns
  TestExpandDepth        // Depth 1 → second level has Note "depth"
  TestExpandBudget       // MaxNodes 5 on a 20-call chain → exactly one Note "budget", count ≤ 6
  TestExpandLeafCollapsed// leaf callee → Note "collapsed", no frame; HideLeaf → step gone
  TestExpandFanOut       // 2 targets → len(Callees)==2
  TestExpandIsolation    // same handler in 2 endpoints → different *XStep pointers; model unchanged (reflect.DeepEqual before/after)
  ```
- [ ] Step 2: Implement.
- [ ] Step 3: Commit `feat(expand): inline call trees per endpoint with budgets`.

### Task 2: Mermaid helpers + flowchart

**Files:** Create `internal/render/md/escape.go`, `internal/render/md/flowchart.go`, tests.

**Interfaces:**
- Produces:
  ```go
  func EscapeLabel(s string) string
  func Flowchart(f *expand.Frame) (mermaid string, clicks []string) // clicks: `click n12 call rfShow("<FuncID>")`
  ```
- `EscapeLabel`: replace `#` first with `#35;`, then `"`→`#quot;`, `<`→`#lt;`, `>`→`#gt;`, `|`→`#124;`, `{`→`#123;`, `}`→`#125;`, `[`→`#91;`, `]`→`#93;`, `` ` ``→`#96;`, `;`→`#59;`; newlines/tabs → one space; cut to 80 runes with `…`.
- Layout (spec §4.2), algorithm the tests don't fix:
  ```
  ids: n1, n2, … in emit order. Node lines are written inside the frame's subgraph; all edges go to a list printed at the end.
  emit(steps) returns (entry, exits []id): wire each step's exits to the next step's entry.
  call step: node shape by kind (module/interface: rect / hexagon; sink db|cache: cylinder [( )]; mq: >  ]; input/http: parallelogram [/ /];
             response: stadium ([ ]) with class ok2xx/warn4xx/err5xx).
             If Callees: edge call → callee entry; callee exits → this step's exit. Alternatives: hexagon dispatch node fans out, all exits join.
  if: diamond {cond}; Then → edge label "yes", Else → "no"; missing Else: the diamond itself is an exit.
  switch: diamond with one labeled edge per case.
  loop: hexagon; body; dotted back-edge last → loop node (-.->); loop node is the exit.
  return: in the top frame → terminal node; in a callee → becomes a frame exit. IsErr → red node "return err" first.
  go/defer: subgraph-less dashed edge to a node "go"/"defer" then body.
  Notes "recursive"/"depth"/"budget"/"collapsed" → grey node with that text.
  ```
- One `subgraph` per frame, title `Component.Name`, `classDef` per layer: handler, service, repository, adapter, domain (fixed fill colors).

- [ ] Step 1: Tests:
  ```go
  TestEscapeLabel     // `a "b" <c> |d| {e} x;y` → no raw " < > | { } ; left; "#" escaped once
  TestFlowchartEdgesLast // every line after the first "-->" line is an edge or classDef
  TestFlowchartGolden    // shop PUT /api/v1/users/:id → testdata/golden/put-users.flow.mmd (-update)
  TestFlowchartNoClick   // mermaid text contains no "click"
  ```
- [ ] Step 2: Implement.
- [ ] Step 3: Commit `feat(render): mermaid flowchart`.

### Task 3: Sequence + call tree

**Files:** Create `internal/render/md/sequence.go`, `internal/render/md/calltree.go`, tests.

**Interfaces:** `func Sequence(f *expand.Frame, maxLines int) string`, `func CallTree(f *expand.Frame) string`.
- Sequence (spec §4.3): `actor Client`; `participant Pn as <Component>` in first-use order; one participant per external `Sink.System`. Call: `A->>+B: Method(args)`, then callee steps. **Activation rule:** each `+` gets exactly one `-`. Returns nested inside a block (`alt`/`opt`/`loop`…) are drawn without a marker (`B--xA: err` for errors, `B-->>A: v` otherwise); the frame always closes with one `B-->>-A: <Values of its last top-level return>` (or `B--x-A` if that return is `IsErr`). `if` → `opt` (no else) / `alt … else`; switch → `alt` with `else` per case; loop → `loop`; go → `par`; defer → `opt deferred`; input → `Note over A: …`; response → `A-->>Client: 200 JSON`. Hide leaf non-method helpers. Stop at `maxLines` with `Note over Client: … budget reached`; close any open blocks with `end`.
- Call tree: nested Markdown list, two spaces per level, `` `Text` `` + ` — <sink System> ` / ` ↻` / ` …`.

- [ ] Step 1: Tests: `TestSequenceActivationsBalanced` (callee with an early `if err != nil { return err }` plus a final return → count of `->>+` equals count of `-->>-`/`--x-`); `TestSequenceBlocksBalanced` (count of `alt|opt|loop|par` == count of `end`, also when cut by budget); `TestSequenceErrorArrow` (`--x`); `TestSequenceGolden`; `TestCallTreeGolden`.
- [ ] Step 2: Implement.
- [ ] Step 3: Commit `feat(render): sequence diagram and call tree`.

### Task 4: Endpoint docs, README, CLI flags, Mermaid check

**Files:** Create `internal/render/md/doc.go`, `internal/render/md/readme.go`, `internal/render/md/write.go`, `internal/render/md/mermaid_check_test.go` + tests. Modify `cmd/routeflow/main.go`.

**Interfaces:**
- Produces: `func EndpointDoc(ep *model.Endpoint, f *expand.Frame, opt expand.Options, maxSeq int) string`, `func Readme(out *model.Output) string`, `func Write(dir string, out *model.Output, opt expand.Options, maxSeq int) error` (writes `endpoints/<ID>.md`, `README.md`).
- Flags added to `Config`: `-depth 10`, `-max-nodes 350`, `-max-seq 600`, `-hide-leaf`, `-only <substring of path>`.
- `EndpointDoc` layout = spec §4.1 table (Handler, Defined at, Registered at (router), CRUD, Middleware joined by ` → `, Touches, Responses) then `## Flowchart`, `## Sequence`, `## Call tree`.
- `Readme`: endpoint table (Method, Path link to `endpoints/<ID>.md`, Handler, CRUD, Touches); CRUD matrix (resource × C/R/U/D, cell = methods count); component graph (`flowchart LR`, edge `A -->|n| B`, n = call sites between components).
- Mermaid check (D11): `TestMermaidRenders` skips unless `ROUTEFLOW_MERMAID_CHECK=1`. It writes a temp HTML page that runs `mermaid.parse` on every diagram from the shop output and writes `OK` or the errors into `<pre id=r>`; the page awaits every `mermaid.parse` promise before writing the result. Runs `$CHROME --headless --disable-gpu --virtual-time-budget=10000 --dump-dom file://…` and fails if the DOM does not contain `OK`.

- [ ] Step 1: Tests: `TestEndpointDocHeader` (contains `| Middleware | \`RequestID()\` → \`Auth()\` |`); `TestReadmeCRUDMatrix`; `TestOnlyFilter` (`-only /users` → no `/healthz` file); `TestMermaidRenders` (opt-in).
- [ ] Step 2: Implement; `run` writes md output next to `routeflow.json`.
- [ ] Step 3: Run `ROUTEFLOW_MERMAID_CHECK=1 go test ./internal/render/md -run TestMermaidRenders`. Expected: PASS.
- [ ] Step 4: Commit `feat(render): endpoint markdown and README`.
