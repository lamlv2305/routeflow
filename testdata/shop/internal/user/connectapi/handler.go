// Package connectapi serves the user service over Connect.
package connectapi

import (
	"context"

	"connectrpc.com/connect"

	"shop/gen/userv1"
	"shop/gen/userv1/userv1connect"
	"shop/internal/user"
)

type Handler struct {
	userv1connect.UnimplementedUserServiceHandler
	svc user.Service
}

func New(svc user.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) GetUser(ctx context.Context, req *connect.Request[userv1.GetUserRequest]) (*connect.Response[userv1.GetUserResponse], error) {
	u, err := h.svc.Get(ctx, req.Msg.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	return connect.NewResponse(&userv1.GetUserResponse{Id: u.ID, Name: u.Name}), nil
}

func (h *Handler) CreateUser(ctx context.Context, req *connect.Request[userv1.CreateUserRequest]) (*connect.Response[userv1.CreateUserResponse], error) {
	u := user.User{ID: req.Msg.Name, Name: req.Msg.Name}
	if err := h.svc.Update(ctx, u); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	return connect.NewResponse(&userv1.CreateUserResponse{Id: u.ID}), nil
}
