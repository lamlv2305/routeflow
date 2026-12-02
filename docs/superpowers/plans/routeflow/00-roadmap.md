# routeflow Implementation Roadmap

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build `routeflow`, a CLI that reads a Go module and writes a flowchart and sequence diagram for each HTTP/RPC endpoint, built from type-checked code.

**Architecture:** One Go binary with no external deps. `go list` → loader (source for the main module, export data for deps) → route discovery → flow model per func → classify/resolve calls → expand per endpoint → renderers (md / json / html).

**Tech Stack:** Go 1.22+ stdlib only (`go/ast`, `go/types`, `go/importer`, `encoding/json`, `html/template`, `embed`). Mermaid 11 from CDN in the HTML only.

**Spec:** `docs/specs.md`

## How to read these plans

- One file per phase. Each phase ends with something you can run against `testdata/shop`.
- Run the phases in order. Each phase uses only names defined here or in earlier phases.
- **Each task follows the same TDD loop.** It is written once here, not repeated in every task:
  1. Write the listed tests.
  2. Run `go test ./<pkg>/ -run <TestName>`. Expect FAIL.
  3. Write the code.
  4. Run the tests again. Expect PASS. Then run `go vet ./... && go test ./...`.
  5. Commit with the message given in the task.
- The fixture `testdata/shop` grows in each phase. Add only what the phase tests need.

| # | Phase | File | Runnable result |
|---|---|---|---|
| 0 | Scaffold, loader, fixture skeleton | `phase-00-loader.md` | `routeflow -dir testdata/shop` loads and type-checks, prints package count |
| 1 | Direct routes (gin, net/http) | `phase-01-routes.md` | `routeflow.json` lists flat endpoints |
| 2 | Prefix + middleware fixpoint | `phase-02-prefix.md` | full paths and middleware are correct |
| 3 | Handler resolution | `phase-03-handlers.md` | each endpoint points to a real func |
| 4 | Flow model | `phase-04-flow.md` | `funcs` in JSON have `Step` trees |
| 5 | Call classification + sinks + layers | `phase-05-classify.md` | calls tagged module/sink/input/response… |
| 6 | Interface resolution (CHA, mocks, decorators) | `phase-06-iface.md` | interface calls have targets |
| 7 | Expansion + Markdown output | `phase-07-markdown.md` | `endpoints/*.md` + `README.md`, Mermaid valid |
| 8 | Bindings, status propagation, SQL | `phase-08-bindings.md` | `withTx` closures inlined, statuses and SQL right |
| 9 | HTML viewer | `phase-09-html.md` | `index.html` works from `file://` |
| 10 | echo, chi, fiber, gorilla/mux | `phase-10-routers.md` | same fixture flows through each router |
| 11 | gRPC + Connect | `phase-11-rpc.md` | one endpoint per RPC, `Unimplemented*` skipped |
| — | Later (spec §8.5 future) | — | fx-aware resolution, middleware prelude, `--check` CI mode. Not planned yet. |

## Global Constraints

- No external Go deps in the tool module (`go.mod` has no `require`). Spec §3.1.
- Static analysis only. Never run target code. Spec §2.
- Keep going on type errors and collect them as warnings. Spec §3.1.
- CLI defaults: `-dir .`, `-out routeflow-out`, `-depth 10`, `-max-nodes 350`, `-max-seq 600`, packages default `./...`. Spec §6.
- Output layout: `out/README.md`, `out/endpoints/<id>.md`, `out/routeflow.json`, `out/index.html`. Spec §4.
- Mermaid 11. GitHub-facing `.md` must not contain `click` lines. Spec §4.2.
- Output is deterministic. Same input gives byte-identical output (golden tests depend on it).

## Spec decisions (gaps the spec leaves open; defaults chosen here)

