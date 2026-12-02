// Package codes is a stand-in for google.golang.org/grpc/codes.
package codes

type Code uint32

const (
	OK              Code = 0
	InvalidArgument Code = 3
	NotFound        Code = 5
	AlreadyExists   Code = 6
	Unimplemented   Code = 12
	Internal        Code = 13
)
