# Phase 11 — gRPC and Connect

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Spec:** `docs/specs.md`

Roadmap: `00-roadmap.md` (`Endpoint.Kind`, CRUD for RPC). Uses Phases 1–8.

**Goal:** One endpoint per RPC method for `RegisterXServer(s, impl)` and `NewXHandler(impl)`, skipping methods that only come from `Unimplemented*` (spec §2, §3.2).

**Done when:** golden shows `/shop.user.v1.UserService/GetUser` etc., and the unimplemented RPC is missing.

---

### Task 1: Stubs + generated-style code

**Files:**
- `testdata/stubs/grpc` (`module google.golang.org/grpc`): `Server`, `NewServer`, `ServiceDesc{ServiceName string; …}`, `ClientConnInterface{Invoke(...)}`, sub-packages `codes` (`NotFound`, `InvalidArgument`, …) and `status` (`Error`, `Errorf`).
- `testdata/stubs/connect` (`module connectrpc.com/connect`): `NewError(code, err)`, `Code` consts, `Request[T]`, `Response[T]`, `Handler` option type.
- `testdata/shop/gen/userv1/user_grpc.pb.go` (hand-written in protoc-gen-go-grpc shape): `UserServiceServer` interface (`GetUser`, `CreateUser`, `DeleteUser`, `mustEmbedUnimplementedUserServiceServer()`), `UnimplementedUserServiceServer` with all methods, `UserService_ServiceDesc = grpc.ServiceDesc{ServiceName: "shop.user.v1.UserService", …}`, `RegisterUserServiceServer(s grpc.ServiceRegistrar, srv UserServiceServer)`.
- `testdata/shop/gen/userv1/userv1connect/user.connect.go`: `UserServiceGetUserProcedure = "/shop.user.v1.UserService/GetUser"` consts, `NewUserServiceHandler(svc UserServiceHandler, opts ...connect.HandlerOption) (string, http.Handler)`.
- `testdata/shop/internal/user/grpcapi/server.go`: impl embeds `UnimplementedUserServiceServer`, implements `GetUser` and `CreateUser` only (so `DeleteUser` must be skipped).

- [ ] Step 1: Fixture builds. Commit `test: add grpc and connect fixtures`.

### Task 2: Discovery

**Files:** Create `internal/routes/rpc.go`, `internal/routes/rpc_test.go`.

**Interfaces:**
- Produces: `func DiscoverRPC(p *load.Program) []model.Endpoint` (merged into the endpoint list before `AssignIDs`).
- gRPC: a call to a main-module func named `Register*Server` whose 2nd param is a main-module interface `*Server`. For each exported interface method: find the impl method via `types.LookupFieldOrMethod` on the arg's type. Skip if the found method's receiver type name starts with `Unimplemented` (promoted from embedding). Path = `"/" + ServiceName + "/" + Method`; `ServiceName` = string const in the `*_ServiceDesc` composite literal of the same package; fallback = interface name without `Server`. `Kind:"grpc"`, `Router:"grpc"`, `Method:"RPC"`.
- Connect: a call to `New*Handler` in a package whose path ends in `connect`, arg 0 implements a `*Handler` interface. Path from the matching `*Procedure` const; else same fallback. `Kind:"connect"`. If the result goes into `mux.Handle(path, h)`, don't also emit an HTTP endpoint for it (skip net/http regs whose handler arg comes from a `New*Handler` connect call).
- CRUD: name prefix `Create|Add|Insert` → Create, `Get|List|Find|Search` → Read, `Update|Set|Patch` → Update, `Delete|Remove` → Delete. Resource = rest of the name, lower-cased, plural not changed (`GetUser` → `user`).

- [ ] Step 1: Tests: `TestRPCEndpoints` (paths `/shop.user.v1.UserService/GetUser`, `/…/CreateUser`; `DeleteUser` absent); `TestConnectEndpoints`; `TestConnectNotDoubleCounted`; `TestRPCCRUD`.
- [ ] Step 2: Implement.
- [ ] Step 3: Commit `feat(routes): discover gRPC and Connect endpoints`.

### Task 3: RPC input/response

**Files:** Modify `internal/classify/classify.go` + test.
- Response: `status.Error/Errorf(codes.X, …)` and `connect.NewError(connect.CodeX, …)` → `Kind:"response"`, `Status:0`, `Call.Code = "NotFound"` (selector name of arg 0). `Summarize` turns it into `Response{Label:"NotFound", IsErr:true}`. A non-error `return` in the top frame of an RPC endpoint → `Response{Label:"OK"}`.
- Input: the request param is shown as an input note on the handler frame (sequence `Note over Server: req *GetUserRequest`).
- [ ] Step 1: Tests: `TestRPCStatusResponse` (Responses has `NotFound` IsErr, `OK`).
- [ ] Step 2: Implement. Update goldens.
- [ ] Step 3: Commit `feat(classify): map gRPC and Connect status codes to responses`.
