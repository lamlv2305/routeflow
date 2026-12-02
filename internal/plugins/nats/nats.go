// Package nats teaches routeflow NATS (github.com/nats-io/nats.go): calls are messaging I/O,
// and core subscriptions and JetStream consumers are entry points.
package nats

import "routeflow/internal/rules"

const (
	core = "github.com/nats-io/nats.go"
	js   = core + "/jetstream"
)

var Plugin = rules.Plugin{
	Name: "github.com/nats-io/nats.go", Tested: true,
	Consumers: []rules.Consumer{
		{Pkg: core, Recv: "Conn", Name: "Subscribe", System: "nats", Topics: 0, Group: -1, Handler: 1},
		{Pkg: core, Recv: "Conn", Name: "QueueSubscribe", System: "nats", Topics: 0, Group: 1, Handler: 2},
		{Pkg: js, Recv: "Consumer", Name: "Consume", System: "nats", Topics: -1, Group: -1, Handler: 0},
		// Pull: the func that fetches is the consumer.
		{Pkg: js, Recv: "Consumer", Name: "Fetch", System: "nats", Topics: -1, Group: -1, Handler: -1},
		{Pkg: js, Recv: "Consumer", Name: "FetchNoWait", System: "nats", Topics: -1, Group: -1, Handler: -1},
		{Pkg: js, Recv: "Consumer", Name: "Messages", System: "nats", Topics: -1, Group: -1, Handler: -1},
	},
	Sinks: []rules.Sink{
		{Prefix: "github.com/nats-io/nats.go", Kind: "mq", System: "NATS"},
	},
}
