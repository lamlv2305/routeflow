// Package sarama teaches routeflow sarama (IBM and the older Shopify path): producer and
// consumer-group calls are Kafka I/O, and ConsumerGroup.Consume registers a consumer.
package sarama

import "routeflow/internal/rules"

const (
	ibm     = "github.com/IBM/sarama"
	shopify = "github.com/Shopify/sarama"
)

// ops are the calls that reach the broker; session and claim helpers are not I/O.
var ops = []string{"SendMessage", "SendMessages", "Input", "Consume", "ConsumePartition"}

// The handler arg is a ConsumerGroupHandler; its ConsumeClaim reads the messages.
var consumers = func() []rules.Consumer {
	var out []rules.Consumer
	for _, pkg := range []string{ibm, shopify} {
		out = append(out, rules.Consumer{Pkg: pkg, Recv: "ConsumerGroup", Name: "Consume", System: "kafka", Topics: 1, Group: -1, Handler: 2, Method: "ConsumeClaim"})
	}
	return out
}()

var Plugin = rules.Plugin{
	Name: ibm, Tested: true,
	Consumers: consumers,
	Sinks: []rules.Sink{
		{Prefix: ibm, Kind: "mq", System: "Kafka", Methods: ops},
		{Prefix: shopify, Kind: "mq", System: "Kafka", Methods: ops},
	},
}
