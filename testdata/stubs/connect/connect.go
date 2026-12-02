// Package connect is a stand-in for connectrpc.com/connect with only the API the fixture uses.
package connect

import (
	"context"
	"net/http"
)

type Code uint32

const (
	CodeInvalidArgument Code = 3
	CodeNotFound        Code = 5
	CodeAlreadyExists   Code = 6
	CodeUnimplemented   Code = 12
	CodeInternal        Code = 13
)

type Error struct {
	code Code
	err  error
}

func (e *Error) Error() string { return e.err.Error() }

func NewError(c Code, underlying error) *Error { return &Error{code: c, err: underlying} }

type Request[T any] struct {
	Msg *T
}

type Response[T any] struct {
	Msg *T
}

func NewResponse[T any](message *T) *Response[T] { return &Response[T]{Msg: message} }

type HandlerOption interface{}

type Handler struct{}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {}

func NewUnaryHandler[Req, Res any](procedure string, unary func(context.Context, *Request[Req]) (*Response[Res], error), options ...HandlerOption) *Handler {
	return &Handler{}
}

func NewRequest[T any](message *T) *Request[T] { return &Request[T]{Msg: message} }

type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

type ClientOption interface{}

type Client[Req, Res any] struct{}

func NewClient[Req, Res any](httpClient HTTPClient, url string, options ...ClientOption) *Client[Req, Res] {
	return &Client[Req, Res]{}
}

func (c *Client[Req, Res]) CallUnary(ctx context.Context, request *Request[Req]) (*Response[Res], error) {
	return nil, nil
}
