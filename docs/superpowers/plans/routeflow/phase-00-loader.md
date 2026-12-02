# Phase 0 — Scaffold, Loader, Fixture Skeleton

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Spec:** `docs/specs.md`

Roadmap: `00-roadmap.md` (read it first: TDD loop, shared types, decisions D1, D2, D12, D14).

**Goal:** Load any Go module into type-checked ASTs (main module from source, deps from export data) with one shared type universe.

**Done when:** `go run ./cmd/routeflow -dir testdata/shop` prints `loaded N packages, 0 warnings`.

---

### Task 1: Module scaffold + fixture skeleton

**Files:**
- Create: `go.mod` (`module routeflow`, `go 1.22`), `cmd/routeflow/main.go`, `internal/model/model.go` (all types from the roadmap, empty bodies are fine)
- Create: `testdata/shop/go.mod` (`module shop`, `go 1.22`, `require github.com/gin-gonic/gin v0.0.0`, `replace github.com/gin-gonic/gin => ../stubs/gin`)
- Create: `testdata/stubs/gin/go.mod` (`module github.com/gin-gonic/gin`), `testdata/stubs/gin/gin.go`
- Create: `testdata/shop/cmd/api/main.go`, `testdata/shop/internal/user/user.go`

Stub gin surface (grow later): `type Engine struct{RouterGroup}`, `type RouterGroup struct{}`, `type HandlerFunc func(*Context)`, `type Context struct{}`, `func New() *Engine`, `func (*RouterGroup) Group(string, ...HandlerFunc) *RouterGroup`, `Use(...HandlerFunc)`, `GET/POST/PUT/DELETE/PATCH/Handle(...)`, `func (*Context) JSON(int, any)`, `ShouldBindJSON(any) error`, `Param(string) string`, `Status(int)`.

- [ ] Step 1: `git init` (skip if the user manages git), add `.gitignore` with `routeflow-out/`.
- [ ] Step 2: Create the files. `main.go` in shop builds a gin engine with one route. Verify: `cd testdata/shop && go build ./...` succeeds.
- [ ] Step 3: Verify the tool module: `go build ./...` at root succeeds; `go list ./...` does not list anything under `testdata/`.
- [ ] Step 4: Commit `chore: scaffold module and shop fixture`.

### Task 2: Loader

**Files:**
- Create: `internal/load/load.go`, `internal/load/load_test.go`
- Create: `testdata/broken/go.mod`, `testdata/broken/a/a.go` (one undefined identifier, one good func)

**Interfaces:**
- Produces:
  ```go
  type Package struct {
      Path  string
      Dir   string
      Files []*ast.File
      Types *types.Package
      Info  *types.Info  // Types, Defs, Uses, Selections, Instances, Implicits, Scopes
  }
  type Program struct {
      Module   string              // main module path
      Root     string              // abs module dir
      Fset     *token.FileSet
      Pkgs     []*Package          // main-module pkgs, go list -deps order
      ByPath   map[string]*Package
      Warnings []string
  }
  func Load(dir string, patterns []string, tags string) (*Program, error)
  func (p *Program) RelPos(pos token.Pos) model.Pos
  ```

Approach:
- Run `go list -e -deps -export -json [-tags T] <patterns>` with `cmd.Dir = dir`. Decode the stream with `json.Decoder` loop. Fields needed: `ImportPath, Dir, GoFiles, CgoFiles, Export, Module{Path,Main}, ImportMap, Error, DepsErrors`.
- Main pkg = `Module != nil && Module.Main`. Others: map `ImportPath → Export`.
- One importer type (D1) implementing `types.ImporterFrom`: `ImportFrom(path, dir, mode)` → apply the importing pkg's `ImportMap` → if checked main pkg, return it → else shared `importer.ForCompiler(fset, "gc", lookup)` where `lookup` opens the `Export` file.
- Type-check main pkgs in list order with `types.Config{Importer: imp, Error: func(err){ warnings = append(...) }}`. Never stop on errors.
- Every warning (here and in later phases) is formatted as `<RelPos file>:<line>: <msg>` so `routeflow.json` goldens don't contain machine paths. Warnings are sorted before output.
- `go list` exit code non-zero with JSON output is not fatal; only a missing `go` binary or empty output is.

- [ ] Step 1: Tests:
  ```go
  func TestLoadShop(t *testing.T)            // Load("../../testdata/shop", {"./..."}, "")
      // len(Warnings)==0; ByPath["shop/internal/user"] != nil; Module=="shop"
  func TestSharedIdentity(t *testing.T)      // type user.User seen from shop/cmd/api Uses ==
      // the object in ByPath["shop/internal/user"].Types.Scope().Lookup("User")
  func TestLoadBrokenPackage(t *testing.T)   // Load("../../testdata/broken", ...)
      // err == nil; len(Warnings) >= 1; Pkgs has "broken/a"; good func still has a Defs entry
  func TestWarningsRelative(t *testing.T)   // broken fixture: every warning starts with "a/a.go:"
  func TestRelPos(t *testing.T)              // RelPos of a decl in user.go == {"internal/user/user.go", N}
  ```
- [ ] Step 2: Implement `Load`, `RelPos`.
- [ ] Step 3: Commit `feat(load): type-check main module from source, deps from export data`.

### Task 3: CLI skeleton

**Files:** Modify `cmd/routeflow/main.go`. Test: `cmd/routeflow/main_test.go`.

**Interfaces:**
- Produces: `type Config struct{ Dir, Out, Tags string; Patterns []string }`, `func parseFlags(args []string) (Config, error)`, `func run(cfg Config, stdout io.Writer) error`.
- Flags now: `-dir` (`.`), `-out` (`routeflow-out`), `-tags` (`""`). Positional args → `Patterns`, default `./...`. Later phases add flags to the same `Config`.

- [ ] Step 1: Tests: `TestParseFlagsDefaults` (Dir ".", Out "routeflow-out", Patterns ["./..."]); `TestRunShop` (`run` on fixture writes `loaded ` to stdout, err nil).
- [ ] Step 2: Implement. Warnings print to stderr as `warning: …`.
- [ ] Step 3: Commit `feat(cli): add routeflow command skeleton`.
