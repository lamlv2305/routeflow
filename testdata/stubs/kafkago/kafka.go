// Package kafka is a minimal stand-in used by routeflow tests.
package kafka

import "context"

type Message struct {
	Topic      string
	Key, Value []byte
}

type Writer struct{ Topic string }

func (w *Writer) WriteMessages(ctx context.Context, msgs ...Message) error { return nil }

type ReaderConfig struct {
	Brokers        []string
	GroupID, Topic string
}

type Reader struct{}

func NewReader(config ReaderConfig) *Reader                                 { return &Reader{} }
func (r *Reader) ReadMessage(ctx context.Context) (Message, error)          { return Message{}, nil }
func (r *Reader) FetchMessage(ctx context.Context) (Message, error)         { return Message{}, nil }
func (r *Reader) CommitMessages(ctx context.Context, msgs ...Message) error { return nil }
