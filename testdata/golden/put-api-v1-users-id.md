# `PUT /api/v1/users/:id`

| | |
|---|---|
| Handler | `h.Update` |
| Defined at | `internal/user/httpapi/handler.go:40` |
| Registered at | `internal/user/httpapi/handler.go:20` (gin) |
| CRUD | Update · resource `users` |
| Middleware | `RequestID()` → `Auth()` |
| Touches | SQL DB: `BeginTx`, `UpdateUser (UPDATE users)`, `Rollback`, `Commit` · Redis: `Del` · NATS: `Publish` |
| Responses | `400`, `404`, `409`, `422`, `500`, `200 OK · JSON` |

## Summary

```mermaid
flowchart LR
  client(["PUT /api/v1/users/:id"]):::ok
  n1["Update<br/>httpapi.Handler"]:::handler
  n2["Update<br/>user.service"]:::service
  n3[("Redis: Del")]:::sink
  n4>"NATS: Publish"]:::sink
  n5["WithTx<br/>platform"]:::domain
  n6[("SQL DB: BeginTx")]:::sink
  n7[("SQL DB: Rollback")]:::sink
  n8[("SQL DB: Commit")]:::sink
  n9["UpdateTx<br/>user.pgRepo"]:::repository
  n10[("SQL DB: UpdateUser (UPDATE users)")]:::sink
  resp(["400 · 404 · 409 · 422 · 500 · 200 OK · JSON"]):::ok
  classDef handler fill:#dbe4ff,stroke:#4263eb,color:#1c2b6b
  classDef service fill:#d3f9d8,stroke:#2b8a3e,color:#1b4332
  classDef repository fill:#fff3bf,stroke:#e67700,color:#5c3d00
  classDef adapter fill:#f3d9fa,stroke:#9c36b5,color:#4a1259
  classDef domain fill:#f1f3f5,stroke:#868e96,color:#343a40
  classDef ok fill:#d3f9d8,stroke:#2b8a3e,color:#1b4332
  classDef warn fill:#fff3bf,stroke:#e67700,color:#5c3d00
  classDef bad fill:#ffe3e3,stroke:#c92a2a,color:#5c0000
  classDef sink fill:#e7f5ff,stroke:#1971c2,color:#0b3a66
  classDef note fill:#f1f3f5,stroke:#adb5bd,color:#495057,stroke-dasharray:3 3
  client --> n1
  n2 --- n3
  n2 --- n4
  n5 --- n6
  n5 --- n7
  n5 --- n8
  n9 --- n10
  n5 --> n9
  n2 --> n5
  n1 --> n2
  n1 -.-> resp
```

## Summary sequence

```mermaid
sequenceDiagram
  actor Client
  participant P1 as httpapi.Handler
  participant P2 as user.service
  participant P3 as Redis
  participant P4 as NATS
  participant P5 as platform
  participant P6 as SQL DB
  participant P7 as user.pgRepo
  Client->>+P1: PUT /api/v1/users/:id
  P1->>+P2: Update
  P2->>P3: Del
  P2->>P4: Publish
  P2->>+P5: WithTx
  P5->>P6: BeginTx
  P5->>P6: Rollback
  P5->>P6: Commit
  P5->>+P7: UpdateTx
  P7->>P6: UpdateUser (UPDATE users)
  P7--x-P5: result / err
  P5--x-P2: result / err
  P2--x-P1: result / err
  P1-->>-Client: 400 · 404 · 409 · 422 · 500 · 200 OK · JSON
```

## Flowchart

