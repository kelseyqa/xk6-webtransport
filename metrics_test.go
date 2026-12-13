package wt_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJSMetrics(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	require.NoError(t, e.run(fmt.Sprintf(`
		wt.connect(%q);
		wt.openStream();
		wt.write([1, 2, 3]);
		wt.closeWrite();
		wt.readAll();
		wt.sendDatagram([4, 5]);
		wt.receiveDatagram();
		wt.close();
	`, e.srv.URL)))

	got := e.collect()

	for name, want := range map[string]float64{
		"webtransport_write_bytes":              3,
		"webtransport_read_bytes":               3,
		"webtransport_datagrams_sent_bytes":     2,
		"webtransport_datagrams_received_bytes": 2,
	} {
		var total float64
		for _, s := range got[name] {
			total += s.Value
		}
		require.Equal(t, want, total, name)
	}

	for _, name := range []string{
		"webtransport_sessions",
		"webtransport_connecting",
		"webtransport_session_duration",
		"webtransport_streams_total",
		"webtransport_streams_active",
		"webtransport_write_count",
		"webtransport_write_bytes",
		"webtransport_write_size",
		"webtransport_write_duration",
		"webtransport_read_count",
		"webtransport_read_bytes",
		"webtransport_read_size",
		"webtransport_read_duration",
		"webtransport_datagrams_sent_count",
		"webtransport_datagrams_sent_bytes",
		"webtransport_datagrams_sent_size",
		"webtransport_datagrams_received_count",
		"webtransport_datagrams_received_bytes",
		"webtransport_datagrams_received_size",
	} {
		require.Contains(t, got, name)
	}

	require.NotContains(t, got, "webtransport_errors")

	for name, samples := range got {
		for _, s := range samples {
			require.NotNil(t, s.Tags, name)
			require.Equal(t, e.srv.URL, tagOf(t, s, "url"), name)
		}
	}
}
