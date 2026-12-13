package wt_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJSStreamEcho(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	require.NoError(t, e.run(fmt.Sprintf(`
		wt.connect(%q);
		wt.openStream();
		wt.write([104, 101, 108, 108, 111]);
		wt.closeWrite();

		const got = Array.from(wt.readAll()).join(",");
		wt.close();

		if (got !== "104,101,108,108,111") {
			throw new Error("unexpected echo: " + got);
		}
	`, e.srv.URL)))
}

func TestJSMultipleStreams(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	require.NoError(t, e.run(fmt.Sprintf(`
		wt.connect(%q);

		const a = wt.openStream();
		const b = wt.openStream();
		if (a === b) {
			throw new Error("streams share an ID");
		}

		wt.setActiveStream(a);
		wt.write([1]);
		wt.closeWrite();

		wt.setActiveStream(b);
		wt.write([2, 2]);
		wt.closeWrite();

		const gotB = Array.from(wt.readAll()).join(",");
		wt.setActiveStream(a);
		const gotA = Array.from(wt.readAll()).join(",");
		wt.close();

		if (gotA !== "1" || gotB !== "2,2") {
			throw new Error("unexpected echoes: " + gotA + " / " + gotB);
		}
	`, e.srv.URL)))
}

func TestJSCloseVariants(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	require.NoError(t, e.run(jsHelpers+fmt.Sprintf(`
		wt.connect(%q);

		const a = wt.openStream();
		wt.openStream();

		wt.closeStream();
		expectThrow(() => wt.write([1]), "no active stream");
		expectThrow(() => wt.closeStreamByID(999), "unknown stream");

		wt.closeStreamByID(a);
		wt.closeAllStreams();
		wt.close();
		wt.close();
	`, e.srv.URL)))

	samples := e.collect()["webtransport_streams_active"]

	active := make([]float64, 0, len(samples))
	for _, s := range samples {
		active = append(active, s.Value)
	}

	require.Equal(t, []float64{1, 2, 1, 0, 0}, active)
}

func TestJSCloseAllStreams(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	require.NoError(t, e.run(jsHelpers+fmt.Sprintf(`
        wt.connect(%q);
        const a = wt.openStream();
        const b = wt.openStream();

        wt.closeAllStreams();

        expectThrow(() => wt.closeStreamByID(a), "unknown stream");
        expectThrow(() => wt.closeStreamByID(b), "unknown stream");
        wt.close();
    `, e.srv.URL)))
}

func TestLargeStreamEcho(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	e.connect()
	e.openStream()

	payload := make([]byte, 1<<20)
	for i := range payload {
		payload[i] = byte(i % 251)
	}

	writeErr := make(chan error, 1)

	go func() {
		if _, err := e.conn.Write(payload); err != nil {
			writeErr <- err

			return
		}

		writeErr <- e.conn.CloseWrite()
	}()

	got, err := e.conn.ReadFull(len(payload))
	require.NoError(t, err)
	require.NoError(t, <-writeErr)
	require.True(t, bytes.Equal(payload, got), "echoed payload differs")
}
