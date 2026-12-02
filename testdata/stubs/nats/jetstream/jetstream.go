// Package jetstream is a minimal stand-in used by routeflow tests.
package jetstream

import (
	"context"

	"github.com/nats-io/nats.go"
)

type Msg interface {
	Data() []byte
	Ack() error
}

type MessageHandler func(msg Msg)

type MessageBatch interface{ Messages() <-chan Msg }

type ConsumeContext interface{ Stop() }

type FetchOpt func()

type PullConsumeOpt interface{}

type ConsumerConfig struct{ Durable, FilterSubject string }

type Consumer interface {
	Fetch(batch int, opts ...FetchOpt) (MessageBatch, error)
	Consume(handler MessageHandler, opts ...PullConsumeOpt) (ConsumeContext, error)
}

type JetStream interface {
	CreateOrUpdateConsumer(ctx context.Context, stream string, cfg ConsumerConfig) (Consumer, error)
}

func New(nc *nats.Conn) (JetStream, error) { return nil, nil }
