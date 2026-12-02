// Package confluentkafka marks confluent-kafka-go producer calls as Kafka I/O.
package confluentkafka

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "github.com/confluentinc/confluent-kafka-go", Tested: false,
	Sinks: []rules.Sink{
		{Prefix: "github.com/confluentinc/confluent-kafka-go", Kind: "mq", System: "Kafka", Recv: []string{"Producer"}, Methods: []string{"Produce"}},
	},
}
