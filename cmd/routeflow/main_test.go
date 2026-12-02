package main

import (
	"bytes"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestParseFlagsDefaults(t *testing.T) {
	c, err := parseFlags(nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.Dir != "." || c.Out != "routeflow-out" || !reflect.DeepEqual(c.Patterns, []string{"./..."}) {
		t.Fatalf("%+v", c)
	}
}

func TestRunShop(t *testing.T) {
	var out bytes.Buffer
	cfg := Config{Dir: "../../testdata/shop", Out: t.TempDir(), Patterns: []string{"./..."}}
	if err := run(cfg, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "loaded ") {
		t.Fatalf("stdout = %q", out.String())
	}
}
