package pgx_test

import (
	"reflect"
	"testing"

	"routeflow/internal/plugins/plugintest"
)

func TestSinks(t *testing.T) {
	got := plugintest.Sinks(t, "shop/internal/store")
	want := []string{"Postgres SELECT accounts", "Postgres UPDATE accounts"} // Row.Scan is not a call to the database
	if !reflect.DeepEqual(filter(got, "Postgres"), want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func filter(xs []string, prefix string) []string {
	var out []string
	for _, x := range xs {
		if len(x) > len(prefix) && x[:len(prefix)] == prefix {
			out = append(out, x)
		}
	}
	return out
}