```mermaid
flowchart TD
  start(["PUT /api/v1/users/:id"]):::ok
  subgraph sg1["httpapi.Handler.Update"]
    n1[/"err = c.ShouldBindJSON(&u)"/]
    n2{"err := c.ShouldBindJSON(&u) ⇒ err != nil"}
    n3(["400 JSON"]):::warn
    n4(["return"])
    n5[/"u.ID = c.Param(#quot;id#quot;)"/]
    n6{{"err = h.svc.Update(context.Background(), u)"}}
    n36{"switch"}
    n37(["404 JSON"]):::warn
    n38(["409 JSON"]):::warn
    n39(["422 JSON"]):::warn
    n40(["500 JSON"]):::bad
    n41["toDTO(u)"]
    n42(["200 JSON"]):::ok
  end
  subgraph sg2["user.service.Update"]
    n7{"u.Name == #quot;#quot;"}
    n8(["return ErrInvalid"]):::bad
    n9["err = platform.WithTx(ctx, s.db, (func(tx *sql.Tx) error literal))"]
    n28{"err != nil"}
    n29(["return err"]):::bad
    n30[("Redis: Del")]:::sink
    n31["g.Go((func() error literal))"]
    n34{{"_ = s.notify.Send(ctx, u.ID)"}}
    n35(["return g.Wait()"])
  end
  subgraph sg3["platform.WithTx"]
    n10[("SQL DB: BeginTx")]:::sink
    n11{"err != nil"}
    n12(["return err"]):::bad
    n13["err = fn(tx)"]
    n23{"err := fn(tx) ⇒ err != nil"}
    n24[("SQL DB: Rollback")]:::sink
    n25(["return err"]):::bad
    n26[("SQL DB: Commit")]:::sink
    n27(["return tx.Commit()"])
  end
  subgraph sg4["user.func literal"]
    n14{{"s.repo.UpdateTx(ctx, tx, u)"}}
    n15["user.loggingRepo.UpdateTx (decorator)"]:::note
    n22(["return s.repo.UpdateTx(ctx, tx, u)"])
  end
  subgraph sg5["user.pgRepo.UpdateTx"]
    n16[("SQL DB: UpdateUser (UPDATE users)")]:::sink
    n17{"err != nil"}
    n18(["return err"]):::bad
    n19{"n, _ := res.RowsAffected() ⇒ n == 0"}
    n20(["return ErrNotFound"]):::bad
    n21(["return nil"])
  end
  subgraph sg6["user.func literal"]
    n32>"NATS: Publish"]:::sink
    n33(["return s.nc.Publish(#quot;user.updated#quot;, #91;#93;byte(u.ID))"])
  end
  style sg1 fill:#e8f0fe,stroke:#999
  style sg2 fill:#e6f4ea,stroke:#999
  style sg3 fill:#f1f3f4,stroke:#999
  style sg4 fill:#f1f3f4,stroke:#999
  style sg5 fill:#fef7e0,stroke:#999
  style sg6 fill:#f1f3f4,stroke:#999
  classDef ok fill:#d3f9d8,stroke:#2b8a3e,color:#1b4332
  classDef warn fill:#fff3bf,stroke:#e67700,color:#5c3d00
  classDef bad fill:#ffe3e3,stroke:#c92a2a,color:#5c0000
  classDef sink fill:#e7f5ff,stroke:#1971c2,color:#0b3a66
  classDef note fill:#f1f3f5,stroke:#adb5bd,color:#495057,stroke-dasharray:3 3
  start --> n1
  n3 --> n4
  n2 -->|"yes"| n3
  n1 --> n2
  n2 -->|"no"| n5
  n7 -->|"yes"| n8
  n11 -->|"yes"| n12
  n10 --> n11
  n14 --> n15
  n17 -->|"yes"| n18
  n16 --> n17
  n19 -->|"yes"| n20
  n17 -->|"no"| n19
  n19 -->|"no"| n21
  n15 --> n16
  n18 --> n22
  n20 --> n22
  n21 --> n22
  n13 --> n14
  n11 -->|"no"| n13
  n24 --> n25
  n23 -->|"yes"| n24
  n22 --> n23
  n23 -->|"no"| n26
  n26 --> n27
  n9 --> n10
  n7 -->|"no"| n9
  n28 -->|"yes"| n29
  n12 --> n28
  n25 --> n28
  n27 --> n28
  n28 -->|"no"| n30
  n32 --> n33
  n31 -.->|"runs"| n32
  n30 --> n31
  n31 --> n34
  n34 --> n35
  n6 --> n7
  n5 --> n6
  n36 -->|"errors.Is(err, user.ErrNotFound)"| n37
  n36 -->|"errors.Is(err, user.ErrConflict)"| n38
  n36 -->|"errors.Is(err, user.ErrInvalid)"| n39
  n36 -->|"err != nil"| n40
  n41 --> n42
  n36 -->|"default"| n41
  n8 --> n36
  n29 --> n36
  n35 --> n36
```

## Sequence

