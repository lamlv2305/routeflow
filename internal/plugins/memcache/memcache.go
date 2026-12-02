// Package memcache marks gomemcache calls as cache I/O (github.com/bradfitz/gomemcache).
package memcache

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "github.com/bradfitz/gomemcache", Tested: false,
	Sinks: []rules.Sink{
		{Prefix: "github.com/bradfitz/gomemcache", Kind: "cache", System: "Memcache"},
	},
}
