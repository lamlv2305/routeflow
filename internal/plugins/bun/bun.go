// Package bun marks bun calls as database I/O (github.com/uptrace/bun).
package bun

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "github.com/uptrace/bun", Tested: false,
	Sinks: []rules.Sink{
		{Prefix: "github.com/uptrace/bun", Kind: "db", System: "SQL DB"},
	},
}
