package main

import (
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/DaniDeer/go-logx/logx"
)

// http.ResponseWriter is an interface, so we wrap it to capture the status code
// and bytes written — details that net/http doesn't expose after the fact.

// spyReadCloser wraps io.ReadCloser and counts the bytes read from the request body.
type spyReadCloser struct {
	io.ReadCloser
	bytesRead int
}

func (r *spyReadCloser) Read(b []byte) (int, error) {
	n, err := r.ReadCloser.Read(b)
	r.bytesRead += n
	return n, err
}

// spyResponseWriter wraps http.ResponseWriter and captures the status code and bytes written.
type spyResponseWriter struct {
	http.ResponseWriter
	bytesWritten int
	statusCode   int
}

func (w *spyResponseWriter) Write(b []byte) (int, error) {
	if w.statusCode == 0 {
		w.statusCode = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytesWritten += n
	return n, err
}

func (w *spyResponseWriter) WriteHeader(statusCode int) {
	if w.statusCode != 0 {
		return
	}

	w.ResponseWriter.WriteHeader(statusCode)

	// Informational responses do not finalize the response,
	// except for Switching Protocols.
	if statusCode >= 200 || statusCode == http.StatusSwitchingProtocols {
		w.statusCode = statusCode
	}
}

// StatusCode returns the effective final HTTP response status.
func (w *spyResponseWriter) StatusCode() int {
	if w.statusCode == 0 {
		return http.StatusOK
	}
	return w.statusCode
}

// reqLoggerMiddleware enriches the request context with a logger
// and records request start and completion.
func reqLoggerMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			reqLogger := logger.With(
				slog.String("request_id", requestIDFrom(r.Context())),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("remote_addr", r.RemoteAddr),
			)

			ctx := logx.WithLogger(r.Context(), reqLogger)

			reqLogger.Info("request started")
			start := time.Now()

			// Wrap body and writer to capture sizes and status code.
			sr := &spyReadCloser{ReadCloser: r.Body}
			r.Body = sr
			sw := &spyResponseWriter{ResponseWriter: w}
			next.ServeHTTP(sw, r.WithContext(ctx))

			reqLogger.Info(
				"request completed",
				slog.Duration("duration", time.Since(start)),
				slog.Int("request_body_bytes", sr.bytesRead),
				slog.Int("response_status", sw.StatusCode()),
				slog.Int("response_body_bytes", sw.bytesWritten),
			)
		})
	}
}
