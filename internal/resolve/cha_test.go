package resolve

import (
	"go/types"
	"testing"

	"routeflow/internal/load"
	"routeflow/internal/model"
)

func targets(t *testing.T, iface, method string, opt Options) []model.Target {
	t.Helper()
	p, err := load.Load("../../testdata/shop", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	named := p.ByPath["shop/internal/user"].Types.Scope().Lookup(iface).Type().(*types.Named)
	return Targets(p, named, method, opt)
}

func TestTargetsDecorator(t *testing.T) {
	ts := targets(t, "Repo", "Get", Options{})
	if len(ts) != 1 || ts[0].Func != "shop/internal/user.(*pgRepo).Get" || ts[0].Alt ||
		len(ts[0].Decorators) != 1 || ts[0].Decorators[0] != "shop/internal/user.(*loggingRepo).Get" {
		t.Fatalf("%+v", ts)
	}
}

func TestTargetsWithMocks(t *testing.T) {
	ts := targets(t, "Repo", "Get", Options{IncludeMocks: true})
	if len(ts) != 2 || ts[0].Func != "shop/internal/user/mocks.MockRepo.Get" && ts[1].Func != "shop/internal/user/mocks.MockRepo.Get" {
		t.Fatalf("%+v", ts)
	}
}

func TestTargetsFanOut(t *testing.T) {
	ts := targets(t, "Notifier", "Send", Options{})
	if len(ts) != 2 || !ts[0].Alt || !ts[1].Alt {
		t.Fatalf("%+v", ts)
	}
	// smsNotifier has a pointer receiver.
	found := false
	for _, x := range ts {
		found = found || x.Func == "shop/internal/user.(*smsNotifier).Send"
	}
	if !found {
		t.Fatal("pointer-receiver impl missing")
	}
}