```mermaid
sequenceDiagram
  actor Client
  participant P1 as httpapi.Handler
  participant P2 as user.service
  participant P3 as platform
  participant P4 as SQL DB
  participant P5 as user.pgRepo
  participant P6 as Redis
  participant P7 as NATS
  participant P8 as user.emailNotifier
  participant P9 as user.smsNotifier
  Client->>+P1: PUT /api/v1/users/:id
  Note over P1: c.ShouldBindJSON(&u)
  opt err := c.ShouldBindJSON(&u) ⇒ err != nil
  P1-->>Client: 400 JSON
  end
  Note over P1: c.Param(#quot;id#quot;)
  P1->>+P2: h.svc.Update(context.Background(), u)
  opt u.Name == #quot;#quot;
  P2--xP1: ErrInvalid
  end
  P2->>+P3: platform.WithTx(ctx, s.db, (func(tx *sql.Tx) error literal))
  P3->>+P4: BeginTx
  P4-->>-P3: result
  opt err != nil
  P3--xP2: err
  end
  P3->>+P5: s.repo.UpdateTx(ctx, tx, u)
  P5->>+P4: UpdateUser (UPDATE users)
  P4-->>-P5: result
  opt err != nil
  P5--xP3: err
  end
  opt n, _ := res.RowsAffected() ⇒ n == 0
  P5--xP3: ErrNotFound
  end
  P5-->>-P3: nil
  opt err := fn(tx) ⇒ err != nil
  P3->>+P4: Rollback
  P4-->>-P3: result
  P3--xP2: err
  end
  P3->>+P4: Commit
  P4-->>-P3: result
  P3-->>-P2: tx.Commit()
  opt err != nil
  P2--xP1: err
  end
  P2->>+P6: Del
  P6-->>-P2: result
  par runs g.Go((func() error literal))
  P2->>+P7: Publish
  P7-->>-P2: result
  end
  P2->>P8: s.notify.Send(ctx, u.ID)
  P2->>P9: s.notify.Send(ctx, u.ID)
  P2-->>-P1: g.Wait()
  alt errors.Is(err, user.ErrNotFound)
  P1-->>Client: 404 JSON
  else errors.Is(err, user.ErrConflict)
  P1-->>Client: 409 JSON
  else errors.Is(err, user.ErrInvalid)
  P1-->>Client: 422 JSON
  else err != nil
  P1-->>Client: 500 JSON
  else default
  P1-->>Client: 200 JSON
  end
  P1-->>-Client: response
```

## Call tree

- `httpapi.Handler.Update`
  - `c.ShouldBindJSON(&u)`
  - *if* `err := c.ShouldBindJSON(&u) ⇒ err != nil`
    - `c.JSON(400, gin.H{…})` — 400
  - `c.Param("id")`
  - `h.svc.Update(context.Background(), u)`
    - `user.service.Update`
      - *if* `u.Name == ""`
        - return `ErrInvalid` (error)
      - `platform.WithTx(ctx, s.db, (func(tx *sql.Tx) error literal))`
        - `platform.WithTx`
          - `db.BeginTx(ctx, nil)` — SQL DB: BeginTx
          - *if* `err != nil`
            - return `err` (error)
          - `fn(tx)`
            - `user.func literal`
              - `s.repo.UpdateTx(ctx, tx, u)`
                - `user.loggingRepo.UpdateTx` (decorator)
                - `user.pgRepo.UpdateTx`
                  - `tx.ExecContext(ctx, updateUser, u.ID, u.Name)` — SQL DB: UpdateUser (UPDATE users)
                  - *if* `err != nil`
                    - return `err` (error)
                  - *if* `n, _ := res.RowsAffected() ⇒ n == 0`
                    - return `ErrNotFound` (error)
          - *if* `err := fn(tx) ⇒ err != nil`
            - `tx.Rollback()` — SQL DB: Rollback
            - return `err` (error)
          - `tx.Commit()` — SQL DB: Commit
      - *if* `err != nil`
        - return `err` (error)
      - `s.cache.Del(ctx, "user:" + u.ID)` — Redis: Del
      - `g.Go((func() error literal))`
        - runs `user.func literal`
          - `s.nc.Publish("user.updated", []byte(u.ID))` — NATS: Publish
      - `s.notify.Send(ctx, u.ID)`
  - *switch* `switch`
    - *case* `errors.Is(err, user.ErrNotFound)`
      - `c.JSON(404, gin.H{…})` — 404
    - *case* `errors.Is(err, user.ErrConflict)`
      - `c.JSON(409, gin.H{…})` — 409
    - *case* `errors.Is(err, user.ErrInvalid)`
      - `c.JSON(422, gin.H{…})` — 422
    - *case* `err != nil`
      - `c.JSON(500, gin.H{…})` — 500
    - *case* `default`
      - `toDTO(u)`
      - `c.JSON(200, toDTO(u))` — 200
