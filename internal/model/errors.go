package model

import "errors"

var (
	ErrInvalid  = errors.New("invalid input")
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrState    = errors.New("invalid state transition")
	ErrUnsafe   = errors.New("unsafe protection outcome")
)
