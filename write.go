package wt

import "time"

func (c *Connection) Write(p []byte) (int, error) {
	stop, err := c.beginWrite()
	if err != nil {
		return 0, err
	}
	defer stop()

	start := time.Now()
	n, err := c.activeStream.Write(p)
	c.logWriteMetrics(n, err, time.Since(start))

	return n, err
}

func (c *Connection) CloseWrite() error {
	if c.activeStream == nil {
		return errNoActiveStream
	}

	return c.activeStream.Close()
}

func (c *Connection) logWriteMetrics(n int, err error, d time.Duration) {
	c.pushError("write", err)

	if err != nil && n == 0 {
		return
	}

	c.pushMetrics(
		metricValue{c.metrics.streamWriteCount, 1},
		metricValue{c.metrics.streamWriteBytes, float64(n)},
		metricValue{c.metrics.streamWriteSize, float64(n)},
		metricValue{c.metrics.streamWriteDuration, millis(d)},
		c.dataSent(n),
	)
}
