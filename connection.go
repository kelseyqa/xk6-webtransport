package wt

import (
	"context"
	"crypto/tls"
	"time"

	"github.com/quic-go/quic-go/http3"
	"github.com/quic-go/webtransport-go"
	"go.k6.io/k6/v2/js/common"
	"go.k6.io/k6/v2/js/modules"
)

const connectTimeout = 30 * time.Second

// ioTimeout bounds blocking reads, writes and datagram receives. Tests shorten it.
var ioTimeout = 10 * time.Second

type Connection struct {
	vu           modules.VU
	session      *webtransport.Session
	activeStream *webtransport.Stream
	metrics      wtMetrics
	url          string
	connectedAt  time.Time
	readBuffer   [][]byte
	streams      map[int64]*webtransport.Stream
}

// Connect establishes a WebTransport session. TLS verification follows k6's
// own options, such as --insecure-skip-tls-verify.
func (c *Connection) Connect(url string) (bool, error) {
	state := c.vu.State()
	if state == nil {
		return false, common.NewInitContextError("connecting to a WebTransport server in the init context is not supported")
	}

	_ = c.Close()
	c.url = url

	var dialer webtransport.Transport
	if cfg := state.TLSConfig; cfg != nil {
		dialer.TLSClientConfig = cfg.Clone()
	} else {
		dialer.TLSClientConfig = &tls.Config{}
	}
	dialer.TLSClientConfig.NextProtos = []string{http3.NextProtoH3}

	ctx, cancel := context.WithTimeout(c.vu.Context(), connectTimeout)
	defer cancel()

	start := time.Now()

	_, sess, err := dialer.Dial(ctx, url, nil)
	if err != nil {
		c.pushError("connect", err)

		return false, err
	}

	c.session = sess
	c.connectedAt = time.Now()
	c.activeStream = nil
	c.readBuffer = nil
	c.streams = make(map[int64]*webtransport.Stream)

	c.pushMetrics(
		metricValue{c.metrics.sessions, 1},
		metricValue{c.metrics.connecting, millis(c.connectedAt.Sub(start))},
	)

	return true, nil
}

func (c *Connection) Close() error {
	if c.session == nil {
		return nil
	}

	duration := time.Since(c.connectedAt)
	err := c.session.CloseWithError(0, "")
	c.session = nil
	c.activeStream = nil
	c.streams = nil

	c.pushMetrics(
		metricValue{c.metrics.sessionDuration, millis(duration)},
		metricValue{c.metrics.streamsActive, 0},
	)

	return err
}
