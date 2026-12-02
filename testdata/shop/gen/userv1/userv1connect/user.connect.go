// Package userv1connect is hand-written in the shape of protoc-gen-connect-go output.
package userv1connect

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"connectrpc.com/connect"

	"shop/gen/userv1"
)

const UserServiceName = "shop.user.v1.UserService"

const (
	UserServiceGetUserProcedure    = "/shop.user.v1.UserService/GetUser"
	UserServiceCreateUserProcedure = "/shop.user.v1.UserService/CreateUser"
	UserServiceDeleteUserProcedure = "/shop.user.v1.UserService/DeleteUser"
)

// UserServiceHandler is an implementation of the shop.user.v1.UserService service.
type UserServiceHandler interface {
	GetUser(context.Context, *connect.Request[userv1.GetUserRequest]) (*connect.Response[userv1.GetUserResponse], error)
	CreateUser(context.Context, *connect.Request[userv1.CreateUserRequest]) (*connect.Response[userv1.CreateUserResponse], error)
	DeleteUser(context.Context, *connect.Request[userv1.DeleteUserRequest]) (*connect.Response[userv1.DeleteUserResponse], error)
}

// NewUserServiceHandler builds an HTTP handler from the service implementation.
func NewUserServiceHandler(svc UserServiceHandler, opts ...connect.HandlerOption) (string, http.Handler) {
	get := connect.NewUnaryHandler(UserServiceGetUserProcedure, svc.GetUser, opts...)
	create := connect.NewUnaryHandler(UserServiceCreateUserProcedure, svc.CreateUser, opts...)
	del := connect.NewUnaryHandler(UserServiceDeleteUserProcedure, svc.DeleteUser, opts...)
	return "/shop.user.v1.UserService/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case UserServiceGetUserProcedure:
			get.ServeHTTP(w, r)
		case UserServiceCreateUserProcedure:
			create.ServeHTTP(w, r)
		case UserServiceDeleteUserProcedure:
			del.ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})
}

// UnimplementedUserServiceHandler returns CodeUnimplemented from all methods.
type UnimplementedUserServiceHandler struct{}

func (UnimplementedUserServiceHandler) GetUser(context.Context, *connect.Request[userv1.GetUserRequest]) (*connect.Response[userv1.GetUserResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("shop.user.v1.UserService.GetUser is not implemented"))
}

func (UnimplementedUserServiceHandler) CreateUser(context.Context, *connect.Request[userv1.CreateUserRequest]) (*connect.Response[userv1.CreateUserResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("shop.user.v1.UserService.CreateUser is not implemented"))
}

func (UnimplementedUserServiceHandler) DeleteUser(context.Context, *connect.Request[userv1.DeleteUserRequest]) (*connect.Response[userv1.DeleteUserResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("shop.user.v1.UserService.DeleteUser is not implemented"))
}

// UserServiceClient is a client for the shop.user.v1.UserService service.
type UserServiceClient interface {
	GetUser(context.Context, *connect.Request[userv1.GetUserRequest]) (*connect.Response[userv1.GetUserResponse], error)
}

// NewUserServiceClient constructs a client for the shop.user.v1.UserService service.
func NewUserServiceClient(httpClient connect.HTTPClient, baseURL string, opts ...connect.ClientOption) UserServiceClient {
	baseURL = strings.TrimRight(baseURL, "/")
	return &userServiceClient{
		getUser: connect.NewClient[userv1.GetUserRequest, userv1.GetUserResponse](
			httpClient,
			baseURL+UserServiceGetUserProcedure,
			opts...,
		),
	}
}

type userServiceClient struct {
	getUser *connect.Client[userv1.GetUserRequest, userv1.GetUserResponse]
}

func (c *userServiceClient) GetUser(ctx context.Context, req *connect.Request[userv1.GetUserRequest]) (*connect.Response[userv1.GetUserResponse], error) {
	return c.getUser.CallUnary(ctx, req)
}
