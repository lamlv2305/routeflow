package classify

import (
	"strings"
	"sync"
	"testing"

	"routeflow/internal/flow"
	"routeflow/internal/load"
	"routeflow/internal/model"
)

var (
	once  sync.Once
	prog  *load.Program
	funcs map[model.FuncID]*model.Func
)

func shop(t *testing.T) map[model.FuncID]*model.Func {
	t.Helper()
	once.Do(func() {
		p, err := load.Load("../../testdata/shop", nil, "")
		if err != nil {
			t.Fatal(err)
		}
		prog = p
		var roots []model.FuncID
		for id := range p.Funcs {
			roots = append(roots, id)
		}
		funcs = flow.Collect(p, roots, New(p, nil).Classify, nil)
	})
	return funcs
}

// call finds the first call in fn whose text starts with prefix.
func call(t *testing.T, fn model.FuncID, prefix string) *model.Call {
	t.Helper()
	f := shop(t)[fn]
	if f == nil {
		t.Fatalf("func %s missing", fn)
	}
	var found *model.Call
	flow.WalkCalls(f.Body, func(c *model.Call) {
		if found == nil && strings.HasPrefix(c.Text, prefix) {
			found = c
		}
	})
	if found == nil {
		t.Fatalf("no call %q in %s", prefix, fn)
	}
	return found
}

const (
	hUpdate   = "shop/internal/user/httpapi.(*Handler).Update"
	svcUpdate = "shop/internal/user.(*service).Update"
)

func TestClassifyResponse(t *testing.T) {
	c := call(t, hUpdate, "c.JSON(409")
	if c.Kind != model.CallResponse || c.Status != 409 {
		t.Fatalf("%+v", c)
	}
}

func TestClassifyRPCCode(t *testing.T) {
	c := call(t, "shop/internal/user/grpcapi.(*Server).GetUser", "status.Error")
	if c.Kind != model.CallResponse || c.Code != "NotFound" || c.Status != 0 {
		t.Fatalf("grpc: %+v", c)
	}
	c = call(t, "shop/internal/user/connectapi.(*Handler).GetUser", "connect.NewError")
	if c.Kind != model.CallResponse || c.Code != "NotFound" {
		t.Fatalf("connect: %+v", c)
	}
}

func TestClassifyStatusParam(t *testing.T) {
	c := call(t, "shop/internal/platform.WriteJSON", "w.WriteHeader")
	if c.Kind != model.CallResponse || c.StatusParam == nil || *c.StatusParam != (model.ParamRef{Func: "shop/internal/platform.WriteJSON", Index: 1}) {
		t.Fatalf("%+v", c)
	}
}

func TestClassifyInput(t *testing.T) {
	if c := call(t, hUpdate, "c.ShouldBindJSON"); c.Kind != model.CallInput {
		t.Fatalf("%+v", c)
	}
}

func TestClassifySink(t *testing.T) {
	c := call(t, svcUpdate, "s.cache.Del")
	if c.Kind != model.CallSink || c.Sink.System != "Redis" || c.Sink.Op != "Del" {
		t.Fatalf("%+v", c)
	}
	c = call(t, "shop/internal/user.(*service).Update$2", "s.nc.Publish")
	if c.Kind != model.CallSink || c.Sink.System != "NATS" {
		t.Fatalf("%+v", c)
	}
}

func TestClassifyModule(t *testing.T) {
	if c := call(t, hUpdate, "toDTO"); c.Kind != model.CallModule || c.Callee != "shop/internal/user/httpapi.toDTO" {
		t.Fatalf("%+v", c)
	}
}

func TestClassifyInterface(t *testing.T) {
	if c := call(t, svcUpdate, "s.notify.Send"); c.Kind != model.CallInterface {
		t.Fatalf("%+v", c)
	}
}

func TestClassifyCallback(t *testing.T) {
	c := call(t, "shop/internal/platform.WithTx", "fn(tx)")
	if c.Kind != model.CallCallback || *c.Param != (model.ParamRef{Func: "shop/internal/platform.WithTx", Index: 2}) {
		t.Fatalf("%+v", c)
	}
}

func TestClassifyClosure(t *testing.T) {
	c := call(t, svcUpdate, "g.Go")
	if c.Kind != model.CallClosure || len(c.Closures) != 1 || c.Closures[0].Func != "shop/internal/user.(*service).Update$2" {
		t.Fatalf("%+v", c)
	}
}

