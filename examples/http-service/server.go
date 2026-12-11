package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/DaniDeer/go-logx/errx"
)

type server struct {
	httpServer *http.Server
	logger     *slog.Logger

	// Synchronize handler admission with shutdown.
	mu       sync.Mutex
	stopping bool
	active   sync.WaitGroup
}

func NewServer(port int, logger *slog.Logger) *server {
	s := &server{
		logger: logger.With("component", "http_server"),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", handleUsers)

	handler := requestIDMiddleware()(
		reqLoggerMiddleware(logger)(
			authMiddleware()(mux),
		),
	)

	s.httpServer = &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", port),
		ReadHeaderTimeout: 5 * time.Second,
		Handler:           s.trackHandlers(handler),
	}

	return s
}

// trackHandlers prevents new logging work once shutdown starts and
// tracks admitted handlers until their middleware has also returned.
func (s *server) trackHandlers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		if s.stopping {
			s.mu.Unlock()
			http.Error(w, "service unavailable",
				http.StatusServiceUnavailable,
			)
			return
		}

		s.active.Add(1)
		s.mu.Unlock()

		defer s.active.Done()

		next.ServeHTTP(w, r)
	})
}

func (s *server) Start() error {
	listener, err := net.Listen("tcp", s.httpServer.Addr)
	if err != nil {
		return errx.Wrap(err, "listen failed")
	}

	return s.serve(listener)
}

func (s *server) serve(listener net.Listener) error {
	s.logger.Info("http server started",
		slog.String("address", listener.Addr().String()),
	)

	if err := s.httpServer.Serve(listener); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		return errx.Wrap(err, "http server failed")
	}

	return nil
}

func (s *server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	s.stopping = true
	s.mu.Unlock()

	err := s.httpServer.Shutdown(ctx)
	if err != nil {
		// Closing connections cancels ordinary request contexts.
		err = errors.Join(err, s.httpServer.Close())
	}

	// Do not release logger resources while admitted handlers
	// can still emit records, including completion events.
	s.active.Wait()

	return errx.Wrap(err, "http server shutdown failed")
}
