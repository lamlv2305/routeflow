package user

import (
	"context"
	"database/sql"
	"errors"
)

type Repo interface {
	Get(ctx context.Context, id string) (User, error)
	UpdateTx(ctx context.Context, tx *sql.Tx, u User) error
}

type pgRepo struct{ db *sql.DB }

func NewRepo(db *sql.DB) Repo { return &loggingRepo{next: &pgRepo{db: db}} }

func (r *pgRepo) Get(ctx context.Context, id string) (User, error) {
	var u User
	err := r.db.QueryRowContext(ctx, getUser, id).Scan(&u.ID, &u.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (r *pgRepo) UpdateTx(ctx context.Context, tx *sql.Tx, u User) error {
	res, err := tx.ExecContext(ctx, updateUser, u.ID, u.Name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
