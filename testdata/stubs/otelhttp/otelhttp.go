// Package otelhttp is a minimal stand-in used by routeflow tests.
package otelhttp

import "net/http"

func NewHandler(h http.Handler, operation string) http.Handler { return h }