| # | Gap | Decision |
|---|---|---|
| D1 | Loader type identity: if a main pkg is checked from source but other main pkgs import it from export data, one func becomes two `types.Object`s and CHA/lookup break. | Check main-module pkgs from source **in `go list -deps` order** (deps come first). Use one importer: if the path is a main pkg already checked, return it; else use one shared `importer.ForCompiler(fset, "gc", lookup)`. |
| D2 | Export data must match the tool's Go version. | The first task of Phase 0 proves the loader on the fixture. If an import fails, record a warning and keep going (type errors stay non-fatal). |
| D3 | Matching only by method name catches `http.Get(url)`, `cache.Get("k")`. | Route rules match on the **receiver type's package path + method name** (e.g. `github.com/gin-gonic/gin` + `GET`). |
| D4 | "arg 0 is a constant string" is wrong for `Handle("GET","/x",h)` and chi `Method`. | Each rule names its own `PathArg`, `MethodArg`, `HandlerArg` index. |
| D5 | `routeflow.json` schema is not given. | Schema = `model.Output` below. Endpoints sorted by `(Path, Method)`. `Funcs` is a map (`encoding/json` sorts keys). Slices built in source order. |
| D6 | Endpoint file names. | `ID = slug(Method + " " + Path)`: lower-case, `:id` and `{id}` → `id`, runs of chars outside `[a-z0-9]` → `-`, trim `-`. e.g. `put-api-v1-users-id`. A clash gets `-2`, `-3`, in sorted order. |
| D7 | `-hide-leaf` vs §4.3 default hiding. | Sequence always hides leaf non-method helpers. `-hide-leaf` also drops all leaf calls from flowchart and call tree. |
| D8 | Several decorators: order unknown without DI. | Chain them in source order (file, line), then the core impl. Add a note "decorator order assumed". |
| D9 | "factory args bound" (§3.3). | Factory params bind to call-site args with the same scope rules as §3.7 (func param → closure/func, int param → const). |
| D10 | Mermaid `click … call fn()` needs a loose security level. | HTML calls `mermaid.initialize({startOnLoad:false, securityLevel:'loose'})`. |
| D11 | Headless Chrome check needs Chrome and network. | **Changed during build:** no Chrome on the dev machine, so diagrams are checked with `scripts/mermaid-check.mjs` (Node + jsdom + mermaid@11 `parse`). Opt-in test `TestMermaidRenders` runs only if `ROUTEFLOW_MERMAID_CHECK=1` and `MERMAID_NODE_MODULES` points at a node_modules with `mermaid@11` and `jsdom`. Plain `go test ./...` stays offline. |
| D12 | Module path not given. | `module routeflow`. Change to the real repo path when one exists (one `go mod edit` + import rewrite). |
| D13 | Calls to external non-sink, non-router packages (`strings.ToLower`, `io.Writer.Write`). | Dropped from the flow. Not "interesting". |
| D14 | Fixture stand-ins. | `testdata/stubs/<name>` modules use the **real import paths** (`github.com/gin-gonic/gin`, …) and are wired with `replace` in `testdata/shop/go.mod`. They hold only the API surface the tests use. |

## Shared types (locked here; every phase uses these names)

Package `routeflow/internal/model` (created in Phase 0, filled as phases need):

