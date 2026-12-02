# shop — endpoints

| Method | Path | Handler | CRUD | Touches |
|---|---|---|---|---|
| POST | [`/admin/users`](endpoints/post-admin-users.md) | `h.Create` | Create |  |
| GET | [`/admin/users/:id`](endpoints/get-admin-users-id.md) | `h.Get` | Read | Redis: `Get` · SQL DB: `GetUser (SELECT users)` |
| PUT | [`/admin/users/:id`](endpoints/put-admin-users-id.md) | `h.Update` | Update | SQL DB: `BeginTx`, `UpdateUser (UPDATE users)`, `Rollback`, `Commit` · Redis: `Del` · NATS: `Publish` |
| POST | [`/api/v1/orders`](endpoints/post-api-v1-orders.md) | `placeOrder(svc)` | Create |  |
| DELETE | [`/api/v1/orders/:id`](endpoints/delete-api-v1-orders-id.md) | `CancelOrder` | Delete |  |
| PUT | [`/api/v1/orders/:id`](endpoints/put-api-v1-orders-id.md) | `handlers["x"]` | Update |  |
| GET | [`/api/v1/orders/latest`](endpoints/get-api-v1-orders-latest.md) | `(func(c *gin.Context) literal)` | Read |  |
| POST | [`/api/v1/users`](endpoints/post-api-v1-users.md) | `h.Create` | Create |  |
| GET | [`/api/v1/users/:id`](endpoints/get-api-v1-users-id.md) | `h.Get` | Read | Redis: `Get` · SQL DB: `GetUser (SELECT users)` |
| PUT | [`/api/v1/users/:id`](endpoints/put-api-v1-users-id.md) | `h.Update` | Update | SQL DB: `BeginTx`, `UpdateUser (UPDATE users)`, `Rollback`, `Commit` · Redis: `Del` · NATS: `Publish` |
| POST | [`/chi/admin/items`](endpoints/post-chi-admin-items.md) | `createItem` | Create |  |
| DELETE | [`/chi/items/{id}`](endpoints/delete-chi-items-id.md) | `http.HandlerFunc(deleteItem)` | Delete |  |
| GET | [`/chi/items/{id}`](endpoints/get-chi-items-id.md) | `getItem` | Read |  |
| ANY | [`/chi/sub/ping`](endpoints/any-chi-sub-ping.md) | `ping` |  |  |
| POST | [`/echo/admin/items`](endpoints/post-echo-admin-items.md) | `createItem` | Create |  |
| DELETE | [`/echo/items/:id`](endpoints/delete-echo-items-id.md) | `deleteItem` | Delete |  |
| GET | [`/echo/items/:id`](endpoints/get-echo-items-id.md) | `getItem` | Read |  |
| POST | [`/fiber/admin/items`](endpoints/post-fiber-admin-items.md) | `createItem` | Create |  |
| GET | [`/fiber/items/:id`](endpoints/get-fiber-items-id.md) | `getItem` | Read |  |
| ANY | [`/fiber/ping`](endpoints/any-fiber-ping.md) | `ping` |  |  |
| POST | [`/gorilla/admin/items`](endpoints/post-gorilla-admin-items.md) | `saveItem` | Create |  |
| PUT | [`/gorilla/admin/items`](endpoints/put-gorilla-admin-items.md) | `saveItem` | Update |  |
| GET | [`/gorilla/items/{id}`](endpoints/get-gorilla-items-id.md) | `getItem` | Read |  |
| ANY | [`/gorilla/ping`](endpoints/any-gorilla-ping.md) | `http.HandlerFunc(ping)` |  |  |
| GET | [`/healthz`](endpoints/get-healthz.md) | `healthz` | Read |  |
| POST | [`/hooks/deposit`](endpoints/post-hooks-deposit.md) | `Deposit` | Create |  |
| POST | [`/hooks/withdrawal`](endpoints/post-hooks-withdrawal.md) | `Withdrawal` | Create |  |
| ANY | [`/metrics`](endpoints/any-metrics.md) | `Metrics{}` |  |  |
| GET | [`/orders/export`](endpoints/get-orders-export.md) | `http.HandlerFunc(export)` | Read |  |
| GET | [`/orders/traced`](endpoints/get-orders-traced.md) | `otelhttp.NewHandler(http.HandlerFunc(export), "export")` | Read |  |
| RPC | [`/shop.user.v1.UserService/CreateUser`](endpoints/rpc-shop-user-v1-userservice-createuser.md) | `grpcapi.New(user.NewService(nil, nil, nil)).CreateUser` | Create | SQL DB: `BeginTx`, `UpdateUser (UPDATE users)`, `Rollback`, `Commit` · Redis: `Del` · NATS: `Publish` |
| RPC | [`/shop.user.v1.UserService/CreateUser`](endpoints/rpc-shop-user-v1-userservice-createuser-2.md) | `connectapi.New(user.NewService(nil, nil, nil)).CreateUser` | Create | SQL DB: `BeginTx`, `UpdateUser (UPDATE users)`, `Rollback`, `Commit` · Redis: `Del` · NATS: `Publish` |
| RPC | [`/shop.user.v1.UserService/GetUser`](endpoints/rpc-shop-user-v1-userservice-getuser.md) | `grpcapi.New(user.NewService(nil, nil, nil)).GetUser` | Read | Redis: `Get` · SQL DB: `GetUser (SELECT users)` |
| RPC | [`/shop.user.v1.UserService/GetUser`](endpoints/rpc-shop-user-v1-userservice-getuser-2.md) | `connectapi.New(user.NewService(nil, nil, nil)).GetUser` | Read | Redis: `Get` · SQL DB: `GetUser (SELECT users)` |
| ANY | [`/status`](endpoints/any-status.md) | `healthz` |  |  |
| GET | [`/v2/items/{id}`](endpoints/get-v2-items-id.md) | `healthz` | Read |  |

