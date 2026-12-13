package wt_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

// The subtests share one connection, so this test does not run in parallel.
func TestGuardsBeforeConnect(t *testing.T) {
	e := newEnv(t)

	tests := []struct {
		name string
		call func() error
		want string
	}{
		{"openStream", func() error { _, err := e.conn.OpenStream(); return err }, "not connected"},
		{"sendDatagram", func() error { return e.conn.SendDatagram([]byte{1}) }, "not connected"},
		{"receiveDatagram", func() error { _, err := e.conn.ReceiveDatagram(); return err }, "not connected"},
		{"write", func() error { _, err := e.conn.Write([]byte{1}); return err }, "no active stream"},
		{"closeWrite", e.conn.CloseWrite, "no active stream"},
		{"readAll", func() error { _, err := e.conn.ReadAll(); return err }, "no active stream"},
		{"readFull", func() error { _, err := e.conn.ReadFull(1); return err }, "no active stream"},
		{"readAtLeast", func() error { _, err := e.conn.ReadAtLeast(2, 1); return err }, "no active stream"},
		{"setActiveStream", func() error { return e.conn.SetActiveStream(1) }, "unknown stream"},
		{"closeStreamByID", func() error { return e.conn.CloseStreamByID(1) }, "unknown stream"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorContains(t, tt.call(), tt.want)
		})
	}

	require.NoError(t, e.conn.Close())
	require.NoError(t, e.conn.CloseStream())
	require.NoError(t, e.conn.CloseAllStreams())
}

func TestGuardsWithoutActiveStream(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	e.connect()

	_, err := e.conn.Write([]byte{1})
	require.ErrorContains(t, err, "no active stream")
	require.ErrorContains(t, e.conn.CloseWrite(), "no active stream")

	_, err = e.conn.ReadAll()
	require.ErrorContains(t, err, "no active stream")
}

func TestJSReconnectResetsState(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	require.NoError(t, e.run(jsHelpers+fmt.Sprintf(`
		wt.connect(%q);
		wt.openStream();
		wt.connect(%q);
		expectThrow(() => wt.write([1]), "no active stream");
		wt.close();
	`, e.srv.URL, e.srv.URL)))

	got := e.collect()
	require.Len(t, got["webtransport_sessions"], 2)
	require.Len(t, got["webtransport_session_duration"], 2)
}

func TestConnectInInitContextFails(t *testing.T) {
	t.Parallel()

	e := newRuntime(t)

	err := e.run(fmt.Sprintf(`wt.connect(%q);`, e.srv.URL))
	require.ErrorContains(t, err, "init context")
}

func TestJSErrorsAreThrown(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	require.NoError(t, e.run(jsHelpers+fmt.Sprintf(`
        function expectDisconnected() {
            expectThrow(() => wt.openStream(), "not connected");
            expectThrow(() => wt.sendDatagram([1]), "not connected");
            expectThrow(() => wt.write([1]), "no active stream");
            expectThrow(() => wt.readAll(), "no active stream");
            expectThrow(() => wt.closeWrite(), "no active stream");
            expectThrow(() => wt.setActiveStream(1), "unknown stream");
        }

        expectDisconnected();

        wt.connect(%q);
        wt.openStream();
        wt.close();

        expectDisconnected();
    `, e.srv.URL)))
}

func TestJSCallsInWrongState(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	require.NoError(t, e.run(jsHelpers+fmt.Sprintf(`
        expectThrow(() => wt.openStream(), "");
        expectThrow(() => wt.write([1]), "");

        wt.connect(%q);
        expectThrow(() => wt.setActiveStream(999), "unknown stream");

        wt.close();
        expectThrow(() => wt.openStream(), "");
    `, e.srv.URL)))
}

func TestJSConnectFailureIsCounted(t *testing.T) {
	t.Parallel()

	e := newEnv(t)

	require.Error(t, e.run(`wt.connect("://bad-url");`))
	requireOneError(t, e.collect(), "connect", "")
}

func TestJSRejectsUntrustedCertificate(t *testing.T) {
	t.Parallel()

	e := newEnv(t, withoutTrust())

	err := e.run(fmt.Sprintf(`wt.connect(%q);`, e.srv.URL))
	require.ErrorContains(t, err, "certificate")
	requireOneError(t, e.collect(), "connect", "")
}

func TestJSAcceptsCertificateWhenVerificationIsSkipped(t *testing.T) {
	t.Parallel()

	e := newEnv(t, withoutTrust(), withSkipVerify())

	require.NoError(t, e.run(fmt.Sprintf(`
		wt.connect(%q);
		wt.close();
	`, e.srv.URL)))
}

func TestJSConnectToStoppedServerFails(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("waits for the QUIC handshake to time out")
	}

	e := newEnv(t)
	url := e.srv.URL
	require.NoError(t, e.srv.Close())

	require.Error(t, e.run(fmt.Sprintf(`wt.connect(%q);`, url)))
	requireOneError(t, e.collect(), "connect", "")
}
