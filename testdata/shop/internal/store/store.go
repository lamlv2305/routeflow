// Package store reads and writes accounts with pgx and GORM.
package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type Account struct {
	ID      int64
	Balance int64
}

type PG struct{ pool *pgxpool.Pool }

func (s *PG) Get(ctx context.Context, id int64) (Account, error) {
	var a Account
	err := s.pool.QueryRow(ctx, "SELECT id, balance FROM accounts WHERE id = $1", id).Scan(&a.ID, &a.Balance)
	return a, err
}

func (s *PG) Credit(ctx context.Context, id, amount int64) error {
	_, err := s.pool.Exec(ctx, "UPDATE accounts SET balance = balance + $2 WHERE id = $1", id, amount)
	return err
}

type ORM struct{ db *gorm.DB }

func (s *ORM) Get(id int64) (Account, error) {
	var a Account
	err := s.db.Where("id = ?", id).First(&a).Error
	return a, err
}

func (s *ORM) Open(a *Account) error { return s.db.Create(a).Error }
