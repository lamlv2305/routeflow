package routes

import (
	"strings"
	"testing"

	"routeflow/internal/model"
)

func rpcEps(t *testing.T, kind string) map[string]model.Endpoint {
	t.Helper()
	_, eps := shop(t)
	out := map[string]model.Endpoint{}
	for _, e := range eps {
		if e.Kind == kind {
			out[e.Path] = e
		}
	}
	return out
}

func TestRPCEndpoints(t *testing.T) {
	eps := rpcEps(t, "grpc")
	for path, fn := range map[string]model.FuncID{
		"/shop.user.v1.UserService/GetUser":    "shop/internal/user/grpcapi.(*Server).GetUser",
		"/shop.user.v1.UserService/CreateUser": "shop/internal/user/grpcapi.(*Server).CreateUser",
	} {
		e, ok := eps[path]
		if !ok {
			t.Fatalf("grpc %s missing; got %v", path, eps)
		}
		if e.Func != fn || e.Method != "RPC" || e.Router != "grpc" {
			t.Errorf("%s: got %+v", path, e)
		}
	}
	if _, ok := eps["/shop.user.v1.UserService/DeleteUser"]; ok {
		t.Error("DeleteUser comes only from Unimplemented and must be skipped")
	}
	if len(eps) != 2 {
		t.Errorf("want 2 grpc endpoints, got %d", len(eps))
	}
}

func TestConnectEndpoints(t *testing.T) {
	eps := rpcEps(t, "connect")
	e, ok := eps["/shop.user.v1.UserService/GetUser"]
	if !ok || e.Func != "shop/internal/user/connectapi.(*Handler).GetUser" || e.Router != "connect" {
		t.Fatalf("connect GetUser: %+v", e)
	}
	if _, ok := eps["/shop.user.v1.UserService/CreateUser"]; !ok {
		t.Error("connect CreateUser missing")
	}
	if _, ok := eps["/shop.user.v1.UserService/DeleteUser"]; ok {
		t.Error("connect DeleteUser must be skipped")
	}
}

func TestConnectNotDoubleCounted(t *testing.T) {
	p, eps := shop(t)
	for _, e := range eps {
		if e.Kind == "http" && (strings.HasPrefix(e.Path, "/shop.user.v1") || strings.Contains(e.Handler, "NewUserServiceHandler")) {
			t.Errorf("connect handler also listed as http endpoint: %+v", e)
		}
	}
	for _, w := range p.Warnings {
		if strings.Contains(w, "NewUserServiceHandler") || strings.Contains(w, "cmd/api/main.go") {
			t.Errorf("unexpected warning: %s", w)
		}
	}
}

func TestRPCCRUD(t *testing.T) {
	cases := [][3]string{
		{"GetUser", "Read", "user"},
		{"CreateUser", "Create", "user"},
		{"DeleteUser", "Delete", "user"},
		{"ListOrders", "Read", "orders"},
		{"SetUserName", "Update", "username"},
		{"Ping", "", ""},
	}
	for _, c := range cases {
		if op, res := RPCCRUD(c[0]); op != c[1] || res != c[2] {
			t.Errorf("RPCCRUD(%s) = %s, %s; want %s, %s", c[0], op, res, c[1], c[2])
		}
	}
	e := rpcEps(t, "grpc")["/shop.user.v1.UserService/CreateUser"]
	if e.CRUD != "Create" || e.Resource != "user" {
		t.Errorf("endpoint CRUD: %s %s", e.CRUD, e.Resource)
	}
}
