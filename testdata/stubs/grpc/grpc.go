// Package grpc is a stand-in for google.golang.org/grpc with only the API the fixture uses.
package grpc

import (
	"context"
	"net"
)

type MethodDesc struct {
	MethodName string
	Handler    any
}

type ServiceDesc struct {
	ServiceName string
	HandlerType any
	Methods     []MethodDesc
}

type ServiceRegistrar interface {
	RegisterService(desc *ServiceDesc, impl any)
}

type Server struct{}

func NewServer() *Server { return &Server{} }

func (s *Server) RegisterService(desc *ServiceDesc, impl any) {}

func (s *Server) Serve(l net.Listener) error { return nil }

type CallOption interface{}

type ClientConnInterface interface {
	Invoke(ctx context.Context, method string, args, reply any, opts ...CallOption) error
}
