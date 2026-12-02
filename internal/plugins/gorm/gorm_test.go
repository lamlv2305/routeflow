package gorm_test

import (
	"reflect"
	"testing"

	"routeflow/internal/plugins/plugintest"
)

func TestSinks(t *testing.T) {
	var got []string
	for _, s := range plugintest.Sinks(t, "shop/internal/store") {
		if len(s) > 5 && s[:5] == "GORM " {
			got = append(got, s)
		}
	}
	want := []string{"GORM Create", "GORM First"} // Where only builds the query
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
