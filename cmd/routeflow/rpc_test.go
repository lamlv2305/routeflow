package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"routeflow/internal/model"
)

func TestRPCStatusResponse(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(runShop(t), "routeflow.json"))
	if err != nil {
		t.Fatal(err)
	}
	var out model.Output
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, ep := range out.Endpoints {
		if ep.Kind == "http" || ep.Path != "/shop.user.v1.UserService/GetUser" {
			continue
		}
		seen[ep.Kind] = true
		var notFound, ok bool
		for _, r := range ep.Responses {
			notFound = notFound || r.Label == "NotFound" && r.IsErr
			ok = ok || r.Label == "OK" && !r.IsErr
		}
		if !notFound || !ok {
			t.Errorf("%s GetUser responses = %+v, want NotFound (err) and OK", ep.Kind, ep.Responses)
		}
	}
	if !seen["grpc"] || !seen["connect"] {
		t.Fatalf("GetUser endpoints missing: %v", seen)
	}
}
