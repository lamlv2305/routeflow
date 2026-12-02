package nats_test

import (
	"strings"
	"testing"

	"routeflow/internal/load"
	"routeflow/internal/model"
	"routeflow/internal/routes"
)

func TestConsumers(t *testing.T) {
	p, err := load.Load("../../../testdata/shop", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]model.Endpoint{}
	for _, ep := range routes.DiscoverEntries(p) {
		if ep.Router != "nats" {
			continue
		}
		if strings.Contains(ep.Registered.File, "internal/bus/") {
			t.Errorf("wrapper site reported as a consumer: %s %s", ep.Path, ep.Registered.File)
		}
		got[ep.Path] = ep
	}
	want := map[string]struct {
		topics string
		fn     string
	}{
		"pushers":             {"push.sent", "shop/internal/notify.(*Pusher).dispatch"}, // through a wrapper and a local interface
		"audit.events":        {"audit.events", "shop/internal/notify.Listen$1"},        // library call, closure handler
		"notify.Drain":        {"", "shop/internal/notify.Drain$1"},                     // JetStream Consume
		"notify.Auditor.Loop": {"", "shop/internal/notify.(*Auditor).Loop"},             // two wrappers up, through a literal interface
		"notify.Sender.Run":   {"", "shop/internal/notify.(*Sender).Run"},               // pull loop over a wrapper
	}
	for path, w := range want {
		ep, ok := got[path]
		if !ok {
			t.Errorf("missing consumer %q; got %v", path, keys(got))
			continue
		}
		if strings.Join(ep.Topics, ",") != w.topics || string(ep.Func) != w.fn {
			t.Errorf("%s: topics %v func %s, want %s %s", path, ep.Topics, ep.Func, w.topics, w.fn)
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d nats consumers %v, want %d", len(got), keys(got), len(want))
	}
}

func keys(m map[string]model.Endpoint) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
