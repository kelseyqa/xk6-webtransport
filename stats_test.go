package wt_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJSByteMetrics(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	require.NoError(t, e.run(fmt.Sprintf(`
        wt.connect(%q);
        wt.openStream();
        wt.write([1, 2, 3, 4, 5]);
        wt.closeWrite();
        wt.readAll();
        wt.sendDatagram([1, 2, 3]);
        wt.receiveDatagram();
        wt.close();
    `, e.srv.URL)))

	samples := e.collect()
	for name, want := range map[string]float64{
		"webtransport_write_bytes":              5,
		"webtransport_read_bytes":               5,
		"webtransport_datagrams_sent_bytes":     3,
		"webtransport_datagrams_received_bytes": 3,
	} {
		var total float64
		for _, s := range samples[name] {
			total += s.Value
		}
		require.Equal(t, want, total, name)
	}
}
