package wt

import (
	"fmt"

	"go.k6.io/k6/v2/js/modules"
	"go.k6.io/k6/v2/metrics"
)

type wtMetrics struct {
	sessions        *metrics.Metric
	connecting      *metrics.Metric
	sessionDuration *metrics.Metric
	errorsTotal     *metrics.Metric

	streamWriteCount    *metrics.Metric
	streamWriteBytes    *metrics.Metric
	streamWriteSize     *metrics.Metric
	streamWriteDuration *metrics.Metric

	streamReadCount    *metrics.Metric
	streamReadBytes    *metrics.Metric
	streamReadSize     *metrics.Metric
	streamReadDuration *metrics.Metric

	streamsTotal  *metrics.Metric
	streamsActive *metrics.Metric

	datagramsSentCount *metrics.Metric
	datagramsSentBytes *metrics.Metric
	datagramsSentSize  *metrics.Metric

	datagramsRecvCount *metrics.Metric
	datagramsRecvBytes *metrics.Metric
	datagramsRecvSize  *metrics.Metric
}

func registerMetrics(vu modules.VU) (wtMetrics, error) {
	registry := vu.InitEnv().Registry

	var m wtMetrics

	definitions := []struct {
		dst       **metrics.Metric
		name      string
		typ       metrics.MetricType
		valueType metrics.ValueType
	}{
		{&m.sessions, "webtransport_sessions", metrics.Counter, metrics.Default},
		{&m.connecting, "webtransport_connecting", metrics.Trend, metrics.Time},
		{&m.sessionDuration, "webtransport_session_duration", metrics.Trend, metrics.Time},
		{&m.errorsTotal, "webtransport_errors", metrics.Counter, metrics.Default},
		{&m.streamWriteCount, "webtransport_write_count", metrics.Counter, metrics.Default},
		{&m.streamWriteBytes, "webtransport_write_bytes", metrics.Counter, metrics.Data},
		{&m.streamWriteSize, "webtransport_write_size", metrics.Trend, metrics.Data},
		{&m.streamWriteDuration, "webtransport_write_duration", metrics.Trend, metrics.Time},
		{&m.streamReadCount, "webtransport_read_count", metrics.Counter, metrics.Default},
		{&m.streamReadBytes, "webtransport_read_bytes", metrics.Counter, metrics.Data},
		{&m.streamReadSize, "webtransport_read_size", metrics.Trend, metrics.Data},
		{&m.streamReadDuration, "webtransport_read_duration", metrics.Trend, metrics.Time},
		{&m.streamsTotal, "webtransport_streams_total", metrics.Counter, metrics.Default},
		{&m.streamsActive, "webtransport_streams_active", metrics.Gauge, metrics.Default},
		{&m.datagramsSentCount, "webtransport_datagrams_sent_count", metrics.Counter, metrics.Default},
		{&m.datagramsSentBytes, "webtransport_datagrams_sent_bytes", metrics.Counter, metrics.Data},
		{&m.datagramsSentSize, "webtransport_datagrams_sent_size", metrics.Trend, metrics.Data},
		{&m.datagramsRecvCount, "webtransport_datagrams_received_count", metrics.Counter, metrics.Default},
		{&m.datagramsRecvBytes, "webtransport_datagrams_received_bytes", metrics.Counter, metrics.Data},
		{&m.datagramsRecvSize, "webtransport_datagrams_received_size", metrics.Trend, metrics.Data},
	}

	for _, d := range definitions {
		metric, err := registry.NewMetric(d.name, d.typ, d.valueType)
		if err != nil {
			return m, fmt.Errorf("register metric %s: %w", d.name, err)
		}

		*d.dst = metric
	}

	return m, nil
}
