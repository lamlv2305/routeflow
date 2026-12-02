# Phase 5 — Call Classification, Sinks, Layers

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Spec:** `docs/specs.md`

Roadmap: `00-roadmap.md` (`Call`, `CallKind`, `Sink`, D13). Uses Phase 4 `Classifier`.

**Goal:** Tag each call as module / interface / callback / closure / sink / input / response / dynamic, or drop it (spec §3.5). Set layer and component per func (spec §4.4).

**Done when:** golden `shop.json` shows Redis `Del` and NATS `Publish` as sinks, `c.ShouldBindJSON` as input, `c.JSON(200, …)` as response with `Status:200`.

---

### Task 1: Stand-in libs + fixture service layer

**Files:** Create `testdata/stubs/redis` (`module github.com/redis/go-redis/v9`: `Client`, `NewClient`, `(*Client).Get/Set/Del` returning `*StringCmd`/`*IntCmd` with `Result()`/`Err()`/`Val()`), `testdata/stubs/nats` (`module github.com/nats-io/nats.go`: `Conn`, `(*Conn).Publish(subj string, data []byte) error`). Add `replace` lines to `testdata/shop/go.mod`.
Grow fixture: `internal/user/service.go` (`type Service interface{…}`, `type service struct{repo Repo; cache *redis.Client; nc *nats.Conn}`), `internal/user/repo.go` (`type Repo interface`, `type pgRepo struct{db *sql.DB}` using `db.QueryRowContext(ctx, getUser, id)` and `.Scan`), `internal/platform/tx.go` (`func withTx(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error`), `internal/platform/httpx.go` (`func writeJSON(w http.ResponseWriter, code int, v any)`). Add stub `testdata/stubs/errgroup` (`module golang.org/x/sync`, package `errgroup`: `Group`, `(*Group).Go(func() error)`, `Wait() error`) and use it once in the service.

- [ ] Step 1: `cd testdata/shop && go build ./...` passes.
- [ ] Step 2: Commit `test: add redis and nats stand-ins and service layer to fixture`.

### Task 2: Sink rule table

**Files:** Create `internal/classify/sinks.go`, `internal/classify/sinks_test.go`.

**Interfaces:**
- Produces:
  ```go
  type SinkRule struct { Prefix, Kind, System string; Recv, Methods []string } // empty Recv/Methods = any
  var DefaultSinks []SinkRule
  func ParseSinkFlag(s string) (SinkRule, error) // "prefix=kind:Name"
  func MatchSink(rules []SinkRule, fn *types.Func) (*model.Sink, bool)
  ```
- Rules: longest `Prefix` wins. Match on `fn.Pkg().Path()` with prefix + `/` boundary.
  | Prefix | Kind | System | Limits |
  |---|---|---|---|
  | `database/sql` | db | SQL DB | |
  | `github.com/jackc/pgx` | db | Postgres | |
  | `gorm.io/gorm` | db | GORM | Methods: `Find First Last Take Create Save Update Updates Delete Exec Raw Count Pluck Scan`… only on `*DB` finishers |
  | `github.com/jmoiron/sqlx` | db | SQL DB | |
  | `github.com/uptrace/bun` | db | SQL DB | |
  | `entgo.io/ent` | db | Ent | |
  | `go.mongodb.org/mongo-driver` | db | MongoDB | |
  | `github.com/redis/go-redis`, `github.com/go-redis/redis` | cache | Redis | |
  | `github.com/redis/rueidis` | cache | Redis | |
  | `github.com/bradfitz/gomemcache` | cache | Memcache | |
  | `github.com/nats-io/nats.go` | mq | NATS | |
  | `github.com/segmentio/kafka-go`, `github.com/IBM/sarama`, `github.com/Shopify/sarama`, `github.com/twmb/franz-go` | mq | Kafka | |
  | `github.com/rabbitmq/amqp091-go`, `github.com/streadway/amqp` | mq | AMQP | |
  | `net/http` | http | HTTP | Recv `Client` or none; Methods `Do Get Post PostForm Head` |
  | `google.golang.org/grpc` | rpc | gRPC | Methods `Invoke NewStream` |
  | `connectrpc.com/connect` | rpc | Connect | Methods prefix `Call` |
  | `github.com/aws/aws-sdk-go-v2/service/` | by service: `dynamodb`→db, `sqs sns kinesis eventbridge`→mq, `s3`→storage, else aws | `AWS <svc>` | |
  | `github.com/restatedev/sdk-go`, `go.temporal.io/sdk` | workflow | Restate / Temporal | |
- Noise (return no match): method names `Scan Next Close Err Result Val`; recv type names `Rows Row Result` or ending in `Cmd`.
- `Sink.Op` = method name. `-sink` rules go first so they win ties.

