# Phase 8 — Bindings, Status Propagation, SQL, Touches/Responses

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Spec:** `docs/specs.md`

Roadmap: `00-roadmap.md` (D9). Uses Phase 7 `expand`.

**Goal:** Make the diagrams "real": `fn(tx)` inside `withTx` expands to the caller's closure, statuses flow through helpers, SQL becomes `VERB tables`, and each endpoint lists Touches and Responses (spec §3.5, §3.7).

**Done when:** golden `PUT /api/v1/users/:id` shows `UpdateUser (UPDATE users)`, Redis `Del`, NATS `Publish`, responses `400, 404, 409, 422, 500, 200 OK · JSON`.

---

### Task 1: Scope chain in expansion

**Files:** Create `internal/expand/scope.go`. Modify `internal/expand/expand.go` + tests.

**Interfaces:**
- Produces:
  ```go
  type Bound struct { Func model.FuncID; Def *Scope; Used *bool } // Def = scope where the closure was written
  type Scope struct {
      Parent *Scope
      Funcs  map[model.ParamRef]Bound
      Ints   map[model.ParamRef]string  // const text
  }
  func (s *Scope) Func(r model.ParamRef) (Bound, bool) // walks Parent
  func (s *Scope) Int(r model.ParamRef) (string, bool)
  ```
- At a call into a callee frame: for each arg i, with `r = ParamRef{callee, i}`: func literal / func value → `Funcs[r] = {ID, caller scope}`; arg names a param `p` (`ArgFact.Param`) → copy `caller.Func(p)` / `caller.Int(p)` into `r`; const int → `Ints[r]`. (Arg facts come from `Call.Closures` and `Call.Args []model.ArgFact` from the roadmap; this task makes the classifier fill `Args` for every kept call.)
- Callback step: look up `scope.Func(*Call.Param)` → expand that func as callee, its frame scope parent = `Bound.Def`. Mark `Used`. Not bound → `Note:"dynamic"`.
- After a call returns: closures passed in and never `Used`, or passed to a callee that was not expanded → go to `After` (spec §3.7).
- Factory (D9): root scope binds `ParamRef{ep.Factory, b.Param}` from each `ep.Bound` entry; the handler literal's frame scope has that root as parent, so a captured `ParamRef{factory, i}` resolves by walking up.

- [ ] Step 1: Fixture: `service.Update` calls `withTx(ctx, s.db, func(tx *sql.Tx) error { return s.repo.UpdateTx(ctx, tx, u) })`; `withTx` calls `fn(tx)` between `BeginTx` and `Commit`.
- [ ] Step 2: Tests: `TestBindingWithTx` (callback step in withTx has a callee frame whose Func is `service.Update$1`); `TestBindingPassThrough` (helper forwards its `fn` param to another helper → still resolves); `TestUnusedClosureAfter` (`errgroup.Go(func…)` → frame in `After`); `TestFactoryBinding`.
- [ ] Step 3: Implement.
- [ ] Step 4: Commit `feat(expand): bind func and int params across calls`.

### Task 2: Status propagation, Touches, Responses

**Files:** Create `internal/expand/summary.go` + test. Modify `routes`/`main` to fill `Endpoint.Touches`, `Endpoint.Responses` from the expanded frame.

**Interfaces:**
- Produces: `func Summarize(f *Frame) (touches []model.Touch, resps []model.Response)`
- Response step with `StatusParam` set → status from `scope.Int(*StatusParam)`, stored on `XStep.Status`.
- Touches: unique `(Kind, System, Op)` in walk order. Responses: unique by status; errors (≥400) ascending first, then 1xx–3xx ascending (matches spec §4.1 example). Label = `"<code> <http.StatusText> · <Method>"` for 2xx (e.g. `200 OK · JSON`), `"<code>"` otherwise. `IsErr = status >= 400`.
- Response with status 0 (unknown) is skipped from Responses but still drawn.

- [ ] Step 1: Tests: `TestStatusThroughHelper` (`writeJSON(w, http.StatusCreated, v)` → 201; named const `http.StatusCreated` resolves because classifier reads `constant` values); `TestResponsesOrder` (`[400 404 409 422 500 "200 OK · JSON"]` for the fixture PUT); `TestTouchesUnique`.
- [ ] Step 2: Implement. Update goldens (JSON + md).
- [ ] Step 3: Commit `feat: propagate statuses and summarize touches and responses`.

### Task 3: SQL extraction

**Files:** Create `internal/classify/sql.go` + test. Modify `internal/classify/classify.go` (sink branch).

**Interfaces:**
- Produces: `func SQLSummary(q string) (summary string, ok bool)`
- Looks like SQL: after trimming leading `--` comment lines and spaces, first word (upper-cased) is one of `SELECT INSERT UPDATE DELETE WITH MERGE UPSERT REPLACE`.
- Tables: identifiers after `FROM`, `JOIN`, `INTO`, `UPDATE` (strip schema quotes, keep `schema.table`), unique, source order. Summary `"<VERB> <t1, t2>"`. For `WITH`, use the verb of the main statement after the CTEs.
- sqlc header `-- name: GetUser :one` → `"GetUser (SELECT users)"`.
- In the sink branch: first const string arg where `SQLSummary` is ok → `Sink.Op = summary`, `Sink.Detail = full SQL`.

- [ ] Step 1: Tests (table-driven): plain select with join → `"SELECT users, orders"`; sqlc header → `"GetUser (SELECT users)"`; `"UPDATE users SET …"` → `"UPDATE users"`; CTE → verb of main statement; `"hello world"` → not ok.
- [ ] Step 2: Fixture: `internal/user/queries.sql.go` sqlc-style consts (`const updateUser = "-- name: UpdateUser :exec\nUPDATE users SET …"`).
- [ ] Step 3: Implement. Update goldens.
- [ ] Step 4: Commit `feat(classify): extract SQL verb and tables`.
