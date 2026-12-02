# routeflow — Spec

Generate a per-endpoint **flowchart** and **sequence diagram** for a Go service from its **real, type-checked AST**. The output is Markdown (Mermaid blocks) plus an HTML wrapper to preview and click through endpoints.

---

## 1. Problem

Tools like [archify](https://github.com/tt-a1i/archify) produce diagrams from an LLM-written JSON description of the code. They don't parse the code, so they miss:

- which implementation an interface call really hits (service → repo → DB)
- branches, early returns and error paths (`if err != nil { return }`, `switch errors.Is(...)`)
- closures that run inside other calls (`withTx(ctx, func(tx) error {...})`)
- what actually touches I/O (which SQL, which Redis key, which NATS subject)
- route prefixes and middleware that come from `Group()` / `Use()` across files

**Goal:** you click an endpoint and see what really runs, derived from code rather than guessed.

## 2. Scope

**In**
- HTTP routers: gin, echo, chi, fiber, gorilla/mux, net/http (including Go 1.22 `"GET /x/{id}"` patterns)
- gRPC (`RegisterXServer`) and Connect (`NewXHandler`): one endpoint per RPC
- Static analysis only. The tool never runs the code.
- Output: `.md` per endpoint, an index `README.md`, `routeflow.json`, and `index.html`

**Out (v1)**
- Runtime tracing, reflection-based routing, code generation at analysis time
- Non-Go services

## 3. Architecture

```
go list -deps -export ──► Loader ──► Route discovery ──► Flow extraction ──► Resolver ──► Renderers
                          (types)    (endpoints)          (per func model)    (iface/closures)  (md / json / html)
```

### 3.1 Loader
- Run `go list -e -deps -export -json` in the target module.
- **Main-module packages:** parse and type-check from source with `go/parser` + `go/types` (full `types.Info`: Types, Defs, Uses, Selections, Instances).
- **Dependencies:** load from compiled export data (`importer.ForCompiler("gc", lookup)`). This is fast and gives exact types without parsing third-party code.
- Zero external Go deps. The alternative is `golang.org/x/tools/go/packages` (+ optionally SSA/VTA).
- Keep going when there are type errors, but collect them as warnings.

### 3.2 Route discovery
Scan every call expression in the module:

| Pattern | Example | Handler arg |
|---|---|---|
| Verb methods | `g.GET("/x", mw, h)` / `r.Get(...)` | last arg (echo: arg 1, middleware after) |
| Handle/HandleFunc | `mux.HandleFunc("POST /orders", h)` | arg 1; method is parsed from the pattern |
| chi Method | `r.Method("GET", "/x", h)` | arg 2 |
| gorilla | `r.HandleFunc("/x", h).Methods("GET")` | inner call |
| gRPC | `pb.RegisterUserServiceServer(s, impl)` | each interface method of the impl type. Skip `Unimplemented*`. |

**Prefix and middleware propagation.** Run a fixpoint (recompute each pass, stop when stable) over:
- variables and struct fields: `api := r.Group("/api/v1", Auth())`
- `Use(...)` on a router var, which adds middleware to everything derived from it
- function parameters: `h.Register(api.Group("/users"))`, where the param gets the prefix
- chi closures: `r.Route("/x", func(r chi.Router){...})`
- `Mount("/x", sub)` and `Handle("/x/", http.StripPrefix("/x", sub))`

Accept a registration only if arg 0 is a **constant string** (resolved via `types.Info`, so named consts work) and the handler arg is func-typed or has `ServeHTTP`.

### 3.3 Handler resolution
The handler expression can be:
- a method value `h.Create` or a func `CreateUser` → that func
- a func literal → the literal
- a conversion `http.HandlerFunc(x)` → unwrap
- a **factory** `placeOrder(svc)` → the func literal it returns, with factory args bound
- a wrapper `otelhttp.NewHandler(h, "op")` → the first argument that resolves

### 3.4 Flow model (per function)
Walk each body and keep only the structure that matters:

```go
type Step struct {
  Kind   // Call | If | Switch | Loop | Return | Go | Defer | Panic
  Call   *Call      // classified call
  Assign string     // "u, err" receiving the result
  Cond   string     // if condition (with init: "x := f() ⇒ x == nil")
  Then, Else []Step
  Cases  []Case     // switch / type switch / select
  Body   []Step     // loop, go, defer
  Values string; IsErr bool  // return
}
```

Rules:
- Collect calls in **evaluation order** (inner calls first): `c.JSON(200, toDTO(u))` gives `toDTO` → `JSON`.
- Drop `if`/`loop`/`switch` blocks that contain nothing interesting.
- `IsErr` return: the last result is `error` and the expression is not `nil` (an err var, a sentinel `ErrX`, `errors.New`, `fmt.Errorf`, `*Error` ctors).
- **Leaf function:** makes no classified call and has no error exit. It is shown collapsed and never expanded.

### 3.5 Call classification

| Kind | How it's detected |
|---|---|
| **Module** | static callee declared in the main module |
| **Interface** | method on a module-declared interface → resolve implementations (§3.6) |
| **Callback** | call through a func-typed **parameter** → bound to the closure or func passed at the call site |
| **Closure** | func literal passed to an unknown external call (`errgroup.Go`, `Once.Do`) → assume it runs inline |
| **Sink (I/O)** | callee package path matches a rule table (below) |
| **Input** | bind/param/query/decode/validate on router context or `*http.Request` |
| **Response** | `JSON/Status/String/...` on router context, `http.Error`, `ResponseWriter.WriteHeader/Write`, `json.NewEncoder(w).Encode` |

**Sink rules** (prefix → kind/name), extensible via `-sink prefix=kind:Name`:
`database/sql`, `pgx`, `gorm` (finisher methods only), `sqlx`, `bun`, `ent`, `mongo` → **db** ·
`go-redis`, `rueidis`, `memcache` → **cache** ·
`nats`, `kafka-go`, `sarama`, `franz-go`, `amqp` → **mq** ·
`net/http` Client.Do/Get/Post → **http** ·
`grpc` Invoke, `connect` Call* → **rpc** ·
`aws-sdk-go-v2/service/*` → by service · `restate`, `temporal` → **workflow**.

Ignore noise methods: `Scan`, `Next`, `Close`, `Err`, `Result`, `Val`, and methods on `*Cmd`, `Rows`, `Row`, and `Result` types.

**SQL extraction:** if any argument is a constant string that looks like SQL, record `VERB tables`. For sqlc queries, use the `-- name: GetUser :one` header, giving e.g. `GetUser (SELECT users)`. Keep the full SQL for the detail panel.

**Response status:** the first constant int in 100–599. If the status comes from an int parameter (`writeJSON(w, code, v)`), propagate the call-site constant into the callee at render time.

### 3.6 Interface resolution
- CHA over the module: every concrete named type whose value or pointer method set implements the interface.
- Exclude mocks: `Mock*`, `Fake*`, `Stub*`, `mock_*.go`, `/mocks/`, `testutil` (overridable with `-include-mocks`).
- **Decorator chains:** if an implementation struct has a field of the same interface type (logging/metrics/tracing), dispatch goes decorator → core impl. Don't fan out to both.
- More than one core impl: show all of them as alternatives (flowchart fan-out, `alt` in sequence).
- Recursion guard is a per-path stack of func IDs. Depth limit and node budget apply per endpoint.

### 3.7 Bindings (what makes it "real")
At render time, keep a scope chain:
- `func param → closure/func` passed at the call site, so `fn(tx)` inside `withTx` expands to the caller's closure.
- `int param → constant`, used for response statuses through helpers.

Closures that the callee never invokes, or callees that aren't expanded, are drawn right after the call.

## 4. Outputs

```
out/
  README.md                 # endpoint table, CRUD matrix, component graph
  endpoints/<method-path>.md
  routeflow.json            # full data for other tools
  index.html                # viewer (data embedded, works from file://)
```

### 4.1 Endpoint markdown
```markdown
# `PUT /api/v1/users/:id`
| Handler | `h.Update` |
| Defined at | `internal/user/httpapi/handler.go:64` |
| Registered at | `internal/user/httpapi/handler.go:21` (gin) |
| CRUD | Update · resource `users` |
| Middleware | `RequestID()` → `Auth()` |
| Touches | SQL DB: `UpdateUser (UPDATE users)`, Redis: `Del`, NATS: `Publish` |
| Responses | `400`, `404`, `409`, `422`, `500`, `200 OK · JSON` |

## Flowchart   ```mermaid flowchart TD ...```
## Sequence    ```mermaid sequenceDiagram ...```
## Call tree   nested list
```
GitHub renders the Mermaid blocks natively.

### 4.2 Flowchart conventions
- One **subgraph per inlined function**, colored by layer (handler / service / repository / adapter / domain).
- Shapes: decision `{}` for if/switch · hexagon for loop (dotted back-edge) and interface dispatch · cylinder for DB/cache · `>` for MQ · parallelogram for input/HTTP · stadium for responses (green 2xx, amber 4xx, red 5xx) and error returns.
- A callee's `return` flows back to the caller's next step. Error returns get a red node first.
- Emit nodes inside subgraphs and **all edges at the end**, so Mermaid doesn't move nodes between subgraphs.
- Escape labels with Mermaid entities (`#quot;`, `#lt;`, `#124;`...).
- `click nX call rfShow("f12")` lines are kept separately and used only in HTML. GitHub doesn't get them.

### 4.3 Sequence conventions
- Participants are components: the receiver type (`user.service`), or the package for free funcs. Each external system is its own participant. `Client` is an actor.
- `A->>+B: Method(args)` … `B-->>-A: <last return values>`. Error returns use `--x`.
- `alt`/`opt` for if/switch, `loop`, `par` for `go`, `opt deferred` for defer, notes for input binding.
- Hide pure helper funcs (leaf, non-method) to reduce noise.

### 4.4 Layer classification
By type-name suffix first, then package name or path segment:
`Handler|Controller|Server|API` → handler · `Service|UseCase|App` → service · `Repo|Store|Queries|DB` → repository · `Client|Gateway|Publisher|Cache` → adapter · else domain.

### 4.5 CRUD
HTTP method → C/R/U/D. For RPC, use the name prefix (`Create|Get|List|Update|Delete…`). The resource is the first path segment after skipping `api`, `v1`, and params.

## 5. HTML viewer
- Sidebar: search across path, handler, tables and middleware, method filter chips, endpoints grouped by resource.
- Endpoint page: header (handler, file:line with `vscode://` link, middleware, touches, responses) plus tabs **Flowchart · Sequence · Call tree · Markdown**.
- Diagram canvas: wheel zoom, drag to pan, fit, 1:1, copy Mermaid, download SVG.
- **Click a node or tree item** to open a drawer with the function source (line numbers, highlighting) or the full SQL.
- Overview: stat cards, CRUD matrix, component graph (edge = number of call sites).
- Mermaid 11 loaded from CDN. The data is inlined, so the page works from `file://`. Hash routing (`#/ep/<id>/seq`) makes links shareable.

## 6. CLI
```
routeflow [flags] [packages]      # default ./...
  -dir .            module directory
  -out routeflow-out
  -depth 10         max inlining depth
  -max-nodes 350    flowchart budget per endpoint
  -max-seq 600      sequence line budget
  -include-mocks
  -hide-leaf        drop pure helper calls
  -no-source        don't embed source in HTML
  -only /users      filter endpoints by path
  -tags ...         build tags
  -sink prefix=kind:Name   (repeatable)
```

## 7. Known limits
- Func values stored in **struct fields** or maps are not followed. They're shown as "dynamic".
- DI frameworks (uber-go/fx, wire) are not used to pick implementations. Resolution is CHA plus the decorator heuristic. *Future:* read the fx providers to narrow it down.
- Routes registered with non-constant paths are skipped.
- A middleware body is listed but not expanded inside the flow (*future*: expand it as a prelude).
- `goto` and labeled `break`/`continue` are approximated.

## 8. Milestones
1. Loader + route discovery for gin / net/http, with tests on a fixture module
2. Flow model + module/interface calls + sinks + markdown output
3. Closure bindings, decorator chains, status propagation, SQL extraction
4. HTML viewer
5. More routers, gRPC/Connect, fx-aware resolution, middleware expansion, CI mode (`--check` to diff flows in PRs)

## 9. Validation
- A fixture module (`testdata/shop`) using stand-in modules via `replace` for gin/redis/nats/grpc. It includes decorators, tx closures, handler factories, goroutines, switch-based error mapping, sqlc-style queries, a mock repo that must be ignored, and an unimplemented RPC that must be skipped.
- Golden tests on `routeflow.json`.
- Render every generated diagram in headless Chrome with Mermaid 11 and fail on any parse error.
