// Package testbe provides a WebTransport echo server for tests.
package testbe

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/quic-go/quic-go/http3"
	"github.com/quic-go/webtransport-go"
)

const (
	path     = "/webtransport"
	portEnv  = "TESTBE_PORT"
	loopback = "127.0.0.1"
)

// Server is a WebTransport backend that echoes bidirectional streams and datagrams.
type Server struct {
	URL string

	wt   *webtransport.Server
	conn *net.UDPConn
	cert *x509.Certificate
	done chan struct{}

	closing   atomic.Bool
	closeOnce sync.Once
	closeErr  error
}

// NewServer starts a Server on the port in TESTBE_PORT, or an ephemeral port if it is unset.
func NewServer() (*Server, error) {
	port, err := portFromEnv()
	if err != nil {
		return nil, err
	}

	return NewServerOnPort(port)
}

// NewServerOnPort starts a Server on the given loopback UDP port; 0 selects an ephemeral port.
func NewServerOnPort(port int) (*Server, error) {
	cert, err := newCert()
	if err != nil {
		return nil, err
	}

	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP(loopback), Port: port})
	if err != nil {
		return nil, err
	}

	s := &Server{
		URL:  "https://" + conn.LocalAddr().String() + path,
		conn: conn,
		cert: cert.Leaf,
		done: make(chan struct{}),
	}

	mux := http.NewServeMux()
	mux.HandleFunc(path, s.handle)

	s.wt = &webtransport.Server{
		H3: &http3.Server{
			TLSConfig: &tls.Config{
				Certificates:       []tls.Certificate{cert},
				MinVersion:         tls.VersionTLS13,
				NextProtos:         []string{http3.NextProtoH3},
			},
			EnableDatagrams: true,
			Handler:         mux,
		},
	}

	go func() {
		defer close(s.done)

		if err := s.wt.Serve(conn); err != nil && !s.closing.Load() {
			slog.Error("webtransport server stopped", "error", err)
		}
	}()

	return s, nil
}

// TLSClientConfig returns a client TLS configuration that trusts the server's certificate.
func (s *Server) TLSClientConfig() *tls.Config {
	pool := x509.NewCertPool()
	pool.AddCert(s.cert)

	return &tls.Config{
		RootCAs:    pool,
		ServerName: loopback,
		NextProtos: []string{http3.NextProtoH3},
		MinVersion: tls.VersionTLS13,
	}
}

// Close stops the server and terminates its sessions. It is safe to call more than once.
func (s *Server) Close() error {
	s.closeOnce.Do(func() {
		s.closing.Store(true)
		s.closeErr = s.wt.Close()
		<-s.done
		_ = s.conn.Close()
	})

	return s.closeErr
}

func portFromEnv() (int, error) {
	v := os.Getenv(portEnv)
	if v == "" {
		return 0, nil
	}

	port, err := strconv.Atoi(v)
	if err != nil || port < 0 || port > math.MaxUint16 {
		return 0, fmt.Errorf("invalid %s %q: must be an integer between 0 and %d", portEnv, v, math.MaxUint16)
	}

	return port, nil
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	sess, err := s.wt.Upgrade(w, r)
	if err != nil {
		slog.Warn("webtransport upgrade failed", "error", err)
		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	go echoStreams(sess)
	go echoDatagrams(sess)
}

func echoStreams(sess *webtransport.Session) {
	for {
		str, err := sess.AcceptStream(sess.Context())
		if err != nil {
			return
		}

		go func() {
			_, _ = io.Copy(str, str)
			_ = str.Close()
		}()
	}
}

func echoDatagrams(sess *webtransport.Session) {
	for {
		msg, err := sess.ReceiveDatagram(sess.Context())
		if err != nil {
			return
		}

		_ = sess.SendDatagram(msg)
	}
}
