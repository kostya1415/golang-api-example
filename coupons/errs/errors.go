package errs

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ErrorAlreadyExists struct {
	msg string
}

func (e ErrorAlreadyExists) Error() string {
	return e.msg
}

func (e ErrorAlreadyExists) GRPCStatus() *status.Status {
	return status.New(codes.AlreadyExists, e.Error())
}

func NewErrorAlreadyExists(msg string) ErrorAlreadyExists {
	return ErrorAlreadyExists{msg: msg}
}
