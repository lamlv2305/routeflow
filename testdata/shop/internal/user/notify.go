package user

import "context"

type Notifier interface {
	Send(ctx context.Context, userID string) error
}

type emailNotifier struct{}

func (emailNotifier) Send(ctx context.Context, userID string) error { return nil }

type smsNotifier struct{}

func (*smsNotifier) Send(ctx context.Context, userID string) error { return nil }
