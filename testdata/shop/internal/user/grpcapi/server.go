// Package grpcapi serves the user service over gRPC.
package grpcapi

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"shop/gen/userv1"
	"shop/internal/user"
)

type Server struct {
	userv1.UnimplementedUserServiceServer
	svc user.Service
}

func New(svc user.Service) *Server { return &Server{svc: svc} }

func (s *Server) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
	u, err := s.svc.Get(ctx, req.Id)
	if err != nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	return &userv1.GetUserResponse{Id: u.ID, Name: u.Name}, nil
}

func (s *Server) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.CreateUserResponse, error) {
	if req.Name == "" {
		return nil, status.Errorf(codes.InvalidArgument, "name is required")
	}
	u := user.User{ID: req.Name, Name: req.Name}
	if err := s.svc.Update(ctx, u); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &userv1.CreateUserResponse{Id: u.ID}, nil
}
