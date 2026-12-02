// Package gorillaapi registers a few routes on a gorilla/mux router.
package gorillaapi

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type item struct{ Name string }

func Logger(next http.Handler) http.Handler { return next }
func Admin(next http.Handler) http.Handler  { return next }

// Register builds a gorilla/mux router with three routes.
func Register() http.Handler {
	r := mux.NewRouter()
	r.Use(Logger)
	r.HandleFunc("/gorilla/items/{id}", getItem).Methods("GET")
	api := r.PathPrefix("/gorilla/admin").Subrouter()
	api.Use(Admin)
	api.HandleFunc("/items", saveItem).Methods("POST", "PUT")
	r.Handle("/gorilla/ping", http.HandlerFunc(ping))
	return r
}

func getItem(w http.ResponseWriter, r *http.Request) {
	_ = json.NewEncoder(w).Encode(item{Name: mux.Vars(r)["id"]})
}

func saveItem(w http.ResponseWriter, r *http.Request) {
	var in item
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad input", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func ping(w http.ResponseWriter, r *http.Request) {}
