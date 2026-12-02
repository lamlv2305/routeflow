// Package temporal marks Temporal SDK calls as workflow I/O (go.temporal.io/sdk).
package temporal

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "go.temporal.io/sdk", Tested: false,
	Sinks: []rules.Sink{
		{Prefix: "go.temporal.io/sdk", Kind: "workflow", System: "Temporal"},
	},
}