```go
type Pos struct { File string; Line int }        // File is relative to module root, "/" separators

// FuncID: "pkgpath.Func", "pkgpath.(*T).Method", "pkgpath.T.Method",
// func literal: "<enclosing FuncID>$<n>" where n is 1-based order of literals in the enclosing body.
type FuncID string

type Endpoint struct {
    ID         string    // D6 slug
    Kind       string    // "http" | "grpc" | "connect"
    Router     string    // "gin","echo","chi","fiber","mux","nethttp","grpc","connect"
    Method     string    // HTTP verb, or "RPC"
    Path       string    // "/api/v1/users/:id", or "/pkg.Service/Method"
    Handler    string    // source text, e.g. "h.Update"
    Func       FuncID    // resolved handler func ("" if unresolved)
    Factory    FuncID    `json:",omitempty"` // factory func when handler came from placeOrder(svc)
    Bound      []Binding `json:",omitempty"` // factory args (D9), Param = factory param index
    Registered Pos
    Middleware []string  // source text, outer first
    CRUD       string    // "Create"|"Read"|"Update"|"Delete"|""
    Resource   string
    Touches    []Touch   // Phase 8
    Responses  []Response// Phase 8
}

type Binding struct { Param int; Func FuncID; Const string }

type Func struct {
    ID        FuncID
    Name      string   // "Update", "(*Handler).Update", "func literal"
    Pkg       string
    Recv      string   // type name without "*", "" for free funcs
    Pos       Pos
    EndLine   int
    Layer     string   // "handler"|"service"|"repository"|"adapter"|"domain"
    Component string   // "user.Service" or package name for free funcs
    Params    []Param
    Results   []string // type strings
    Body      []Step
    Leaf      bool
    Source    string   `json:",omitempty"` // Phase 9, dropped with -no-source
}

type Param struct { Name, Type string; IsFunc, IsInt bool }

type StepKind string // "call","if","switch","loop","return","go","defer","panic"

type Step struct {
    Kind   StepKind
    Pos    Pos
    Call   *Call   `json:",omitempty"`
    Assign string  `json:",omitempty"`
    Cond   string  `json:",omitempty"`
    Then   []Step  `json:",omitempty"`
    Else   []Step  `json:",omitempty"`
    Cases  []Case  `json:",omitempty"`
    Body   []Step  `json:",omitempty"`
    Values string  `json:",omitempty"`
    IsErr  bool    `json:",omitempty"`
}

type Case struct { Label string; Body []Step }

type CallKind string // "module","interface","callback","closure","sink","input","response","dynamic"

type Call struct {
    Kind     CallKind
    Text     string   // "svc.Create(ctx, u)", args shortened to 60 chars
    Callee   FuncID   // module: static target
    Targets  []Target // interface: Phase 6
    Param    *ParamRef `json:",omitempty"` // callback: the func param called
    Closures []ArgFunc// func literals / func values passed as args
    Sink     *Sink    `json:",omitempty"`
    Status   int      `json:",omitempty"` // response: const status
    StatusParam *ParamRef `json:",omitempty"` // response: int param giving the status
    Args     []ArgFact `json:",omitempty"` // Phase 8: per-arg facts for bindings
    Code     string    `json:",omitempty"` // Phase 11: RPC status code name ("NotFound")
}

type ArgFunc struct { Arg int; Func FuncID }
// ParamRef names a param by its owner, so a literal that captures its factory's
// (or any outer func's) params is unambiguous.
type ParamRef struct { Func FuncID; Index int }
type ArgFact struct { Arg int; Param *ParamRef `json:",omitempty"`; Const string } // Param: the param the arg expression names
type Target struct { Func FuncID; Decorators []FuncID; Alt bool }
type Sink struct { Kind, System, Op, Detail string } // Kind: db|cache|mq|http|rpc|workflow|<custom>; Detail: full SQL
type Touch struct { Kind, System, Op string }
type Response struct { Status int; Label string; IsErr bool }

type Output struct {
    Version   int // 1
    Module    string
    Endpoints []Endpoint
    Funcs     map[FuncID]*Func
    Warnings  []string
}
```

## Package layout

```
go.mod                         module routeflow
cmd/routeflow/main.go          flags, wiring
internal/model/                shared types (above), slug, JSON write
internal/load/                 go list + type-check (Phase 0)
internal/routes/               rules, discovery, fixpoint, handler resolution (1–3, 10, 11)
internal/flow/                 Step extraction (4)
internal/classify/             call kinds, sinks, SQL, layers (5, 8)
internal/resolve/              CHA, mocks, decorators (6)
internal/expand/               per-endpoint inlining with bindings + budgets (7, 8)
internal/render/md/            flowchart, sequence, call tree, endpoint md, README (7)
internal/render/html/          index.html template + embedded assets (9)
testdata/shop/                 fixture module
testdata/stubs/<lib>/          stand-in libs with real import paths (D14)
testdata/golden/               routeflow.json golden files
```

## Review Focus

Inputs the spec implies but no single task covers well. Each line names the task that adds its test.

1. **Target module has type errors or a missing dep.** Expect a warning list and partial output, never a crash. Test: Phase 0 Task 2 (`TestLoadBrokenPackage`).
2. **Recursion and cycles (A→B→A, an interface that resolves to its own caller).** Expect an "↻ recursive" node and the run ends. Test: Phase 7 Task 1 (`TestExpandRecursion`).
3. **Labels with `"`, `<`, `|`, backticks, newlines, `{}` from real code** (SQL, string literals, generics `Map[K,V]`). Expect valid Mermaid. Test: Phase 7 Task 2 (`TestEscapeLabel`) + D11 check.
4. **Same path registered twice / same handler on many routes.** Expect two endpoints with distinct IDs and no shared mutable state between them. Test: Phase 1 Task 3 (`TestSlugCollision`) and Phase 7 Task 1 (`TestExpandIsolation`).
5. **Huge endpoints over budget.** Expect a truncated diagram with a "… budget reached" node, still valid Mermaid. Test: Phase 7 Task 1 (`TestExpandBudget`).

---

## Open items for the user

- The folder is not a git repo. Phase 0 Task 1 starts with `git init`. Skip it if you manage git elsewhere.
- Module path defaults to `routeflow` (D12).
