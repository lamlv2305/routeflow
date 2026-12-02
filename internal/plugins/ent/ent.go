// Package ent marks ent calls as database I/O (entgo.io/ent).
package ent

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "entgo.io/ent", Tested: false,
	Sinks: []rules.Sink{
		{Prefix: "entgo.io/ent", Kind: "db", System: "Ent"},
	},
}