func TestClassifySQL(t *testing.T) {
	c := call(t, "shop/internal/user.(*pgRepo).UpdateTx", "tx.ExecContext")
	if c.Sink.Op != "UpdateUser (UPDATE users)" || !strings.Contains(c.Sink.Detail, "UPDATE users SET") {
		t.Fatalf("%+v", c.Sink)
	}
}

func TestClassifyDropsNoise(t *testing.T) {
	f := shop(t)["shop/internal/user.(*pgRepo).Get"]
	flow.WalkCalls(f.Body, func(c *model.Call) {
		if strings.Contains(c.Text, "Scan") || strings.HasPrefix(c.Text, "errors.Is") {
			t.Fatalf("noise kept: %s", c.Text)
		}
	})
}

func TestClassifyEchoContext(t *testing.T) {
	const fn = "shop/internal/routers/echo.createItem"
	if c := call(t, fn, "c.Bind"); c.Kind != model.CallInput {
		t.Fatalf("%+v", c)
	}
	if c := call(t, fn, "c.JSON"); c.Kind != model.CallResponse || c.Status != 201 {
		t.Fatalf("%+v", c)
	}
}

func TestClassifyChiContext(t *testing.T) {
	if c := call(t, "shop/internal/routers/chi.getItem", "chi.URLParam"); c.Kind != model.CallInput {
		t.Fatalf("%+v", c)
	}
	const fn = "shop/internal/routers/chi.createItem"
	if c := call(t, fn, "json.NewDecoder(r.Body).Decode"); c.Kind != model.CallInput {
		t.Fatalf("%+v", c)
	}
	if c := call(t, fn, "w.WriteHeader"); c.Kind != model.CallResponse || c.Status != 201 {
		t.Fatalf("%+v", c)
	}
}

func TestClassifyFiberContext(t *testing.T) {
	const fn = "shop/internal/routers/fiber.createItem"
	if c := call(t, fn, "c.BodyParser"); c.Kind != model.CallInput {
		t.Fatalf("%+v", c)
	}
	if c := call(t, fn, "c.SendStatus"); c.Kind != model.CallResponse || c.Status != 400 {
		t.Fatalf("%+v", c)
	}
	if c := call(t, fn, "c.Status(fiber.StatusCreated).JSON"); c.Kind != model.CallResponse || c.Status != 201 {
		t.Fatalf("%+v", c)
	}
}

func TestClassifyGorillaContext(t *testing.T) {
	if c := call(t, "shop/internal/routers/gorilla.getItem", "mux.Vars"); c.Kind != model.CallInput {
		t.Fatalf("%+v", c)
	}
	const fn = "shop/internal/routers/gorilla.saveItem"
	if c := call(t, fn, "json.NewDecoder(r.Body).Decode"); c.Kind != model.CallInput {
		t.Fatalf("%+v", c)
	}
	if c := call(t, fn, "w.WriteHeader"); c.Kind != model.CallResponse || c.Status != 201 {
		t.Fatalf("%+v", c)
	}
}

func TestLayer(t *testing.T) {
	cases := [][3]string{
		{"Handler", "shop/x", "handler"}, {"pgRepo", "shop/x", "repository"}, {"", "shop/internal/user", "domain"},
		{"", "shop/internal/user/httpapi", "handler"}, {"service", "shop/x", "service"}, {"RedisCache", "x", "adapter"},
	}
	for _, c := range cases {
		if got := Layer(c[0], c[1]); got != c[2] {
			t.Errorf("Layer(%q,%q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

func TestSQLSummary(t *testing.T) {
	cases := map[string]string{
		"SELECT * FROM users u JOIN orders o ON o.uid = u.id":                                         "SELECT users, orders",
		"-- name: GetUser :one\nSELECT id FROM users WHERE id=$1":                                     "GetUser (SELECT users)",
		"UPDATE users SET name = $1":                                                                  "UPDATE users",
		"WITH recent AS (SELECT * FROM orders) DELETE FROM carts WHERE id IN (SELECT id FROM recent)": "DELETE orders, carts",
		"insert into public.audit (x) values (1)":                                                     "INSERT public.audit",
	}
	for q, want := range cases {
		if got, ok := SQLSummary(q); !ok || got != want {
			t.Errorf("SQLSummary(%q) = %q, want %q", q, got, want)
		}
	}
	if _, ok := SQLSummary("hello world"); ok {
		t.Error("plain text treated as SQL")
	}
}
