// Package goredis marks go-redis calls as cache I/O (both module paths).
package goredis

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "github.com/redis/go-redis", Tested: true,
	Sinks: []rules.Sink{
		{Prefix: "github.com/redis/go-redis", Kind: "cache", System: "Redis"},
		{Prefix: "github.com/go-redis/redis", Kind: "cache", System: "Redis"},
	},
}
