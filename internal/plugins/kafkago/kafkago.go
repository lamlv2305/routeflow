// Package kafkago teaches routeflow segmentio/kafka-go: calls are Kafka I/O, and the func
// that reads from a Reader is a (pull) consumer.
package kafkago

import "routeflow/internal/rules"

const pkg = "github.com/segmentio/kafka-go"

var Plugin = rules.Plugin{
	Consumers: []rules.Consumer{
		{Pkg: pkg, Recv: "Reader", Name: "ReadMessage", System: "kafka", Topics: -1, Group: -1, Handler: -1},
		{Pkg: pkg, Recv: "Reader", Name: "FetchMessage", System: "kafka", Topics: -1, Group: -1, Handler: -1},
	},
	Name: "github.com/segmentio/kafka-go", Tested: true,
	Sinks: []rules.Sink{
		{Prefix: "github.com/segmentio/kafka-go", Kind: "mq", System: "Kafka"},
	},
}
