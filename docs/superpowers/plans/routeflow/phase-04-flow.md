# Phase 4 — Flow Model per Function

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Spec:** `docs/specs.md`

Roadmap: `00-roadmap.md` (`Step`, `Case`, `Func`). Uses Phase 3 `FuncNode`.

**Goal:** Turn each func body into a `[]model.Step` tree that keeps only the structure that matters (spec §3.4). Which calls are "interesting" comes from a classifier passed in; Phase 5 supplies the real one.

**Done when:** `routeflow.json` has a `Funcs` map with step trees for every func reachable from a handler.

---

### Task 1: Step builder

**Files:** Create `internal/flow/build.go`, `internal/flow/build_test.go`, `internal/flow/testdata/src/f/f.go` (small, standalone package loaded with `load.Load`; its own `go.mod`).

**Interfaces:**
- Produces:
  ```go
  // Classify returns nil to drop the call.
  type Classifier func(pkg *load.Package, fn *load.FuncNode, call *ast.CallExpr) *model.Call
  func Build(p *load.Program, fn *load.FuncNode, cls Classifier) *model.Func
  func Text(e ast.Expr) string // types.ExprString, call args cut to 60 chars with "…"
  ```

Rules (spec §3.4):
- **Evaluation order:** visit call args before the call itself (post-order). `c.JSON(200, toDTO(u))` → `[toDTO, JSON]`. Func literal bodies are **not** walked; they are separate `FuncNode`s.
- **Assign:** the outermost call on the RHS of `=`/`:=`/`var` gets `Assign` = LHS text (`"u, err"`).
- **If:** calls in `Init` and `Cond` become call steps *before* the `if` step. `Cond` = `"<init> ⇒ <cond>"` when there is an init, else cond text. `else if` → `Else` holds one nested `if` step.
- **Switch / TypeSwitch / Select:** tag/assign calls come first. `Case.Label` = joined case expr text, `"default"` for default.
- **For / Range:** `Kind:"loop"`, `Cond` = cond text or `"range <x>"`, `Body` = steps.
- **Return:** calls inside results come first. `Values` = results text. `IsErr` = last result type of the enclosing func is `error` and the last result expr is not the ident `nil`.
- **Go / Defer:** `Body` = steps of the call; for `go func(){…}()` the literal body *is* walked here (it runs inline from this func's view).
- **Panic:** call to builtin `panic` → `Kind:"panic"`, `Values` = arg text.
- **Pruning:** drop an `if`/`loop`/`switch` whose `Then`, `Else`, `Body` and every case are all empty after pruning. Keep any `return`.
- `break`/`continue`/`goto`/labels ignored (spec §7).
- **Leaf:** no step anywhere in the tree with `Kind:"call"` and no `IsErr` return.
- Fill `Func` metadata: `Name`, `Pkg`, `Recv`, `Pos`, `EndLine`, `Params` (`IsFunc` = underlying `*types.Signature`, `IsInt` = basic int kinds), `Results`. `Layer`/`Component` are left empty (Phase 5).

- [ ] Step 1: Tests with a fake classifier that keeps every call whose callee name starts with an upper-case letter:
  ```go
  TestEvalOrder          // c.JSON(200, ToDTO(u)) → steps[0].Call.Text starts "ToDTO", steps[1] "c.JSON"
  TestAssign             // u, err := Svc.Get(ctx) → Assign "u, err"
  TestIfInit             // if x := F(); x == nil {...} → call step F, then if with Cond "x := F() ⇒ x == nil"
  TestErrReturn          // return nil, err → IsErr; return u, nil → !IsErr; return ErrNotFound → IsErr
  TestSwitchErrorsIs     // switch { case errors.Is(err, ErrX): ... } → 2 Cases, labels kept
  TestPruneEmptyIf       // if debug { x++ } → no step
  TestGoLiteral          // go func(){ Work() }() → go step, Body[0].Call.Text "Work()"
  TestLiteralNotWalked   // withTx(ctx, func(tx) error { Inner() }) → no "Inner" step in this func
  TestLeaf               // func add(a,b int) int { return a+b } → Leaf
  ```
- [ ] Step 2: Implement.
- [ ] Step 3: Commit `feat(flow): build step trees from function bodies`.

### Task 2: Reachable funcs into Output

**Files:** Create `internal/flow/collect.go` + test. Modify `cmd/routeflow/main.go`.

**Interfaces:**
- Produces:
  ```go
  // Resolve is called on each interface call right after its func is built, before the worklist reads Targets.
  type Resolve func(call *model.Call)
  func Collect(p *load.Program, roots []model.FuncID, cls Classifier, resolve Resolve) map[model.FuncID]*model.Func // resolve may be nil
  ```
- Worklist from roots (endpoint `Func` and `Factory`). Follow `Call.Callee`, `Call.Targets[].Func`, `Call.Targets[].Decorators`, `Call.Closures[].Func`, `Binding.Func`, and `FuncNode`s of literals inside each func. Visit each ID once.
- Until Phase 5, `main` passes a classifier that keeps only calls with a main-module static callee (`Kind:"module"`, `Callee` set).

- [ ] Step 1: Tests: `TestCollectReachable` (shop: handler → service func present; an unused func absent); golden updated.
- [ ] Step 2: Implement.
- [ ] Step 3: Commit `feat(flow): collect funcs reachable from endpoints`.
