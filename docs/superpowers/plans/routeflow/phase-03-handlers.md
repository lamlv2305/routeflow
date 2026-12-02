# Phase 3 — Function Index and Handler Resolution

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Spec:** `docs/specs.md`

Roadmap: `00-roadmap.md` (FuncID format, D9). Uses Phase 0–2.

**Goal:** Give every func and func literal in the main module a stable `FuncID`, and point each endpoint at the func that really handles it (spec §3.3).

**Done when:** every shop endpoint has a non-empty `Func` in the golden JSON, and the factory endpoint has `Factory` and `Bound`.

---

### Task 1: Function index

**Files:** Create `internal/load/index.go`, `internal/load/index_test.go`.

**Interfaces:**
- Produces:
  ```go
  type FuncNode struct {
      ID     model.FuncID
      Decl   *ast.FuncDecl   // one of Decl / Lit is set
      Lit    *ast.FuncLit
      Obj    *types.Func     // nil for literals
      Sig    *types.Signature
      Pkg    *Package
      Parent model.FuncID    // enclosing func for literals
  }
  func (p *Program) Index()                                // fills the fields below; Load calls it at the end
  Funcs  map[model.FuncID]*FuncNode                        // new Program fields
  func (p *Program) FuncOf(fn *types.Func) *FuncNode       // nil if not in main module
  func (p *Program) LitNode(lit *ast.FuncLit) *FuncNode
  func FuncIDOf(fn *types.Func) model.FuncID
  ```
- `FuncIDOf`: free func `pkg.Name`; method `pkg.(*T).M` for pointer receivers, `pkg.T.M` for value. Generic receivers drop type params (`pkg.(*List).Push`).
- Literal IDs: `<parent>$<n>`, n counts literals in source order inside the parent (nested literals take the nearest literal as parent). Package-level var literals use parent `pkg.init`.

- [ ] Step 1: Tests: `TestFuncIDMethod` (`shop/internal/user/httpapi.(*Handler).Update`); `TestFuncIDLiteral` (2nd literal in `main` → `shop/cmd/api.main$2`); `TestFuncIDStable` (two Loads → same set of IDs).
- [ ] Step 2: Implement.
- [ ] Step 3: Commit `feat(load): index funcs and literals with stable IDs`.

### Task 2: Handler resolution

**Files:** Create `internal/routes/handler.go`, `internal/routes/handler_test.go`. Grow fixture (`internal/order/httpapi/order.go`):
- method value `h.Get`, free func `CreateUser`, inline literal `func(c *gin.Context){...}`
- `http.HandlerFunc(x)` conversion
- factory `func placeOrder(svc order.Service) gin.HandlerFunc { return func(c *gin.Context){ svc.Place(...) } }` used as `g.POST("/orders", placeOrder(svc))`
- wrapper: stub `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp` with `NewHandler(h http.Handler, op string) http.Handler`; used as `mux.Handle("/x", otelhttp.NewHandler(h, "op"))`

**Interfaces:**
- Consumes: `FuncNode`, `Reg.Handler`.
- Produces:
  ```go
  type Resolved struct { Func model.FuncID; Factory model.FuncID; Bound []model.Binding }
  func ResolveHandler(p *load.Program, pkg *load.Package, e ast.Expr) (Resolved, bool)
  ```

Rules in order (spec §3.3):
1. Paren → inner.
2. Ident/selector naming a `*types.Func` (method value via `Info.Selections` kind `MethodVal`) → `FuncIDOf`.
3. `*ast.FuncLit` → `LitNode(lit).ID`.
4. Type conversion (`Info.Types[call.Fun].IsType()`) → resolve arg 0.
5. Call to a main-module func whose result is func-typed or has `ServeHTTP` → **factory**: scan its body for `return <expr>`; first return expr that resolves (recursive, depth ≤ 3) is the handler. `Factory = callee ID`; `Bound[i]` per call arg: func value/literal → `Func`, constant → `Const` (constant `ExactString`).
6. Any other call (external wrapper) → first arg that resolves.
7. Expression whose type has `ServeHTTP` (e.g. `&Health{}`, a var of named type) → that type's `ServeHTTP` method ID.
8. Else unresolved: `Func=""`, warning `unresolved handler <text> at <pos>`.

- [ ] Step 1: Tests (one per rule, table-driven over fixture endpoints by path):
  ```go
  TestResolveMethodValue  // "/api/v1/users/:id" GET → ".../httpapi.(*Handler).Get"
  TestResolveFreeFunc
  TestResolveLiteral      // Func has "$" suffix
  TestResolveConversion
  TestResolveFactory      // Func = ".../httpapi.placeOrder$1", Factory = ".../httpapi.placeOrder", Bound == []
                          // (svc is an interface value, not func/const → no binding entry)
  TestResolveWrapper      // otelhttp.NewHandler(h,"op") → h's ServeHTTP
  TestResolveUnresolved   // handler from a map lookup → Func "", 1 warning
  ```
- [ ] Step 2: Implement; call from `Endpoints` to fill `Func`, `Factory`, `Bound`. Update golden.
- [ ] Step 3: Commit `feat(routes): resolve handlers including factories and wrappers`.
