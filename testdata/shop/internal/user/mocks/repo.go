package mocks

import (
	"context"
	"database/sql"

	"shop/internal/user"
)

type MockRepo struct{}

func (MockRepo) Get(ctx context.Context, id string) (user.User, error)       { return user.User{}, nil }
func (MockRepo) UpdateTx(ctx context.Context, tx *sql.Tx, u user.User) error { return nil }
