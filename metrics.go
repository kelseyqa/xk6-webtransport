package wt

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"time"

	"github.com/quic-go/webtransport-go"
	"go.k6.io/k6/v2/metrics"
)

type metricValue struct {
	metric *metrics.Metric
	value  float64
}

func millis(d time.Duration) float64 {
	return metrics.D(d)
}

// pushMetrics emits the values as samples carrying the VU's current tags and the connection URL.
// Values without a metric are skipped.
func (c *Connection) pushMetrics(values ...metricValue) {
	c.push(nil, values...)
}

// pushError records a failed operation, tagged with the operation and the kind of failure.
// A nil error or io.EOF is not an error.
func (c *Connection) pushError(op string, err error) {
	if err == nil || errors.Is(err, io.EOF) {
		return
	}

	c.push(
		map[string]string{"op": op, "kind": errorKind(err)},
		metricValue{c.metrics.errorsTotal, 1},
	)
}

func (c *Connection) push(extra map[string]string, values ...metricValue) {
	state := c.vu.State()
	ctx := c.vu.Context()
	if state == nil || ctx == nil {
		return
	}

	now := time.Now()
	tm := state.Tags.GetCurrentValues()

	tags := tm.Tags
	if c.url != "" {
		tags = tags.With("url", c.url)
	}

	for k, v := range extra {
		tags = tags.With(k, v)
	}

	samples := make([]metrics.Sample, 0, len(values))
	for _, v := range values {
		if v.metric == nil {
			continue
		}

		samples = append(samples, metrics.Sample{
			TimeSeries: metrics.TimeSeries{Metric: v.metric, Tags: tags},
			Time:       now,
			Value:      v.value,
			Metadata:   tm.Metadata,
		})
	}

	metrics.PushIfNotDone(ctx, state.Samples, metrics.ConnectedSamples{
		Samples: samples,
		Tags:    tags,
		Time:    now,
	})
}

func errorKind(err error) string {
	var (
		netErr     net.Error
		streamErr  *webtransport.StreamError
		sessionErr *webtransport.SessionError
	)

	switch {
	case errors.Is(err, os.ErrDeadlineExceeded),
		errors.Is(err, context.DeadlineExceeded),
		errors.As(err, &netErr) && netErr.Timeout():
		return "timeout"
	case errors.As(err, &streamErr), errors.As(err, &sessionErr):
		return "reset"
	default:
		return "other"
	}
}

func (c *Connection) dataSent(n int) metricValue {
	if state := c.vu.State(); state != nil && state.BuiltinMetrics != nil {
		return metricValue{state.BuiltinMetrics.DataSent, float64(n)}
	}

	return metricValue{}
}

func (c *Connection) dataReceived(n int) metricValue {
	if state := c.vu.State(); state != nil && state.BuiltinMetrics != nil {
		return metricValue{state.BuiltinMetrics.DataReceived, float64(n)}
	}

	return metricValue{}
}
