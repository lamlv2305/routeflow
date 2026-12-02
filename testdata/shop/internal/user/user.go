package user

import "errors"

type User struct {
	ID   string
	Name string
}

var (
	ErrNotFound = errors.New("user not found")
	ErrConflict = errors.New("user conflict")
	ErrInvalid  = errors.New("user invalid")
)
