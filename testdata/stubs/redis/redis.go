// Package redis is a minimal stand-in used by routeflow tests.
package redis

import (
	"context"
	"time"
)

type Options struct{ Addr string }

type Client struct{}

func NewClient(opt *Options) *Client { return &Client{} }

type StringCmd struct{}

func (c *StringCmd) Result() (string, error) { return "", nil }
func (c *StringCmd) Err() error              { return nil }
func (c *StringCmd) Val() string             { return "" }

type IntCmd struct{}

func (c *IntCmd) Err() error { return nil }

type StatusCmd struct{}

func (c *StatusCmd) Err() error { return nil }

func (c *Client) Get(ctx context.Context, key string) *StringCmd { return &StringCmd{} }
func (c *Client) Set(ctx context.Context, key string, v any, exp time.Duration) *StatusCmd {
	return &StatusCmd{}
}
func (c *Client) Del(ctx context.Context, keys ...string) *IntCmd { return &IntCmd{} }
