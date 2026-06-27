package client

import "errors"

var (
	ErrInternalError = errors.New("internal error")
	ErrBadGateway    = errors.New("bad gateway")
	ErrTimeout       = errors.New("timeout")
)
