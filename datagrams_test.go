package wt_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	wt "github.com/kelseyqa/xk6-webtransport"
)

func TestOversizeDatagramFails(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	e.connect()

	require.Error(t, e.conn.SendDatagram(make([]byte, 100_000)))
	requireOneError(t, e.collect(), "datagram", "")
}

// This test shortens the I/O timeout, so it must not run in parallel.
func TestReceiveDatagramTimesOut(t *testing.T) {
	wt.SetIOTimeout(t, 200*time.Millisecond)

	e := newEnv(t)
	e.connect()

	_, err := e.conn.ReceiveDatagram()
	require.Error(t, err)
	requireOneError(t, e.collect(), "datagram", "timeout")
}

func TestJSDatagramEcho(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	require.NoError(t, e.run(fmt.Sprintf(`
		wt.connect(%q);
		wt.sendDatagram([1, 2, 3]);

		const got = Array.from(wt.receiveDatagram()).join(",");
		wt.close();

		if (got !== "1,2,3") {
			throw new Error("unexpected echo: " + got);
		}
	`, e.srv.URL)))
}
