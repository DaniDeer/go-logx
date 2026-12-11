package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func awaitLifecycleEvent[T any](
	t *testing.T,
	ch <-chan T,
) T {
	t.Helper()

	select {
	case value := <-ch:
		return value
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for lifecycle event")
		var zero T
		return zero
	}
}

func TestServerActiveHandlerShutdown(t *testing.T) {
	for _, forced := range []bool{false, true} {
		name := "graceful"
		if forced {
			name = "forced"
		}

		t.Run(name, func(t *testing.T) {
			testActiveHandlerShutdown(t, forced)
		})
	}
}

func testActiveHandlerShutdown(t *testing.T, forced bool) {
	t.Helper()

	var output bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&output, nil))
	srv := NewServer(0, logger)

	entered := make(chan struct{})
	canceled := make(chan struct{})
	release := make(chan struct{})
	finished := make(chan struct{})

	var releaseOnce sync.Once
	releaseHandler := func() {
		releaseOnce.Do(func() {
			close(release)
		})
	}

	srv.httpServer.Handler = srv.trackHandlers(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer close(finished)

			close(entered)

			if forced {
				select {
				case <-r.Context().Done():
					close(canceled)
				case <-release:
					return
				}
			}

			<-release

			logger.InfoContext(r.Context(), "handler finalized")

			if !forced {
				w.WriteHeader(http.StatusNoContent)
			}
		}),
	)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- srv.serve(listener)
	}()

	t.Cleanup(func() {
		releaseHandler()

		if err := srv.httpServer.Close(); err != nil {
			t.Errorf("close server: %v", err)
		}

		srv.active.Wait()
	})

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	defer client.CloseIdleConnections()

	clientDone := make(chan error, 1)

	go func() {
		response, err := client.Get(
			"http://" + listener.Addr().String(),
		)
		if err != nil {
			clientDone <- err
			return
		}

		_, readErr := io.Copy(io.Discard, response.Body)
		closeErr := response.Body.Close()

		clientDone <- errors.Join(readErr, closeErr)
	}()

	awaitLifecycleEvent(t, entered)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	shutdownDone := make(chan error, 1)

	go func() {
		shutdownDone <- srv.Shutdown(ctx)
	}()

	if forced {
		cancel()
		awaitLifecycleEvent(t, canceled)
	} else {
		// Serve returns after the listener is closed, while an
		// admitted request may still be active.
		if err := awaitLifecycleEvent(t, serveDone); err != nil {
			t.Fatalf("serve failed: %v", err)
		}
	}

	select {
	case err := <-shutdownDone:
		t.Fatalf("shutdown returned before handler release: %v", err)
	default:
	}

	releaseHandler()

	awaitLifecycleEvent(t, finished)

	shutdownErr := awaitLifecycleEvent(t, shutdownDone)

	if forced {
		if !errors.Is(shutdownErr, context.Canceled) {
			t.Fatalf("shutdown error = %v; want context.Canceled",
				shutdownErr)
		}

		if err := awaitLifecycleEvent(t, serveDone); err != nil {
			t.Fatalf("serve failed: %v", err)
		}
	} else {
		if shutdownErr != nil {
			t.Fatalf("graceful shutdown failed: %v", shutdownErr)
		}

		if err := awaitLifecycleEvent(t, clientDone); err != nil {
			t.Fatalf("graceful request failed: %v", err)
		}
	}

	if forced {
		// The connection may have closed before a response arrived.
		// Joining the client goroutine is required; its error is expected.
		_ = awaitLifecycleEvent(t, clientDone)
	}

	if !strings.Contains(
		output.String(),
		`"msg":"handler finalized"`,
	) {
		t.Fatal("final handler log missing after shutdown")
	}
}

func TestServerRejectsHandlersAfterShutdown(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	srv := NewServer(0, logger)

	called := false

	handler := srv.trackHandlers(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			called = true
			w.WriteHeader(http.StatusOK)
		}),
	)

	if err := srv.Shutdown(t.Context()); err != nil {
		t.Fatalf("shutdown failed: %v", err)
	}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)

	handler.ServeHTTP(recorder, request)

	if called {
		t.Fatal("handler admitted after shutdown")
	}

	if recorder.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d; want 503", recorder.Code)
	}
}
