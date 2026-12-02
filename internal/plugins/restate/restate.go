// Package restate marks Restate SDK calls as workflow I/O (github.com/restatedev/sdk-go).
package restate

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "github.com/restatedev/sdk-go", Tested: false,
	Sinks: []rules.Sink{
		{Prefix: "github.com/restatedev/sdk-go", Kind: "workflow", System: "Restate"},
	},
}
