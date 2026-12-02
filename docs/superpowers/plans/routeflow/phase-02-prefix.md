# Phase 2 — Prefix and Middleware Fixpoint

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Spec:** `docs/specs.md`

Roadmap: `00-roadmap.md`. Uses Phase 1 `Reg`, `Endpoints`.

**Goal:** Full paths and middleware for routes whose router came from `Group()`, `Use()`, struct fields, function params, or `http.StripPrefix` mounts, across files.

**Done when:** golden `shop.json` shows `/api/v1/users/:id` with middleware `RequestID()` → `Auth()`.

---

### Task 1: Router state + fixpoint

**Files:** Create `internal/routes/prefix.go`, `internal/routes/prefix_test.go`. Grow fixture:
- `cmd/api/main.go`: `r := gin.New(); r.Use(RequestID()); api := r.Group("/api/v1", Auth()); app := &App{api: api}; userHandler.Register(app.api.Group("/users"))`
- `internal/user/httpapi/handler.go`: `func (h *Handler) Register(g *gin.RouterGroup) { g.GET("/:id", h.Get); g.PUT("/:id", h.Update); ... }`
- Register the same handler func under two groups once (`/api/v1/users` and `/admin/users`) to prove fan-out.

**Interfaces:**
- Produces:
  ```go
  type Router struct { Prefix string; MW []ast.Expr } // MW outer first
  type State struct { ByObj map[types.Object][]Router }
  func Propagate(p *load.Program) *State                // fixpoint
  func (s *State) Of(pkg *load.Package, e ast.Expr) []Router // routers an expression may hold
  func JoinPath(prefix, p string) string
  ```
- Router-typed expr = its type (after pointer deref) is a named type from any package in `Rules` (`gin.Engine`, `gin.RouterGroup`, `http.ServeMux`).
- Keys in `ByObj`: local/package vars (`Info.Defs/Uses`), struct fields (the `*types.Var` field object from `Info.Selections`), func params (`*types.Var` from the callee signature).

Algorithm:
```
Pre-pass (once): Use[obj] = mw from every `x.Use(mw...)` statement, in source order.
Loop (max 20 passes, then warn):
    next := empty map                       // rebuilt from scratch each pass; reads come from the previous map
    for each assignment / var decl / composite-lit field / call arg:
        next[lhs object (var, field, or callee param i)] ∪= Of(rhs)   // dedupe by (Prefix, MW text)
    for each Handle(p, http.StripPrefix(q, sub)) on router r:
        next[obj(sub)] ∪= {Join(r.Prefix, q), r.MW}
    stop when next equals previous (same keys, same sorted (Prefix, MW text) sets)
Of(e):
    ident/selector with obj → prev[obj], each with Use[obj] appended to MW
    constructor call (gin.New(), http.NewServeMux()) → [{"", nil}]
    call X.Group(p, mw...) → for r in Of(X): {Join(r.Prefix, p), r.MW + mw}
    paren/star/unary & → Of(inner)
```
- `ponytail:` note in code: `Use` is applied no matter its position in the code (gin only applies it to routes added later). Upgrade path: order by statement position inside one func.
- `JoinPath`: `"" + "/x" = "/x"`; `"/api/" + "/x" = "/api/x"`; `"/users" + "" = "/users"`; `"/users" + "/" = "/users/"`.

- [ ] Step 1: Tests:
  ```go
  TestJoinPath                 // the four cases above
  TestPropagateGroupChain      // Of(g) inside Register == [{"/api/v1/users",[RequestID(),Auth()]}, {"/admin/users",[...]}]
  TestPropagateStructField     // app.api resolves through the field
  TestPropagateStripPrefix     // net/http sub mux mounted at "/v2" → route "/v2/items"
  TestPropagateTerminates      // fixture with a cycle a=b; b=a → returns, no panic
  TestPropagateNoDuplicateMW   // RequestID() appears once per endpoint after any number of passes
  ```
- [ ] Step 2: Implement.
- [ ] Step 3: Commit `feat(routes): propagate prefixes and middleware with a fixpoint`.

### Task 2: Use the state in endpoints

**Files:** Modify `internal/routes/endpoints.go` + test. Update golden.

- `Endpoints` now does: for each `Reg`, `rs := state.Of(reg.Pkg, reg.Recv)` (package funcs → `[{"" , nil}]`; empty `rs` → treat as `[{"", nil}]` and warn `unknown router <pos>`), one `Endpoint` per router: `Path = JoinPath(r.Prefix, reg.Path)`, `Middleware = text(r.MW) + text(reg.RouteMW)`.

- [ ] Step 1: Tests: `TestEndpointsFanOut` (handler registered under two groups → 2 endpoints, distinct IDs); `TestGoldenShop` updated (`-update`, review the diff by hand: `/api/v1/users/:id`, middleware `RequestID()`, `Auth()`).
- [ ] Step 2: Implement.
- [ ] Step 3: Commit `feat(routes): apply prefixes and middleware to endpoints`.
