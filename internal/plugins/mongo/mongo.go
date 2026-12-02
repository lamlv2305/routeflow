// Package mongo marks MongoDB driver calls as database I/O (go.mongodb.org/mongo-driver).
package mongo

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "go.mongodb.org/mongo-driver", Tested: false,
	Sinks: []rules.Sink{
		{Prefix: "go.mongodb.org/mongo-driver", Kind: "db", System: "MongoDB"},
	},
}