- [ ] Step 1: Tests: `TestMatchRedisDel` (Kind cache, System Redis, Op Del); `TestNoiseResult` (`(*StringCmd).Result` → no match); `TestHTTPGetIsSink` (`net/http.Get` → http); `TestHTTPHandleFuncNotSink`; `TestParseSinkFlag` (`"github.com/acme/queue=mq:AcmeQ"`); `TestCustomSinkWins`.
- [ ] Step 2: Implement.
- [ ] Step 3: Commit `feat(classify): add sink rule table`.

### Task 3: Classifier

**Files:** Create `internal/classify/classify.go`, `internal/classify/classify_test.go`, `internal/classify/layer.go` + test. Modify `cmd/routeflow/main.go` (add `-sink` repeatable flag to `Config.Sinks []string`).

**Interfaces:**
- Consumes: `flow.Classifier`, `MatchSink`.
- Produces:
  ```go
  type Classifier struct { /* program, rules, iface side map */ }
  func New(p *load.Program, sinks []SinkRule) *Classifier
  func (c *Classifier) Classify(pkg *load.Package, fn *load.FuncNode, call *ast.CallExpr) *model.Call // method value fits flow.Classifier
  func (c *Classifier) IfaceOf(call *model.Call) (iface *types.Named, method string)                 // for Phase 6
  func Layer(recv, pkgPath string) string
  func Component(fn *model.Func) string // "user.Service" (pkg name + recv) or pkg name
  ```

Order of checks (first hit wins):
1. **Response** — router context methods (`gin.Context` `JSON Status String XML Data Redirect AbortWithStatus AbortWithStatusJSON IndentedJSON`), `net/http.Error`, `http.ResponseWriter` `WriteHeader Write`, `(*encoding/json.Encoder).Encode` whose receiver is `json.NewEncoder(x)` with `x` an `http.ResponseWriter`. `Status` = first const int arg in 100–599; else if that arg is an ident of an int param of the enclosing func **or of any outer func it is nested in** → `StatusParam = &ParamRef{owner FuncID, index}`.
2. **Input** — router context `Bind* ShouldBind* Param Query DefaultQuery PostForm FormFile GetHeader`; `*http.Request` `PathValue FormValue ParseForm ParseMultipartForm`, `r.URL.Query()`; `(*json.Decoder).Decode` whose receiver is `json.NewDecoder(r.Body)`; any method on `github.com/go-playground/validator` types.
3. **Sink** — `MatchSink`.
4. **Module** — static callee with `FuncOf(fn) != nil` and not an interface method → `Callee`.
5. **Interface** — method whose receiver is an interface type declared in the main module (`Targets` filled in Phase 6).
6. **Callback** — `call.Fun` is an ident bound to a func-typed param of the enclosing func or an outer func → `Param = &ParamRef{owner, index}`.
7. **Closure** — external callee (none of the above) with at least one func literal arg → kept, `Kind:"closure"`.
8. **Dynamic** — call through a func-typed struct field, map element, or local var (spec §7).
9. Else `nil` (drop, D13).
- For every kept call, `Closures` = args that are func literals or main-module func values (`ArgFunc{Arg, Func}`).

Layer (§4.4): suffix of `recv` first: `Handler|Controller|Server|API` → handler; `Service|UseCase|App` → service; `Repo|Store|Queries|DB` → repository; `Client|Gateway|Publisher|Cache` → adapter. Then same suffixes against the last path segment / package name (`httpapi`, `handlers`, `repository`, …). Else domain.

- [ ] Step 1: Tests (shop fixture, look up calls by `Text` prefix):
  ```go
  TestClassifyResponse     // c.JSON(200, …) → response, Status 200
  TestClassifyStatusParam  // writeJSON(w, code, v) body: w.WriteHeader(code) → StatusParam {platform.writeJSON, 1}
  TestClassifyInput        // c.ShouldBindJSON(&req) → input
  TestClassifySink         // s.cache.Del(ctx, k) → sink Redis Del; s.nc.Publish → sink NATS
  TestClassifyModule       // toDTO(u) → module, Callee set
  TestClassifyInterface    // s.repo.Get(…) → interface
  TestClassifyCallback     // fn(tx) inside withTx → callback, Param {platform.withTx, 2}
  TestClassifyClosure      // g.Go(func() error{…}) with errgroup stub → closure, Closures len 1
  TestClassifyDropsStrings // strings.ToLower(x) → nil
  TestLayer                // ("Handler","…/httpapi")→handler; ("pgRepo","…")→repository; ("", "…/user")→domain
  ```
- [ ] Step 2: Implement; `main` sets `Layer`/`Component` on each func after `flow.Collect` (`classify` imports `flow`, so `flow` must never import `classify`); wire into `main`. Update golden.
- [ ] Step 3: Commit `feat(classify): classify calls and layers`.
