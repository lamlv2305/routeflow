# Phase 6 — Interface Resolution (CHA, Mocks, Decorators)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Spec:** `docs/specs.md`

Roadmap: `00-roadmap.md` (`Target`, D8). Uses Phase 5 interface calls.

**Goal:** For each interface call, find the implementations in the module, drop mocks, and turn decorator chains into one path (spec §3.6).

**Done when:** golden shows `s.repo.Get` → one `Target` (pgRepo) with `Decorators` [loggingRepo], and no `MockRepo`.

---

### Task 1: Fixture

Grow fixture: `internal/user/repo_logging.go` (`type loggingRepo struct{ next Repo; log *slog.Logger }` implementing `Repo`), `internal/user/mocks/repo.go` (`type MockRepo struct{}` implementing `Repo`), `internal/user/repo_fake_test.go` is **not** needed (test files are not loaded). Add a second core impl for a different interface (`Notifier`: `emailNotifier`, `smsNotifier`) to test fan-out.

- [ ] Step 1: `go build ./...` in fixture passes. Commit `test: add decorator, mock and multi-impl cases`.

### Task 2: Implementations

**Files:** Create `internal/resolve/cha.go`, `internal/resolve/cha_test.go`. Modify `cmd/routeflow/main.go` (`-include-mocks` → `Config.IncludeMocks`).

**Interfaces:**
- Produces:
  ```go
  type Options struct { IncludeMocks bool }
  func Targets(p *load.Program, iface *types.Named, method string, opt Options) []model.Target
  func Hook(p *load.Program, cls *classify.Classifier, opt Options) flow.Resolve // sets Call.Targets; passed to flow.Collect
  ```
- Candidates: every non-interface named type declared in a main-module package (package scope only; skip generic types with a `ponytail:` note) where `types.Implements(T, iface) || types.Implements(types.NewPointer(T), iface)`.
- Method ID: `types.LookupFieldOrMethod(ptr-or-T, true, pkg, method)` → `FuncIDOf`. Promoted methods resolve to the embedded type's method.
- Mock filter (unless `IncludeMocks`): type name prefix `Mock Fake Stub`; file name prefix `mock_`; file path contains `/mocks/` or `testutil`.
- Decorator: underlying struct has a field whose type is `types.Identical` to the interface. Core = non-decorators.
- Result: one `Target` per core impl, `Decorators` = decorator method IDs sorted by `(File, Line)` (D8), `Alt = len(cores) > 1`. If there are decorators but no core → treat decorators as cores.
- `Hook` gets the interface and method name per call from Phase 5's `(*classify.Classifier).IfaceOf`. Because `Collect` calls it as each func is built, one worklist pass also builds the impl funcs it reaches.

- [ ] Step 1: Tests:
  ```go
  TestTargetsDecorator  // Repo.Get → 1 target pgRepo.Get, Decorators [loggingRepo.Get], Alt false
  TestTargetsNoMocks    // MockRepo absent
  TestTargetsWithMocks  // IncludeMocks → MockRepo present
  TestTargetsFanOut     // Notifier.Send → 2 targets, both Alt true
  TestTargetsPointerRecv// impl with pointer receivers is found
  ```
- [ ] Step 2: Implement. Update golden.
- [ ] Step 3: Commit `feat(resolve): resolve interface calls with CHA and decorator chains`.
