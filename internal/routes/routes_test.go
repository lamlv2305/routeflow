package routes

import (
	"go/types"
	"strings"
	"sync"
	"testing"

	"routeflow/internal/load"
	"routeflow/internal/model"
)

var (
	shopOnce sync.Once
	shopProg *load.Program
	shopEps  []model.Endpoint
)

func shop(t *testing.T) (*load.Program, []model.Endpoint) {
	t.Helper()
	shopOnce.Do(func() {
		p, err := load.Load("../../testdata/shop", nil, "")
		if err != nil {
			t.Fatal(err)
		}
		shopProg = p
		shopEps = Endpoints(p, Propagate(p), Discover(p))
	})
	return shopProg, shopEps
}

func find(t *testing.T, method, path string) model.Endpoint {
	t.Helper()
	_, eps := shop(t)
	for _, e := range eps {
		if e.Method == method && e.Path == path {
			return e
		}
	}
	t.Fatalf("endpoint %s %s not found", method, path)
	return model.Endpoint{}
}

func lookupImported(t *testing.T, pkgPath, name string) *types.Func {
	p, _ := shop(t)
	for _, pkg := range p.Pkgs {
		for _, imp := range pkg.Types.Imports() {
			if imp.Path() == pkgPath {
				if fn, ok := imp.Scope().Lookup(name).(*types.Func); ok {
					return fn
				}
			}
		}
	}
	t.Fatalf("%s.%s not found", pkgPath, name)
	return nil
}

func TestMatchIgnoresHTTPGet(t *testing.T) {
	if _, ok := Match(lookupImported(t, "net/http", "Get")); ok {
		t.Fatal("http.Get matched as a route")
	}
	if r, ok := Match(lookupImported(t, "net/http", "HandleFunc")); !ok || r.Router != "nethttp" {
		t.Fatal("http.HandleFunc not matched")
	}
}

func TestMatchGinViaEngine(t *testing.T) {
	newFn := lookupImported(t, "github.com/gin-gonic/gin", "New")
	eng := newFn.Type().(*types.Signature).Results().At(0).Type()
	obj, _, _ := types.LookupFieldOrMethod(eng, true, nil, "GET")
	if r, ok := Match(obj.(*types.Func)); !ok || r.Router != "gin" || r.Verb != "GET" {
		t.Fatal("Engine.GET not matched")
	}
}