## Consumers

| Consumer | Topics | Handler |
|---|---|---|
| [`audit.events`](endpoints/sub-audit-events.md) | audit.events | `notify.Listen$1` |
| [`ledger.entries`](endpoints/sub-ledger-entries.md) | ledger.entries | `&ledgerHandler{…}` |
| [`notify.Auditor.Loop`](endpoints/sub-notify-auditor-loop.md) |  | `notify.Auditor.Loop` |
| [`notify.Drain`](endpoints/sub-notify-drain.md) |  | `notify.Drain$1` |
| [`notify.Sender.Run`](endpoints/sub-notify-sender-run.md) |  | `notify.Sender.Run` |
| [`pushers`](endpoints/sub-pushers.md) | push.sent | `p.dispatch` |
| [`shop.order.created,shop.order.paid`](endpoints/sub-shop-order-created-shop-order-paid.md) | shop.order.created, shop.order.paid | `h` |
| [`stream.TailAudit`](endpoints/sub-stream-tailaudit.md) |  | `stream.TailAudit` |

## Jobs

| Job | Schedule | Handler |
|---|---|---|
| [`events.Schedule$1`](endpoints/job-events-schedule-1.md) | every 1m0s | `(func() literal)` |
| [`events.cleanup`](endpoints/job-events-cleanup.md) | cron */5 * * * * | `t.Run` |

## Topics

| Topic | Publishers | Consumers |
|---|---|---|
| `audit.events` |  | sub-audit-events |
| `ledger.entries` |  | sub-ledger-entries |
| `push.sent` |  | sub-pushers |
| `shop.order.created` | job-events-cleanup | sub-shop-order-created-shop-order-paid |
| `shop.order.paid` | sub-shop-order-created-shop-order-paid | sub-shop-order-created-shop-order-paid |
| `user.updated` | put-admin-users-id, put-api-v1-users-id, rpc-shop-user-v1-userservice-createuser, rpc-shop-user-v1-userservice-createuser-2 |  |

## CRUD matrix

| Resource | C | R | U | D |
|---|---|---|---|---|
| admin | 1 | 1 | 1 |  |
| chi | 1 | 1 |  | 1 |
| echo | 1 | 1 |  | 1 |
| fiber | 1 | 1 |  |  |
| gorilla | 1 | 1 | 1 |  |
| healthz |  | 1 |  |  |
| hooks | 2 |  |  |  |
| items |  | 1 |  |  |
| orders | 1 | 3 | 1 | 1 |
| user | 2 | 2 |  |  |
| users | 1 | 1 | 1 |  |

## Components

```mermaid
flowchart LR
  c1["bus.Conn"] -->|4| c2["NATS"]
  c3["connectapi.Handler"] -->|2| c4["user.service"]
  c5["events"] -->|2| c6["Kafka"]
  c5["events"] -->|1| c7["events.Event"]
  c8["events.cleanup"] -->|1| c5["events"]
  c9["events.mailer"] -->|1| c5["events"]
  c9["events.mailer"] -->|1| c10["userv1.userServiceClient"]
  c11["grpcapi.Server"] -->|2| c4["user.service"]
  c12["httpapi"] -->|1| c13["platform"]
  c14["httpapi.Handler"] -->|2| c12["httpapi"]
  c14["httpapi.Handler"] -->|2| c4["user.service"]
  c15["notify"] -->|1| c2["NATS"]
  c15["notify"] -->|2| c16["notify.Pusher"]
  c17["notify.Auditor"] -->|1| c18["SQL DB"]
  c17["notify.Auditor"] -->|1| c19["notify.Feed"]
  c16["notify.Pusher"] -->|1| c18["SQL DB"]
  c16["notify.Pusher"] -->|1| c3["connectapi.Handler"]
  c16["notify.Pusher"] -->|1| c20["userv1connect.UnimplementedUserServiceHandler"]
  c16["notify.Pusher"] -->|1| c21["userv1connect.userServiceClient"]
  c22["notify.Sender"] -->|1| c18["SQL DB"]
  c22["notify.Sender"] -->|1| c1["bus.Conn"]
  c13["platform"] -->|3| c18["SQL DB"]
  c23["stream"] -->|1| c6["Kafka"]
  c23["stream"] -->|1| c18["SQL DB"]
  c24["stream.ledgerHandler"] -->|1| c18["SQL DB"]
  c25["user"] -->|1| c2["NATS"]
  c25["user"] -->|1| c26["user.pgRepo"]
  c27["user.loggingRepo"] -->|2| c26["user.pgRepo"]
  c26["user.pgRepo"] -->|2| c18["SQL DB"]
  c4["user.service"] -->|2| c28["Redis"]
  c4["user.service"] -->|1| c13["platform"]
  c4["user.service"] -->|1| c29["user.emailNotifier"]
  c4["user.service"] -->|1| c26["user.pgRepo"]
  c4["user.service"] -->|1| c30["user.smsNotifier"]
  c10["userv1.userServiceClient"] -->|1| c31["gRPC"]
  c21["userv1connect.userServiceClient"] -->|1| c32["Connect"]
```
