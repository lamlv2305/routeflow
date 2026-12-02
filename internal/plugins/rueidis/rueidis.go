// Package rueidis marks rueidis calls as cache I/O (github.com/redis/rueidis).
package rueidis

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "github.com/redis/rueidis", Tested: false,
	Sinks: []rules.Sink{
		{Prefix: "github.com/redis/rueidis", Kind: "cache", System: "Redis"},
	},
}
