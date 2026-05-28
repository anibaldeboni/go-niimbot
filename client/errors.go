package client

import "errors"

var (
	ErrConnect    = errors.New("connect error")
	ErrProtocol   = errors.New("protocol error")
	ErrTimeout    = errors.New("timeout error")
	ErrDevice     = errors.New("device error")
	ErrValidation = errors.New("validation error")
)

type OpError struct {
	Kind    error
	Op      string
	Request byte
	Attempt int
	Err     error
}

func (e *OpError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Err == nil {
		if e.Kind == nil {
			return e.Op
		}
		return e.Op + ": " + e.Kind.Error()
	}
	return e.Op + ": " + e.Err.Error()
}

func (e *OpError) Unwrap() error {
	if e == nil {
		return nil
	}
	if e.Kind != nil && e.Err != nil {
		return errors.Join(e.Kind, e.Err)
	}
	if e.Err != nil {
		return e.Err
	}
	return e.Kind
}
