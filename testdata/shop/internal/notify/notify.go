// Package notify consumes NATS subjects directly and through the bus wrapper.
package notify

import (
	"context"
	"database/sql"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"connectrpc.com/connect"

	"shop/gen/userv1"
	"shop/gen/userv1/userv1connect"
)

const SubjectPushSent = "push.sent"

type subscriber interface {
	QueueSubscribe(subject, queue string, fn func(data []byte)) error
}

type Pusher struct {
	bus   subscriber
	db    *sql.DB
	users userv1connect.UserServiceClient
}

func NewPusher(bus subscriber, db *sql.DB) *Pusher {
	return &Pusher{bus: bus, db: db, users: userv1connect.NewUserServiceClient(nil, "http://users")}
}

func (p *Pusher) Start() error { return p.bus.QueueSubscribe(SubjectPushSent, "pushers", p.dispatch) }

func (p *Pusher) dispatch(data []byte) {
	p.users.GetUser(context.Background(), connect.NewRequest(&userv1.GetUserRequest{Id: string(data)}))
	p.db.Exec("UPDATE pushes SET sent = true WHERE id = $1", data)
}

// Listen subscribes with the library directly.
func Listen(nc *nats.Conn, p *Pusher) {
	nc.Subscribe("audit.events", func(m *nats.Msg) { p.dispatch(m.Data) })
}

// Drain consumes a JetStream consumer with a callback.
func Drain(cons jetstream.Consumer, p *Pusher) {
	cons.Consume(func(m jetstream.Msg) { p.dispatch(m.Data()) })
}

type puller interface {
	Pull(ctx context.Context, stream, durable string) ([][]byte, error)
}

type Sender struct {
	bus puller
	db  *sql.DB
}

// Run is a pull worker: it loops on the wrapper's Pull.
func (s *Sender) Run(ctx context.Context) error {
	for {
		msgs, err := s.bus.Pull(ctx, "SEND", "sender")
		if err != nil {
			return err
		}
		for _, m := range msgs {
			s.db.Exec("INSERT INTO sends (body) VALUES ($1)", m)
		}
	}
}

// Feed adapts the bus behind a literal interface, one level above bus.Conn.Pull.
type Feed struct {
	conn interface {
		Pull(ctx context.Context, stream, durable string) ([][]byte, error)
	}
}

func (f *Feed) Next(ctx context.Context) ([][]byte, error) {
	return f.conn.Pull(ctx, "AUDIT", "auditor")
}

type nexter interface {
	Next(ctx context.Context) ([][]byte, error)
}

type Auditor struct {
	src nexter
	db  *sql.DB
}

// Loop is a pull worker two wrappers above the library Fetch.
func (a *Auditor) Loop(ctx context.Context) error {
	for {
		msgs, err := a.src.Next(ctx)
		if err != nil {
			return err
		}
		for _, m := range msgs {
			a.db.Exec("INSERT INTO audit (body) VALUES ($1)", m)
		}
	}
}
