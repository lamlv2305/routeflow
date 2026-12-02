// Package stream produces and consumes Kafka messages with sarama and kafka-go.
package stream

import (
	"context"
	"database/sql"

	"github.com/IBM/sarama"
	"github.com/segmentio/kafka-go"
)

const (
	TopicLedger = "ledger.entries"
	TopicAudit  = "audit.log"
)

type Producer struct{ p sarama.SyncProducer }

func (s *Producer) Ledger(body string) error {
	_, _, err := s.p.SendMessage(&sarama.ProducerMessage{Topic: TopicLedger, Value: sarama.StringEncoder(body)})
	return err
}

type Auditor struct{ w *kafka.Writer }

func (a *Auditor) Log(ctx context.Context, body []byte) error {
	return a.w.WriteMessages(ctx, kafka.Message{Topic: TopicAudit, Value: body})
}

// ledgerHandler is a sarama consumer group handler.
type ledgerHandler struct{ db *sql.DB }

func (h *ledgerHandler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *ledgerHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }
func (h *ledgerHandler) ConsumeClaim(s sarama.ConsumerGroupSession, c sarama.ConsumerGroupClaim) error {
	for m := range c.Messages() {
		h.db.Exec("INSERT INTO ledger (body) VALUES ($1)", m.Value)
		s.MarkMessage(m, "")
	}
	return nil
}

func ConsumeLedger(ctx context.Context, g sarama.ConsumerGroup, db *sql.DB) error {
	return g.Consume(ctx, []string{TopicLedger}, &ledgerHandler{db: db})
}

// TailAudit is a kafka-go read loop.
func TailAudit(ctx context.Context, r *kafka.Reader, db *sql.DB) error {
	for {
		m, err := r.ReadMessage(ctx)
		if err != nil {
			return err
		}
		db.Exec("INSERT INTO audit (body) VALUES ($1)", m.Value)
	}
}
