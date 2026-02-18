package handlers

import (
	"time"
)

const (
	RequestTimeout = 30 * time.Second
)

type Presenter interface {
	Ok(data any) ([]byte, error)
	Err(err error) ([]byte, error)
}
