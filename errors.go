package wt

import "errors"

var (
	errNotConnected   = errors.New("webtransport: not connected; call Connect first")
	errNoActiveStream = errors.New("webtransport: no active stream; call OpenStream first")
	errInvalidLength  = errors.New("webtransport: length must be greater than zero")
	errInvalidRange   = errors.New("webtransport: minimum length must not exceed maximum length or be negative")
)
