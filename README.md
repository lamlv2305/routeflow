# routeflow

Static analysis for Go services. It finds every entry point (HTTP routes, gRPC and Connect
methods, message consumers, scheduled jobs), follows each one through the code, and draws
what it touches: databases, caches, queues, other services.

No running app, no tracing, no annotations: it reads the source with `go/types`.

## Run

Needs Go 1.27.

```sh
go run ./cmd/routeflow -dir /path/to/your/module -out out
open out/index.html
```

Output in `out/`:

| File | What |
|---|---|
| `index.html` | Viewer: one page with canvas, service map, trace, sequence and lanes views per entry point, plus topics and a CRUD matrix |
| `README.md`, `endpoints/*.md` | The same as Markdown with Mermaid diagrams (renders on GitHub) |
| `routeflow.json` | Everything found, for other tools |

Useful flags: `-only <path part>` to limit endpoints, `-sink prefix=kind:Name` to mark an
extra package as I/O, `-tags` for build tags. `go run ./cmd/routeflow -h` lists all.

## Supported libraries

Each library is a plugin under `internal/plugins/<name>`, listed in `internal/plugins/plugins.go`.

- **Routers:** net/http, gin, echo, chi, fiber, gorilla/mux, gRPC, Connect
- **Databases:** database/sql, pgx, GORM, sqlx, bun, ent, MongoDB
- **Caches:** go-redis, rueidis, memcache
- **Messaging:** NATS and JetStream, sarama, kafka-go, franz-go, confluent-kafka-go, RabbitMQ
- **Jobs:** gocron v2
- **Other:** AWS SDK v2, Temporal, Restate

Consumers are found through your own wrappers too: a func that passes its handler param on
to a library subscribe call counts as a subscribe call itself.

`Tested: true` on a plugin means the test fixture (`testdata/shop`) uses that library.
The rest are package-prefix rules that have not been checked against real code.

## Add a library

1. Create `internal/plugins/<name>/<name>.go` exporting `var Plugin = rules.Plugin{...}`.
   The fields are documented in `internal/rules/rules.go`: route rules, sinks, consumers,
   jobs, and hooks for cases a table cannot express.
2. Add it to `internal/plugins/plugins.go`.
3. Add a minimal stub of the library under `testdata/stubs/`, use it in `testdata/shop`,
   write a test next to the plugin (see `internal/plugins/nats`), and set `Tested: true`.

## Test

```sh
go test ./...
go test ./cmd/routeflow -run Golden -update   # after an intended output change
```
