package order

import "context"

type Order struct{ ID string }

type Service interface {
	Place(ctx context.Context, o Order) (Order, error)
}
