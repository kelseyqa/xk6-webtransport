package testbe

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/quic-go/quic-go/http3"
	"github.com/quic-go/webtransport-go"
	"github.com/stretchr/testify/require"
)

const (
	timeout       = 5 * time.Second
	retryInterval = 250 * time.Millisecond
)

func newTestServer(t *testing.T) *Server {
	t.Helper()

	srv, err := NewServerOnPort(0)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, srv.Close()) })

	return srv
}

func dial(t *testing.T, srv *Server) *webtransport.Session {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	t.Cleanup(cancel)

	dialer := webtransport.Transport{TLSClientConfig: srv.TLSClientConfig()}
	rsp, sess, err := dialer.Dial(ctx, srv.URL, nil)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = sess.CloseWithError(0, "")
		_ = rsp.Body.Close()
	})

	return sess
}

func freeUDPPort(t *testing.T) int {
	t.Helper()

	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP(loopback)})
	require.NoError(t, err)

	addr, ok := conn.LocalAddr().(*net.UDPAddr)
	require.True(t, ok)
	require.NoError(t, conn.Close())

	return addr.Port
}

func TestServerCloseIsIdempotent(t *testing.T) {
	t.Parallel()

	srv, err := NewServerOnPort(0)
	require.NoError(t, err)

	require.NoError(t, srv.Close())
	require.NoError(t, srv.Close())
}

func TestServerCloseEndsSessions(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t)
	sess := dial(t, srv)

	require.NoError(t, srv.Close())

	select {
	case <-sess.Context().Done():
	case <-time.After(timeout):
		t.Fatal("session was not closed by server shutdown")
	}
}

func TestNewServerOnPort(t *testing.T) {
	t.Parallel()

	port := freeUDPPort(t)
	srv, err := NewServerOnPort(port)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, srv.Close()) })

	require.Equal(t, fmt.Sprintf("https://127.0.0.1:%d%s", port, path), srv.URL)
}

func TestNewServerUsesPortEnv(t *testing.T) {
	port := freeUDPPort(t)
	t.Setenv(portEnv, strconv.Itoa(port))

	srv, err := NewServer()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, srv.Close()) })

	require.Contains(t, srv.URL, fmt.Sprintf(":%d%s", port, path))
	require.NotNil(t, dial(t, srv))
}

func TestPortFromEnv(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    int
		wantErr bool
	}{
		{name: "unset", value: "", want: 0},
		{name: "valid", value: "8443", want: 8443},
		{name: "max", value: "65535", want: 65535},
		{name: "not a number", value: "abc", wantErr: true},
		{name: "negative", value: "-1", wantErr: true},
		{name: "too large", value: "65536", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(portEnv, tt.value)

			got, err := portFromEnv()
			if tt.wantErr {
				require.Error(t, err)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestStreamEcho(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t)
	sess := dial(t, srv)

	str, err := sess.OpenStream()
	require.NoError(t, err)
	require.NoError(t, str.SetDeadline(time.Now().Add(timeout)))

	want := []byte("hello echo")
	_, err = str.Write(want)
	require.NoError(t, err)
	require.NoError(t, str.Close())

	got, err := io.ReadAll(str)
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestDatagramEcho(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t)
	sess := dial(t, srv)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	want := []byte("test datagram")

	for {
		require.NoError(t, sess.SendDatagram(want))

		recvCtx, recvCancel := context.WithTimeout(ctx, retryInterval)
		got, err := sess.ReceiveDatagram(recvCtx)

		recvCancel()

		if err == nil {
			require.Equal(t, want, got)

			return
		}

		require.NoError(t, ctx.Err(), "datagram was not echoed")
	}
}

func TestPlainRequestIsRejected(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t)

	tr := &http3.Transport{TLSClientConfig: srv.TLSClientConfig()}
	t.Cleanup(func() { _ = tr.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, http.NoBody)
	require.NoError(t, err)

	resp, err := (&http.Client{Transport: tr}).Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.GreaterOrEqual(t, resp.StatusCode, http.StatusBadRequest)
}

func TestConcurrentSessions(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t)

	const clients = 8

	errs := make([]error, clients)

	var wg sync.WaitGroup

	for i := range clients {
		wg.Add(1)

		go func() {
			defer wg.Done()

			errs[i] = echoOnce(srv, []byte(fmt.Sprintf("client %d", i)))
		}()
	}

	wg.Wait()

	for i, err := range errs {
		require.NoError(t, err, "client %d", i)
	}
}

func TestCloseWithOpenStreamDoesNotHang(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t)
	sess := dial(t, srv)

	str, err := sess.OpenStream()
	require.NoError(t, err)

	_, err = str.Write([]byte("pending"))
	require.NoError(t, err)

	done := make(chan error, 1)

	go func() { done <- srv.Close() }()

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(timeout):
		t.Fatal("Close did not return")
	}
}

func echoOnce(srv *Server, payload []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	dialer := webtransport.Transport{TLSClientConfig: srv.TLSClientConfig()}

	rsp, sess, err := dialer.Dial(ctx, srv.URL, nil)
	if err != nil {
		return err
	}

	defer func() {
		_ = sess.CloseWithError(0, "")
		_ = rsp.Body.Close()
	}()

	str, err := sess.OpenStream()
	if err != nil {
		return err
	}

	if err := str.SetDeadline(time.Now().Add(timeout)); err != nil {
		return err
	}

	if _, err := str.Write(payload); err != nil {
		return err
	}

	if err := str.Close(); err != nil {
		return err
	}

	got, err := io.ReadAll(str)
	if err != nil {
		return err
	}

	if !bytes.Equal(got, payload) {
		return fmt.Errorf("echo mismatch: got %q, want %q", got, payload)
	}

	return nil
}
