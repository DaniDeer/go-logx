package main

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"
)

func TestServerStartFailure(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := listener.Close(); err != nil {
			t.Error(err)
		}
	}()

	port := listener.Addr().(*net.TCPAddr).Port
	logger := slog.New(slog.DiscardHandler)
	srv := NewServer(&port, logger)

	if err := srv.Start(); err == nil {
		t.Fatal("expected server start failure on occupied port")
	}
}

func TestServerShutdown(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	port := 0
	srv := NewServer(&port, logger)

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- srv.Start()
	}()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		5*time.Second,
	)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("shutdown failed: %v", err)
	}

	select {
	case err := <-serverErrors:
		if err != nil {
			t.Fatalf("server failed: %v", err)
		}
	case <-shutdownCtx.Done():
		t.Fatal("server did not stop before deadline")
	}
}
