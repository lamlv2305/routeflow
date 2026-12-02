// Package databasesql marks database/sql calls as database I/O.
package databasesql

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "database/sql", Tested: true,
	Sinks: []rules.Sink{
		{Prefix: "database/sql", Kind: "db", System: "SQL DB"},
	},
}
