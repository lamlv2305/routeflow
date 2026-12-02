// Package events publishes and consumes order events through Kafka.
package events

import (
	"context"
	"time"

	"github.com/IBM/sarama"
	"github.com/go-co-op/gocron/v2"

	"shop/gen/userv1"
)

const (
	TopicOrderCreated = "shop.order.created"
	TopicOrderPaid    = "shop.order.paid"
)

type Event[T any] struct {
	Topic   string
	Payload *T
}

func New[T any](topic string, payload *T) *Event[T] { return &Event[T]{Topic: topic, Payload: payload} }

func (e *Event[T]) Trace(id string) *Event[T] { return e }

type Order struct{ ID string }

// OrderCreated publishes through a built event: the topic is e.Topic.
func OrderCreated(ctx context.Context, p sarama.SyncProducer, o *Order) error {
	e := New(TopicOrderCreated, o).Trace("t")
	_, _, err := p.SendMessage(&sarama.ProducerMessage{Topic: e.Topic, Value: sarama.StringEncoder(o.ID)})
	return err
}

// OrderPaid publishes through a helper that takes the topic as a param.
func OrderPaid(p sarama.SyncProducer, o *Order) error { return send(p, TopicOrderPaid, o.ID) }

func send(p sarama.SyncProducer, topic, v string) error {
	_, _, err := p.SendMessage(&sarama.ProducerMessage{Topic: topic, Value: sarama.StringEncoder(v)})
	return err
}

type Config struct {
	GroupID string   `envconfig:"GROUP_ID" default:"shop.mailer"`
	Topics  []string `envconfig:"TOPICS" default:"shop.order.created,shop.order.paid"`
	Cron    string   `envconfig:"CRON" default:"*/5 * * * *"`
}

type mailer struct {
	p     sarama.SyncProducer
	users userv1.UserServiceClient
}

// NewHandler hides the concrete handler behind the library interface.
func NewHandler(p sarama.SyncProducer) sarama.ConsumerGroupHandler {
	return &mailer{p: p, users: userv1.NewUserServiceClient(nil)}
}

func (m *mailer) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (m *mailer) Cleanup(sarama.ConsumerGroupSession) error { return nil }

// ConsumeClaim looks the user up through the module's own gRPC service, then publishes.
func (m *mailer) ConsumeClaim(s sarama.ConsumerGroupSession, c sarama.ConsumerGroupClaim) error {
	if _, err := m.users.GetUser(context.Background(), &userv1.GetUserRequest{}); err != nil {
		return err
	}
	return OrderPaid(m.p, &Order{})
}

// Consume subscribes the mailer; h is interface-typed and topics come from a struct tag default.
func Consume(ctx context.Context, cfg Config, g sarama.ConsumerGroup, p sarama.SyncProducer) error {
	h := NewHandler(p)
	return g.Consume(ctx, cfg.Topics, h)
}

type Task interface {
	Run(ctx context.Context) error
	Type() gocron.JobDefinition
}

type cleanup struct{ def gocron.JobDefinition }

func NewCleanup(def gocron.JobDefinition) (Task, error) {
	if def == nil {
		return nil, nil
	}
	return &cleanup{def: def}, nil
}

func (c *cleanup) Run(ctx context.Context) error { return OrderCreated(ctx, nil, &Order{}) }
func (c *cleanup) Type() gocron.JobDefinition    { return c.def }

// Schedule registers tasks through the Task interface, like a worker server.
func Schedule(ctx context.Context, cfg Config) error {
	t, err := NewCleanup(gocron.CronJob(cfg.Cron, false))
	if err != nil {
		return err
	}
	s, _ := gocron.NewScheduler()
	for _, t := range []Task{t} {
		if _, err := s.NewJob(t.Type(), gocron.NewTask(t.Run, ctx)); err != nil {
			return err
		}
	}
	_, err = s.NewJob(gocron.DurationJob(time.Minute), gocron.NewTask(func() {}))
	return err
}
