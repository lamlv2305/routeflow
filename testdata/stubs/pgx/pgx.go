// Package pgx is a minimal stand-in used by routeflow tests.
package pgx

type Row interface{ Scan(dest ...any) error }

type Rows interface {
	Next() bool
	Scan(dest ...any) error
	Close()
}
