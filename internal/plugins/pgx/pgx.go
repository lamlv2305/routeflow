// Package pgx marks pgx calls as Postgres I/O (github.com/jackc/pgx).
package pgx

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "github.com/jackc/pgx", Tested: true,
	Sinks: []rules.Sink{
		{Prefix: "github.com/jackc/pgx", Kind: "db", System: "Postgres"},
	},
}
