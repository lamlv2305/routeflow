# Phase 10 — echo, chi, fiber, gorilla/mux

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Spec:** `docs/specs.md`

Roadmap: `00-roadmap.md` (D3, D4, D14). Uses Phase 1 `Rule`, Phase 2 `Propagate`, Phase 5 input/response rules.

**Goal:** Same endpoint quality for the other four routers in spec §2.

**Done when:** each router fixture produces the expected endpoint list in its own golden JSON.

Each task below has the same shape:
1. Stub module at `testdata/stubs/<lib>` with the real import path; only the API used.
2. Small fixture package `testdata/shop/internal/routers/<lib>/` registering 3 routes (one in a group/sub-router with middleware, one with a param, one handler that binds input and returns a status).
3. Rows in `Rules`; context input/response methods in the classifier.
4. Tests: `TestDiscover<Lib>` (method, full path, middleware), `TestClassify<Lib>Context` (input + response with status). Golden updated.
5. Commit `feat(routes): support <lib>`.

### Task 1: echo (`github.com/labstack/echo/v4`)
- Rules: `Echo` and `Group` × `GET POST PUT DELETE PATCH HEAD OPTIONS` with PathArg 0, **HandlerArg 1** (middleware come after the handler, spec §3.2); `Add` (MethodArg 0, PathArg 1, HandlerArg 2).
- Prefix: `e.Group("/x", mw...)`, `g.Use(mw)`.
- Context: input `Bind Param QueryParam FormValue`; response `JSON String NoContent Blob` on `echo.Context` (an interface — match by named type).

### Task 2: chi (`github.com/go-chi/chi/v5`)
- Rules: `Mux` and the `Router` interface × `Get Post Put Delete Patch Head Options`; `Method` (MethodArg 0, PathArg 1, HandlerArg 2); `Handle`/`HandleFunc` (any method).
- Router-typed now includes the interface `chi.Router`; methods called on an interface value match by the interface's package path.
- Prefix: `r.Route("/x", func(r chi.Router){…})` → the literal's param gets `Join(prefix, "/x")`; `r.Group(func(r chi.Router){…})` → same prefix, own middleware; `r.With(mw).Get(…)` → inline middleware; `r.Mount("/x", sub)` → `sub` gets prefix `/x`.
- Input: `chi.URLParam(r, "id")`.

### Task 3: fiber (`github.com/gofiber/fiber/v2`)
- Rules: `App` and `Group` (and `Router` interface) × `Get Post Put Delete Patch Head Options All`, PathArg 0, HandlerArg -1 (middleware before handler, like gin).
- Prefix: `app.Group("/x", mw...)`, `Use`.
- Context `*fiber.Ctx`: input `BodyParser Params Query`; response `JSON SendStatus Status SendString` (`c.Status(404).JSON(x)` → status from the inner `Status` call).

### Task 4: gorilla/mux (`github.com/gorilla/mux`)
- Rules: `Router` `HandleFunc`/`Handle` (PathArg 0, HandlerArg 1, Verb "ANY").
- Methods: if the registration is the receiver of a chained `.Methods("GET", "POST")` call, emit one endpoint per verb. Discovery needs the parent call: walk with a stack in `ast.Inspect` or a pre-pass that maps inner call → outer `.Methods` call.
- Prefix: `r.PathPrefix("/x").Subrouter()` → prefix `/x`; `sub.Use(mw)`.
- Input: `mux.Vars(r)`.
