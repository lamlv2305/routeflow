package f

import (
	"context"
	"errors"
)

type U struct{}

var ErrNotFound = errors.New("not found")

type Svc struct{}

func (Svc) Get(ctx context.Context) (U, error) { return U{}, nil }

type C struct{}

func (C) JSON(code int, v any) {}

func ToDTO(u U) U { return u }
func F() *U       { return nil }
func Work()       {}
func Inner()      {}

func WithTx(ctx context.Context, fn func(int) error) error { return fn(1) }

func EvalOrder(c C, u U) { c.JSON(200, ToDTO(u)) }

func Assign(ctx context.Context, s Svc) (U, error) {
	u, err := s.Get(ctx)
	if err != nil {
		return U{}, err
	}
	return u, nil
}

func IfInit() {
	if x := F(); x == nil {
		Work()
	}
}

func Sentinel() (U, error) { return U{}, ErrNotFound }

func SwitchErr(err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		Work()
	default:
		Inner()
	}
}

func PruneEmpty(debug bool) int {
	x := 0
	if debug {
		x++
	}
	return x
}

func GoLit() {
	go func() { Work() }()
}

func LitNotWalked(ctx context.Context) error {
	return WithTx(ctx, func(int) error {
		Inner()
		return nil
	})
}

func add(a, b int) int { return a + b }
