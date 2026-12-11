package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestStatusWriter(t *testing.T) {
	tests := []struct {
		name       string
		headers    []int
		body       string
		wantStatus int
	}{
		{
			name:       "empty response",
			wantStatus: http.StatusOK,
		},
		{
			name:       "implicit status",
			body:       "hello",
			wantStatus: http.StatusOK,
		},
		{
			name:       "explicit status",
			headers:    []int{http.StatusCreated},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "first final status wins",
			headers:    []int{http.StatusCreated, http.StatusInternalServerError},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "explicit error response",
			headers:    []int{http.StatusBadRequest},
			body:       "invalid",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			writer := &statusWriter{ResponseWriter: recorder}

			for _, status := range tt.headers {
				writer.WriteHeader(status)
			}

			if tt.body != "" {
				if _, err := writer.Write([]byte(tt.body)); err != nil {
					t.Fatal(err)
				}
			}

			if got := writer.StatusCode(); got != tt.wantStatus {
				t.Errorf("status = %d, want %d", got, tt.wantStatus)
			}

			if recorder.Code != tt.wantStatus {
				t.Errorf("recorded status = %d, want %d",
					recorder.Code, tt.wantStatus)
			}

			if got := recorder.Body.String(); got != tt.body {
				t.Errorf("body = %q, want %q", got, tt.body)
			}
		})
	}
}

type recordingResponseWriter struct {
	headers []int
}

func (w *recordingResponseWriter) Header() http.Header {
	return make(http.Header)
}

func (w *recordingResponseWriter) WriteHeader(status int) {
	w.headers = append(w.headers, status)
}

func (w *recordingResponseWriter) Write(body []byte) (int, error) {
	return len(body), nil
}

func TestStatusWriterInformational(t *testing.T) {
	t.Run("informational before final status", func(t *testing.T) {
		recorder := &recordingResponseWriter{}
		writer := &statusWriter{ResponseWriter: recorder}

		writer.WriteHeader(http.StatusEarlyHints)
		writer.WriteHeader(http.StatusCreated)
		writer.WriteHeader(http.StatusInternalServerError)

		if got := writer.StatusCode(); got != http.StatusCreated {
			t.Errorf("status = %d, want 201", got)
		}

		if want := []int{103, 201}; !slices.Equal(recorder.headers, want) {
			t.Errorf("headers = %v, want %v", recorder.headers, want)
		}
	})

	t.Run("informational before implicit status", func(t *testing.T) {
		recorder := &recordingResponseWriter{}
		writer := &statusWriter{ResponseWriter: recorder}

		writer.WriteHeader(http.StatusEarlyHints)

		if _, err := writer.Write([]byte("hello")); err != nil {
			t.Fatal(err)
		}

		if got := writer.StatusCode(); got != http.StatusOK {
			t.Errorf("status = %d, want 200", got)
		}
	})

	t.Run("switching protocols is final", func(t *testing.T) {
		recorder := &recordingResponseWriter{}
		writer := &statusWriter{ResponseWriter: recorder}

		writer.WriteHeader(http.StatusSwitchingProtocols)
		writer.WriteHeader(http.StatusOK)

		if got := writer.StatusCode(); got != http.StatusSwitchingProtocols {
			t.Errorf("status = %d, want 101", got)
		}

		if want := []int{101}; !slices.Equal(recorder.headers, want) {
			t.Errorf("headers = %v, want %v", recorder.headers, want)
		}
	})
}

func TestStatusWriterUnwrap(t *testing.T) {
	recorder := httptest.NewRecorder()
	writer := &statusWriter{ResponseWriter: recorder}

	if writer.Unwrap() != recorder {
		t.Fatal("underlying response writer not preserved")
	}
}
