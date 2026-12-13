package wt

import (
	"errors"
	"io"
	"time"

	"github.com/grafana/sobek"
)

func (c *Connection) ReadAll() ([]byte, error) {
	stop, err := c.beginRead()
	if err != nil {
		return nil, err
	}
	defer stop()

	start := time.Now()
	rsp, err := io.ReadAll(c.activeStream)
	c.logReadMetrics(len(rsp), err, time.Since(start))

	return rsp, err
}

func (c *Connection) ReadFull(expectedReadLength int) ([]byte, error) {
	if expectedReadLength <= 0 {
		return nil, errInvalidLength
	}

	stop, err := c.beginRead()
	if err != nil {
		return nil, err
	}
	defer stop()

	rsp := make([]byte, expectedReadLength)

	start := time.Now()
	n, err := io.ReadFull(c.activeStream, rsp)
	c.logReadMetrics(n, err, time.Since(start))

	return rsp[:n], err
}

func (c *Connection) ReadAtLeast(maxReadLength, minReadLength int) ([]byte, error) {
	if maxReadLength <= 0 {
		return nil, errInvalidLength
	}

	if minReadLength < 0 || minReadLength > maxReadLength {
		return nil, errInvalidRange
	}

	stop, err := c.beginRead()
	if err != nil {
		return nil, err
	}
	defer stop()

	rsp := make([]byte, maxReadLength)

	start := time.Now()
	n, err := io.ReadAtLeast(c.activeStream, rsp, minReadLength)
	c.logReadMetrics(n, err, time.Since(start))

	return rsp[:n], err
}

func (c *Connection) ReadAsync(maxReadLength int) (*sobek.Promise, error) {
	if maxReadLength <= 0 {
		return nil, errInvalidLength
	}

	stop, err := c.beginRead()
	if err != nil {
		return nil, err
	}

	stream := c.activeStream
	rt := c.vu.Runtime()
	promise, resolve, reject := rt.NewPromise()
	callback := c.vu.RegisterCallback()

	go func() {
		buf := make([]byte, maxReadLength)
		n, err := stream.Read(buf)

		// Runs on the event loop, so it is safe to touch the VU here.
		callback(func() error {
			defer stop()

			switch {
			case n > 0:
				c.logReadMetrics(n, nil, 0)
				return resolve(rt.NewArrayBuffer(buf[:n]))
			case errors.Is(err, io.EOF):
				return resolve(sobek.Null())
			case err != nil:
				c.pushError("read", err)
				return reject(rt.NewGoError(err))
			default:
				return resolve(rt.NewArrayBuffer(nil))
			}
		})
	}()

	return promise, nil
}

// logReadMetrics records a read.
func (c *Connection) logReadMetrics(n int, err error, d time.Duration) {
	c.pushError("read", err)

	if err != nil && n == 0 {
		return
	}

	values := []metricValue{
		{c.metrics.streamReadCount, 1},
		{c.metrics.streamReadBytes, float64(n)},
		{c.metrics.streamReadSize, float64(n)},
		{c.metrics.streamReadDuration, millis(d)},
		c.dataReceived(n),
	}

	c.pushMetrics(values...)
}
