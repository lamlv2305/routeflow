// Package chiapi registers a few routes on a chi router.
package chiapi

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type item struct{ Name string }

func Logger(next http.Handler) http.Handler { return next }
func Admin(next http.Handler) http.Handler  { return next }
func Audit(next http.Handler) http.Handler  { return next }
func Auth(next http.Handler) http.Handler   { return next }

// Register builds a chi router with a few routes.
func Register() http.Handler {
	r := chi.NewRouter()
	r.Use(Logger)
	r.Get("/chi/items/{id}", getItem)
	r.Route("/chi/admin", func(r chi.Router) {
		r.Use(Admin)
		r.With(Audit).Post("/items", createItem)
	})
	r.Group(func(r chi.Router) {
		r.Use(Auth)
		r.Method("DELETE", "/chi/items/{id}", http.HandlerFunc(deleteItem))
	})
	sub := chi.NewRouter()
	sub.HandleFunc("/ping", ping)
	r.Mount("/chi/sub", sub)
	return r
}

func getItem(w http.ResponseWriter, r *http.Request) {
	_ = json.NewEncoder(w).Encode(item{Name: chi.URLParam(r, "id")})
}

func createItem(w http.ResponseWriter, r *http.Request) {
	var in item
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad input", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func deleteItem(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func ping(w http.ResponseWriter, r *http.Request) {}