func TestJoinPath(t *testing.T) {
	cases := [][3]string{{"", "/x", "/x"}, {"/api/", "/x", "/api/x"}, {"/users", "", "/users"}, {"/users", "/", "/users/"}}
	for _, c := range cases {
		if got := JoinPath(c[0], c[1]); got != c[2] {
			t.Errorf("JoinPath(%q,%q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

func TestDiscoverNetHTTPPattern(t *testing.T) {
	e := find(t, "GET", "/healthz")
	if e.Router != "nethttp" || e.Func != "shop/internal/health.healthz" {
		t.Fatalf("%+v", e)
	}
}

func TestDiscoverNamedConst(t *testing.T) { find(t, "ANY", "/status") }

func TestDiscoverServeHTTPHandler(t *testing.T) {
	if e := find(t, "ANY", "/metrics"); e.Func != "shop/internal/health.Metrics.ServeHTTP" {
		t.Fatal(e.Func)
	}
}

func TestDiscoverSkipsNonConst(t *testing.T) {
	p, eps := shop(t)
	for _, e := range eps {
		if strings.HasSuffix(e.Path, "/dyn") {
			t.Fatal("non-constant path registered")
		}
	}
	found := false
	for _, w := range p.Warnings {
		found = found || strings.Contains(w, "non-constant path dynPath")
	}
	if !found {
		t.Fatal("no warning for dynPath")
	}
}

func TestPropagateGroupChain(t *testing.T) {
	e := find(t, "GET", "/api/v1/users/:id")
	if strings.Join(e.Middleware, ",") != "RequestID(),Auth()" {
		t.Fatalf("middleware = %v", e.Middleware)
	}
	e = find(t, "POST", "/api/v1/users")
	if strings.Join(e.Middleware, ",") != "RequestID(),Auth(),Audit()" {
		t.Fatalf("middleware = %v", e.Middleware)
	}
}

func TestEndpointsFanOut(t *testing.T) {
	a, b := find(t, "GET", "/api/v1/users/:id"), find(t, "GET", "/admin/users/:id")
	if a.ID == b.ID || a.Func != b.Func {
		t.Fatalf("%s %s", a.ID, b.ID)
	}
	if strings.Join(b.Middleware, ",") != "RequestID()" {
		t.Fatalf("admin middleware = %v", b.Middleware)
	}
}

func TestPropagateStripPrefix(t *testing.T) {
	find(t, "GET", "/v2/items/{id}")
	_, eps := shop(t)
	for _, e := range eps {
		if e.Path == "/items/{id}" || e.Path == "/v2/" {
			t.Fatalf("unexpected endpoint %s", e.Path)
		}
	}
}

func TestPropagateNoDuplicateMW(t *testing.T) {
	_, eps := shop(t)
	for _, e := range eps {
		seen := map[string]bool{}
		for _, m := range e.Middleware {
			if seen[m] {
				t.Fatalf("%s: duplicate middleware %v", e.Path, e.Middleware)
			}
			seen[m] = true
		}
	}
}

func TestResolveMethodValue(t *testing.T) {
	if e := find(t, "GET", "/api/v1/users/:id"); e.Func != "shop/internal/user/httpapi.(*Handler).Get" {
		t.Fatal(e.Func)
	}
}

func TestResolveFreeFunc(t *testing.T) {
	if e := find(t, "DELETE", "/api/v1/orders/:id"); e.Func != "shop/internal/order/httpapi.CancelOrder" {
		t.Fatal(e.Func)
	}
}

func TestResolveLiteral(t *testing.T) {
	if e := find(t, "GET", "/api/v1/orders/latest"); e.Func != "shop/internal/order/httpapi.Register$1" {
		t.Fatal(e.Func)
	}
}

func TestResolveConversion(t *testing.T) {
	if e := find(t, "GET", "/orders/export"); e.Func != "shop/internal/order/httpapi.export" {
		t.Fatal(e.Func)
	}
}

func TestResolveFactory(t *testing.T) {
	e := find(t, "POST", "/api/v1/orders")
	if e.Func != "shop/internal/order/httpapi.placeOrder$1" || e.Factory != "shop/internal/order/httpapi.placeOrder" || len(e.Bound) != 0 {
		t.Fatalf("%+v", e)
	}
}

func TestResolveWrapper(t *testing.T) {
	if e := find(t, "GET", "/orders/traced"); e.Func != "shop/internal/order/httpapi.export" {
		t.Fatal(e.Func)
	}
}

func TestDiscoverEcho(t *testing.T) {
	e := find(t, "POST", "/echo/admin/items")
	if e.Router != "echo" || e.Func != "shop/internal/routers/echo.createItem" || strings.Join(e.Middleware, ",") != "Logger,Admin,Audit" {
		t.Fatalf("%+v", e)
	}
	if e := find(t, "GET", "/echo/items/:id"); strings.Join(e.Middleware, ",") != "Logger" {
		t.Fatalf("%+v", e)
	}
	find(t, "DELETE", "/echo/items/:id")
}

func TestDiscoverChi(t *testing.T) {
	e := find(t, "POST", "/chi/admin/items")
	if e.Router != "chi" || e.Func != "shop/internal/routers/chi.createItem" || strings.Join(e.Middleware, ",") != "Logger,Admin,Audit" {
		t.Fatalf("%+v", e)
	}
	if e := find(t, "GET", "/chi/items/{id}"); strings.Join(e.Middleware, ",") != "Logger" {
		t.Fatalf("%+v", e)
	}
	if e := find(t, "DELETE", "/chi/items/{id}"); strings.Join(e.Middleware, ",") != "Logger,Auth" || e.Func != "shop/internal/routers/chi.deleteItem" {
		t.Fatalf("%+v", e)
	}
	if e := find(t, "ANY", "/chi/sub/ping"); strings.Join(e.Middleware, ",") != "Logger" {
		t.Fatalf("%+v", e)
	}
	_, eps := shop(t)
	for _, e := range eps {
		if e.Path == "/ping" {
			t.Fatal("mounted chi router also served at its bare root")
		}
	}
}

func TestDiscoverFiber(t *testing.T) {
	e := find(t, "POST", "/fiber/admin/items")
	if e.Router != "fiber" || e.Func != "shop/internal/routers/fiber.createItem" || strings.Join(e.Middleware, ",") != "Logger,Admin,Audit" {
		t.Fatalf("%+v", e)
	}
	if e := find(t, "GET", "/fiber/items/:id"); strings.Join(e.Middleware, ",") != "Logger" {
		t.Fatalf("%+v", e)
	}
	find(t, "ANY", "/fiber/ping")
}

func TestDiscoverGorilla(t *testing.T) {
	for _, m := range []string{"POST", "PUT"} {
		e := find(t, m, "/gorilla/admin/items")
		if e.Router != "gorilla" || e.Func != "shop/internal/routers/gorilla.saveItem" || strings.Join(e.Middleware, ",") != "Logger,Admin" {
			t.Fatalf("%+v", e)
		}
	}
	if e := find(t, "GET", "/gorilla/items/{id}"); strings.Join(e.Middleware, ",") != "Logger" {
		t.Fatalf("%+v", e)
	}
	find(t, "ANY", "/gorilla/ping")
	_, eps := shop(t)
	for _, e := range eps {
		if e.Method == "ANY" && strings.HasPrefix(e.Path, "/gorilla/items") {
			t.Fatalf("unexpected %s %s", e.Method, e.Path)
		}
	}
}

func TestResolveUnresolved(t *testing.T) {
	if e := find(t, "PUT", "/api/v1/orders/:id"); e.Func != "" {
		t.Fatal(e.Func)
	}
}

func TestChainedRoutes(t *testing.T) {
	// r.Group("/hooks").Use(Auth()).POST("/deposit", Deposit).POST("/withdrawal", Withdrawal)
	for path, fn := range map[string]string{"/hooks/deposit": "shop/cmd/api.Deposit", "/hooks/withdrawal": "shop/cmd/api.Withdrawal"} {
		ep := find(t, "POST", path)
		if string(ep.Func) != fn {
			t.Errorf("%s: func %s, want %s", path, ep.Func, fn)
		}
		if strings.Join(ep.Middleware, ",") != "RequestID(),Auth()" { // r.Use(RequestID()) then the chained Use(Auth())
			t.Errorf("%s: middleware %v", path, ep.Middleware)
		}
	}
}
