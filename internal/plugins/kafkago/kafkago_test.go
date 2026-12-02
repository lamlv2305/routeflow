package kafkago_test

import (
	"strings"
	"testing"

	"routeflow/internal/plugins/plugintest"
)

func TestSinks(t *testing.T) {
	got := strings.Join(plugintest.Sinks(t, "shop/internal/stream"), "|")
	if !strings.Contains(got, "Kafka WriteMessages audit.log") { // topic from the kafka.Message literal, not ctx
		t.Errorf("missing WriteMessages audit.log in %s", got)
	}
}

func TestConsumer(t *testing.T) {
	ep, ok := plugintest.Entries(t, "kafka")["stream.TailAudit"]
	if !ok {
		t.Fatalf("no read-loop consumer: %v", plugintest.Entries(t, "kafka"))
	}
	if ep.Func != "shop/internal/stream.TailAudit" {
		t.Errorf("handler %s, want stream.TailAudit", ep.Func)
	}
}
