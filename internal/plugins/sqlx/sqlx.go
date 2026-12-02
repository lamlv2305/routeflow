// Package sqlx marks sqlx calls as database I/O (github.com/jmoiron/sqlx).
package sqlx

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "github.com/jmoiron/sqlx", Tested: false,
	Sinks: []rules.Sink{
		{Prefix: "github.com/jmoiron/sqlx", Kind: "db", System: "SQL DB"},
	},
}
