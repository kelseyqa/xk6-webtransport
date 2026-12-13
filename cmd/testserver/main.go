// Command testserver runs the WebTransport echo test backend.
// Set TESTBE_PORT to choose the port; otherwise an ephemeral port is used.
//
//	go run ./cmd/testserver
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/kelseyqa/xk6-webtransport/internal/testbe"
)

func main() {
	if err := run(); err != nil {
		slog.Error("testserver failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server, err := testbe.NewServer()
	if err != nil {
		return err
	}

	slog.Info("WebTransport test backend listening", "url", server.URL)

	<-ctx.Done()

	if err := server.Close(); err != nil {
		return err
	}

	slog.Info("test backend stopped")

	return nil
}
