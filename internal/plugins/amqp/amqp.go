// Package amqp marks RabbitMQ client calls as AMQP I/O (both module paths).
package amqp

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "github.com/rabbitmq/amqp091-go", Tested: false,
	Sinks: []rules.Sink{
		{Prefix: "github.com/rabbitmq/amqp091-go", Kind: "mq", System: "AMQP"},
		{Prefix: "github.com/streadway/amqp", Kind: "mq", System: "AMQP"},
	},
}
