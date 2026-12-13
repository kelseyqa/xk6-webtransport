package wt

import "context"

func (c *Connection) SendDatagram(p []byte) error {
	if c.session == nil {
		return errNotConnected
	}

	if err := c.session.SendDatagram(p); err != nil {
		c.pushError("datagram", err)

		return err
	}

	c.pushMetrics(
		metricValue{c.metrics.datagramsSentCount, 1},
		metricValue{c.metrics.datagramsSentBytes, float64(len(p))},
		metricValue{c.metrics.datagramsSentSize, float64(len(p))},
		c.dataSent(len(p)),
	)

	return nil
}

func (c *Connection) ReceiveDatagram() ([]byte, error) {
	if c.session == nil {
		return nil, errNotConnected
	}

	ctx, cancel := context.WithTimeout(c.vu.Context(), ioTimeout)
	defer cancel()

	p, err := c.session.ReceiveDatagram(ctx)
	if err != nil {
		c.pushError("datagram", err)

		return nil, err
	}

	c.pushMetrics(
		metricValue{c.metrics.datagramsRecvCount, 1},
		metricValue{c.metrics.datagramsRecvBytes, float64(len(p))},
		metricValue{c.metrics.datagramsRecvSize, float64(len(p))},
		c.dataReceived(len(p)),
	)

	return p, nil
}
