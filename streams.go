package wt

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/quic-go/webtransport-go"
)

func (c *Connection) OpenStream() (int64, error) {
	if c.session == nil {
		return 0, errNotConnected
	}

	str, err := c.session.OpenStream()
	if err != nil {
		return 0, err
	}

	id := int64(str.StreamID())
	c.activeStream = str
	c.streams[id] = str

	c.pushMetrics(
		metricValue{c.metrics.streamsTotal, 1},
		metricValue{c.metrics.streamsActive, float64(len(c.streams))},
	)

	return id, nil
}

// CloseStream closes the active stream in both directions and forgets it.
// Use CloseWrite to close only the send side and keep reading.
func (c *Connection) CloseStream() error {
	if c.activeStream == nil {
		return nil
	}

	return c.closeAndForget(int64(c.activeStream.StreamID()), c.activeStream)
}

func (c *Connection) CloseStreamByID(id int64) error {
	s, ok := c.streams[id]
	if !ok {
		return errUnknownStream(id)
	}

	return c.closeAndForget(id, s)
}

func (c *Connection) CloseAllStreams() error {
	errs := make([]error, 0, len(c.streams))
	for id, s := range c.streams {
		errs = append(errs, c.closeAndForget(id, s))
	}

	return errors.Join(errs...)
}

func (c *Connection) SetActiveStream(id int64) error {
	s, ok := c.streams[id]
	if !ok {
		return errUnknownStream(id)
	}

	c.activeStream = s

	return nil
}

func (c *Connection) closeAndForget(id int64, s *webtransport.Stream) error {
	err := s.Close()
	s.CancelRead(0)

	delete(c.streams, id)

	if c.activeStream == s {
		c.activeStream = nil
	}

	c.pushMetrics(metricValue{c.metrics.streamsActive, float64(len(c.streams))})

	return err
}

func errUnknownStream(id int64) error {
	return fmt.Errorf("webtransport: unknown stream %d", id)
}

func (c *Connection) beginRead() (stop func(), err error) {
	if c.activeStream == nil {
		return nil, errNoActiveStream
	}

	return c.bound(c.activeStream.SetReadDeadline)
}

func (c *Connection) beginWrite() (stop func(), err error) {
	if c.activeStream == nil {
		return nil, errNoActiveStream
	}

	return c.bound(c.activeStream.SetWriteDeadline)
}

// bound limits a blocking stream operation by ioTimeout and by the VU context,
// so it cannot outlive the iteration or block forever.
func (c *Connection) bound(setDeadline func(time.Time) error) (stop func(), err error) {
	if err := setDeadline(time.Now().Add(ioTimeout)); err != nil {
		return nil, err
	}

	ctx := c.vu.Context()
	if ctx == nil {
		return func() {}, nil
	}

	cancel := context.AfterFunc(ctx, func() { _ = setDeadline(time.Now()) })

	return func() { cancel() }, nil
}
