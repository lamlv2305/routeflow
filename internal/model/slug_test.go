package model

import "testing"

func TestSlug(t *testing.T) {
	cases := map[[2]string]string{
		{"PUT", "/api/v1/users/:id"}: "put-api-v1-users-id",
		{"GET", "/x/{id}"}:           "get-x-id",
		{"GET", "/files/{p...}"}:     "get-files-p",
	}
	for in, want := range cases {
		if got := Slug(in[0], in[1]); got != want {
			t.Errorf("Slug(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestSlugCollision(t *testing.T) {
	eps := []Endpoint{{Method: "GET", Path: "/a-b"}, {Method: "GET", Path: "/a/b"}}
	AssignIDs(eps)
	if eps[0].ID != "get-a-b" || eps[1].ID != "get-a-b-2" {
		t.Fatalf("ids = %q %q", eps[0].ID, eps[1].ID)
	}
}

func TestCRUD(t *testing.T) {
	if op, res := CRUD("PUT", "/api/v1/users/:id"); op != "Update" || res != "users" {
		t.Fatal(op, res)
	}
	if op, res := CRUD("GET", "/healthz"); op != "Read" || res != "healthz" {
		t.Fatal(op, res)
	}
}
