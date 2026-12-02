// Package franzgo marks franz-go calls as Kafka I/O (github.com/twmb/franz-go).
package franzgo

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "github.com/twmb/franz-go", Tested: false,
	Sinks: []rules.Sink{
		{Prefix: "github.com/twmb/franz-go", Kind: "mq", System: "Kafka"},
	},
}
