package routes

import (
	"reflect"
	"strings"
	"testing"

	"routeflow/internal/model"
)

func TestEntries(t *testing.T) {
	_, eps := shop(t)
	got := map[model.FuncID]model.Endpoint{}
	for _, e := range eps {
		if (e.Kind == "consumer" || e.Kind == "job") && !strings.Contains(e.Registered.File, "internal/notify/") && !strings.Contains(e.Registered.File, "internal/stream/") { // those have plugin tests
			got[e.Func] = e
		}
	}
	want := []model.Endpoint{
		{Kind: "consumer", Router: "kafka", Func: "shop/internal/events.(*mailer).ConsumeClaim",
			Topics: []string{"shop.order.created", "shop.order.paid"}},
		{Kind: "job", Router: "gocron", Func: "shop/internal/events.(*cleanup).Run", Schedule: []string{"cron */5 * * * *"}},
		{Kind: "job", Router: "gocron", Func: "shop/internal/events.Schedule$1", Schedule: []string{"every 1m0s"}},
	}
	for _, w := range want {
		e, ok := got[w.Func]
		if !ok {
			t.Errorf("missing %s %s; got %v", w.Kind, w.Func, got)
			continue
		}
		if e.Kind != w.Kind || e.Router != w.Router || e.Group != w.Group || e.Doc != w.Doc ||
			!reflect.DeepEqual(e.Topics, w.Topics) || !reflect.DeepEqual(e.Schedule, w.Schedule) || (w.Path != "" && e.Path != w.Path) {
			t.Errorf("%s:\n got %+v\nwant %+v", w.Func, e, w)
		}
	}
	if len(got) != len(want) {
		t.Errorf("want %d entries, got %d", len(want), len(got))
	}
}
