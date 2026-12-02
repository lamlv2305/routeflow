// Package nats is a minimal stand-in used by routeflow tests.
package nats

type Conn struct{}

type Msg struct {
	Subject string
	Data    []byte
}

type MsgHandler func(msg *Msg)

type Subscription struct{}

func (s *Subscription) Unsubscribe() error { return nil }

func Connect(url string) (*Conn, error)                { return &Conn{}, nil }
func (c *Conn) Publish(subj string, data []byte) error { return nil }
func (c *Conn) Subscribe(subj string, cb MsgHandler) (*Subscription, error) {
	return &Subscription{}, nil
}
func (c *Conn) QueueSubscribe(subj, queue string, cb MsgHandler) (*Subscription, error) {
	return &Subscription{}, nil
}
