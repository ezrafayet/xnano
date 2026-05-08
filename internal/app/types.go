package app

import "errors"

const (
	AppName = "xnano"
	Usage   = "usage: xnano <path-to-file>"
)

var (
	ErrMissingPathArg = errors.New("missing file path argument")
)
