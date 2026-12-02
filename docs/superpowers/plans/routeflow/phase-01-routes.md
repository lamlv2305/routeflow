# Phase 1 — Direct Routes (gin, net/http) → routeflow.json

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Spec:** `docs/specs.md`

Roadmap: `00-roadmap.md` (D3, D4, D5, D6). Uses Phase 0 `load.Program`.

**Goal:** Find every direct route registration for gin and net/http and write them to `routeflow.json`. No prefixes yet (Phase 2), no handler funcs yet (Phase 3).

**Done when:** `go run ./cmd/routeflow -dir testdata/shop` writes `routeflow-out/routeflow.json` and it matches `testdata/golden/shop.json`.

---

### Task 1: Route rule table

**Files:** Create `internal/routes/rules.go`, `internal/routes/rules_test.go`.

**Interfaces:**
- Produces:
  ```go
  type Rule struct {
      Router     string // "gin", "nethttp", ...
      Pkg        string // package path of the receiver type (or of the func if Recv=="")
      Recv       string // declared receiver type name ("RouterGroup", "ServeMux"), "" = package func
      Name       string // method / func name
      Verb       string // fixed verb ("GET"), "" if taken from MethodArg or pattern
      MethodArg  int    // -1 if none
      PathArg    int
      HandlerArg int    // -1 = last arg
      Pattern    bool   // net/http: path arg may be "GET /x/{id}"
  }
  var Rules []Rule
  func Match(fn *types.Func) (Rule, bool) // compares fn.Pkg().Path(), declared recv type name, fn.Name()
  ```
- Rows now: gin `RouterGroup` × `GET POST PUT DELETE PATCH HEAD OPTIONS` (PathArg 0, HandlerArg -1), gin `Handle` (MethodArg 0, PathArg 1), `net/http` `ServeMux` + package-level `Handle`/`HandleFunc` (PathArg 0, HandlerArg 1, Pattern).
- Match by declared receiver: `Engine.GET` resolves through embedding to `(*RouterGroup).GET`, so one row covers both.

- [ ] Step 1: Tests: `TestMatchGinViaEngine` (lookup `GET` on stub `*gin.Engine` method set → matches, Router "gin"); `TestMatchIgnoresHTTPGet` (`net/http.Get` → no match, D3); `TestMatchNetHTTPHandleFunc`.
- [ ] Step 2: Implement.
- [ ] Step 3: Commit `feat(routes): add gin and net/http rule table`.

### Task 2: Direct discovery

**Files:** Create `internal/routes/discover.go`, `internal/routes/discover_test.go`. Grow fixture: `testdata/shop/internal/user/httpapi/handler.go` (gin: `GET /users/:id`, `POST /users` with one route middleware), `testdata/shop/internal/health/health.go` (net/http: `mux.HandleFunc("GET /healthz", h)`, `http.Handle("/metrics", x)` where `x` has `ServeHTTP`, a named const path `const ordersPath = "/orders"`).

**Interfaces:**
- Consumes: `load.Program`, `Rule`, `Match`.
- Produces:
  ```go
  type Reg struct {
      Rule     Rule
      Call     *ast.CallExpr
      Pkg      *load.Package
      Recv     ast.Expr   // receiver expr ("g" in g.GET), nil for package funcs
      Verb     string
      Path     string     // as written, before prefixes
      Handler  ast.Expr
      RouteMW  []ast.Expr // args between path and handler
  }
  func Discover(p *load.Program) []Reg
  ```
- Constant strings via `pkg.Info.Types[expr].Value` (`constant.StringVal`). Skip non-constant paths with a warning `skip <pos>: non-constant path` (spec §7).
- Handler arg must be func-typed or have a `ServeHTTP` method (use `types.NewMethodSet` on T and *T); else skip.
- net/http pattern: `"GET /x/{id}"` → Verb "GET", Path "/x/{id}". No verb → Verb "ANY". Host part (`"example.com/x"`) kept in Path as-is.

- [ ] Step 1: Tests: `TestDiscoverGin` (2 regs, verbs GET/POST, paths, `len(RouteMW)==1` on POST); `TestDiscoverNetHTTPPattern` (Verb "GET", Path "/healthz"); `TestDiscoverNamedConst` (Path "/orders"); `TestDiscoverServeHTTPHandler`; `TestDiscoverSkipsNonConst` (fixture has `g.GET(dynPath, h)` → no reg, one warning).
- [ ] Step 2: Implement. Walk all files with `ast.Inspect`; callee via `Info.Uses` on ident or selector `Sel`.
- [ ] Step 3: Commit `feat(routes): discover direct gin and net/http registrations`.

### Task 3: Endpoint build, slug, CRUD, JSON output

**Files:** Create `internal/model/slug.go`, `internal/model/crud.go`, `internal/model/write.go` + tests. Create `internal/routes/endpoints.go` + test. Modify `cmd/routeflow/main.go`. Create `testdata/golden/shop.json`.

**Interfaces:**
- Produces:
  ```go
  // model
  func Slug(method, path string) string                    // D6
  func AssignIDs(eps []Endpoint)                           // sort by (Path, Method), set ID, add -2/-3 on clash
  func CRUD(method, path string) (op, resource string)     // §4.5
  func WriteJSON(path string, out *Output) error           // json.MarshalIndent(out, "", "  ") + "\n"
  // routes
  func Endpoints(p *load.Program, regs []Reg) []model.Endpoint // Phase 2 replaces prefix logic here
  ```
- CRUD: POST→Create, GET→Read, PUT/PATCH→Update, DELETE→Delete, else "". Resource = first path segment after skipping `api`, `v\d+`, and params (`:x`, `{x}`, `*x`).
- `Handler` field = `types.ExprString(reg.Handler)`; `Middleware` = ExprString of `RouteMW`; `Registered` = `RelPos(reg.Call.Pos())`.
- Golden test: `cmd/routeflow/golden_test.go` with `var update = flag.Bool("update", false, ...)`; runs `run` into `t.TempDir()`, compares `routeflow.json` with `testdata/golden/shop.json`.

- [ ] Step 1: Tests:
  ```go
  TestSlug:            Slug("PUT","/api/v1/users/:id") == "put-api-v1-users-id"; Slug("GET","/x/{id}") == "get-x-id"
  TestSlugCollision:   two endpoints that slug the same → IDs "get-a-b", "get-a-b-2" (stable order)
  TestCRUD:            ("PUT","/api/v1/users/:id") → ("Update","users"); ("GET","/healthz") → ("Read","healthz")
  TestGoldenShop:      byte-equal to testdata/golden/shop.json (run once with -update, review the file by hand)
  TestDeterministic:   two runs → identical bytes
  ```
- [ ] Step 2: Implement; `run` writes `<out>/routeflow.json`.
- [ ] Step 3: Commit `feat: write routeflow.json for direct routes`.
