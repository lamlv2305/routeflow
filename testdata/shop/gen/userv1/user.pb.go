// Package userv1 is hand-written in the shape of protoc-gen-go output.
package userv1

type GetUserRequest struct {
	Id string
}

type GetUserResponse struct {
	Id   string
	Name string
}

type CreateUserRequest struct {
	Name string
}

type CreateUserResponse struct {
	Id string
}

type DeleteUserRequest struct {
	Id string
}

type DeleteUserResponse struct{}
