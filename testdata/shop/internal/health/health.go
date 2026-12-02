package health

import "net/http"

const statusPath = "/status"

type Metrics struct{}

func (Metrics) ServeHTTP(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }

func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc(statusPath, healthz)
	http.Handle("/metrics", Metrics{})

	sub := http.NewServeMux()
	sub.HandleFunc("GET /items/{id}", healthz)
	mux.Handle("/v2/", http.StripPrefix("/v2", sub))
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
