package user

import (
	"context"
	"database/sql"
	"log/slog"
)

type loggingRepo struct {
	next Repo
	log  *slog.Logger
}

func (r *loggingRepo) Get(ctx context.Context, id string) (User, error) {
	r.log.Info("get user", "id", id)
	return r.next.Get(ctx, id)
}

func (r *loggingRepo) UpdateTx(ctx context.Context, tx *sql.Tx, u User) error {
	r.log.Info("update user", "id", u.ID)
	return r.next.UpdateTx(ctx, tx, u)
}
