// Package bus wraps NATS the way services often do: handlers take raw bytes.
package bus

import (
	"context"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type Conn struct {
	nc *nats.Conn
	js jetstream.JetStream
}

// QueueSubscribe hides the library message type behind a closure.
func (c *Conn) QueueSubscribe(subject, queue string, fn func(data []byte)) error {
	_, err := c.nc.QueueSubscribe(subject, queue, func(m *nats.Msg) { fn(m.Data) })
	return err
}

// Pull fetches one batch from a durable pull consumer.
func (c *Conn) Pull(ctx context.Context, stream, durable string) ([][]byte, error) {
	cons, err := c.js.CreateOrUpdateConsumer(ctx, stream, jetstream.ConsumerConfig{Durable: durable})
	if err != nil {
		return nil, err
	}
	batch, err := cons.Fetch(10)
	if err != nil {
		return nil, err
	}
	var out [][]byte
	for m := range batch.Messages() {
		out = append(out, m.Data())
	}
	return out, nil
}
