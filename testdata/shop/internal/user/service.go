package user

import (
	"context"
	"database/sql"

	"github.com/nats-io/nats.go"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/errgroup"

	"shop/internal/platform"
)

type Service interface {
	Get(ctx context.Context, id string) (User, error)
	Update(ctx context.Context, u User) error
}

type service struct {
	db     *sql.DB
	repo   Repo
	cache  *redis.Client
	nc     *nats.Conn
	notify Notifier
}

func NewService(db *sql.DB, cache *redis.Client, nc *nats.Conn) Service {
	return &service{db: db, repo: NewRepo(db), cache: cache, nc: nc, notify: emailNotifier{}}
}

func (s *service) Get(ctx context.Context, id string) (User, error) {
	if _, err := s.cache.Get(ctx, "user:"+id).Result(); err == nil {
		return User{ID: id}, nil
	}
	return s.repo.Get(ctx, id)
}

func (s *service) Update(ctx context.Context, u User) error {
	if u.Name == "" {
		return ErrInvalid
	}
	err := platform.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		return s.repo.UpdateTx(ctx, tx, u)
	})
	if err != nil {
		return err
	}
	s.cache.Del(ctx, "user:"+u.ID)
	var g errgroup.Group
	g.Go(func() error {
		return s.nc.Publish("user.updated", []byte(u.ID))
	})
	_ = s.notify.Send(ctx, u.ID)
	return g.Wait()
}
