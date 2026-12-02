package sarama_test

import (
	"strings"
	"testing"

	"routeflow/internal/plugins/plugintest"
)

func TestSinks(t *testing.T) {
	got := strings.Join(plugintest.Sinks(t, "shop/internal/stream"), "|")
	for _, w := range []string{"Kafka SendMessage ledger.entries", "Kafka Consume"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in %s", w, got)
		}
	}
	for _, no := range []string{"MarkMessage", "Kafka Messages"} {
		if strings.Contains(got, no) {
			t.Errorf("%q is not I/O: %s", no, got)
		}
	}
}

func TestConsumer(t *testing.T) {
	ep, ok := plugintest.Entries(t, "kafka")["ledger.entries"]
	if !ok {
		t.Fatalf("no consumer for ledger.entries: %v", plugintest.Entries(t, "kafka"))
	}
	if ep.Func != "shop/internal/stream.(*ledgerHandler).ConsumeClaim" {
		t.Errorf("handler %s, want (*ledgerHandler).ConsumeClaim", ep.Func)
	}
}
