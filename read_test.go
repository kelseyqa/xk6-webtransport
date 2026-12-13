package wt_test

import (
	"errors"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	wt "github.com/kelseyqa/xk6-webtransport"
)

func TestInvalidReadLengths(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	_, err := e.conn.ReadFull(0)
	require.ErrorContains(t, err, "greater than zero")

	_, err = e.conn.ReadAtLeast(0, 0)
	require.ErrorContains(t, err, "greater than zero")
}

func TestInvalidRange(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	_, err := e.conn.ReadAtLeast(5, 10)
	require.ErrorContains(t, err, "must not exceed")

	_, err = e.conn.ReadAtLeast(5, -1)
	require.ErrorContains(t, err, "be negative")
}

func TestReadFullOnShortStreamReturnsOnlyReceivedBytes(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	e.connect()
	e.openStream()

	_, err := e.conn.Write([]byte{1, 2, 3})
	require.NoError(t, err)
	require.NoError(t, e.conn.CloseWrite())

	got, err := e.conn.ReadFull(5)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.Equal(t, []byte{1, 2, 3}, got)
}

func TestReadAtLeastOnShortStreamReturnsOnlyReceivedBytes(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	e.connect()
	e.openStream()

	_, err := e.conn.Write([]byte{1, 2, 3})
	require.NoError(t, err)
	require.NoError(t, e.conn.CloseWrite())

	got, err := e.conn.ReadAtLeast(10, 5)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.Equal(t, []byte{1, 2, 3}, got)
}

func TestReadAllTimesOutWithoutEOF(t *testing.T) {
	wt.SetIOTimeout(t, 300*time.Millisecond)

	e := newEnv(t)
	e.connect()
	e.openStream()

	_, err := e.conn.Write([]byte("hello"))
	require.NoError(t, err)

	start := time.Now()
	got, err := e.conn.ReadAll()

	var netErr net.Error
	require.True(t, errors.As(err, &netErr) && netErr.Timeout(), "want a timeout, got %v", err)
	require.Equal(t, []byte("hello"), got)
	require.Less(t, time.Since(start), 5*time.Second)

	requireOneError(t, e.collect(), "read", "timeout")
}

func TestJSReadAsync(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	require.NoError(t, e.run(fmt.Sprintf(`
        globalThis.got = "";

        (async () => {
            wt.connect(%q);
            wt.openStream();

            const pending = wt.readAsync(1024);
            wt.write([1, 2, 3]);
            got = Array.from(new Uint8Array(await pending)).join(",");
            wt.close();
        })();
    `, e.srv.URL)))

	require.NoError(t, e.run(`if (got !== "1,2,3") throw new Error("got: " + got);`))
}
