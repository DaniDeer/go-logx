package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSpyResponseWriter(t *testing.T) {
	tests := []struct {
		name       string
		headers    []int
		body       string
		wantStatus int
		wantBytes  int
	}{
		{
			name:       "empty response",
			wantStatus: http.StatusOK,
		},
		{
			name:       "implicit status",
			body:       "hello",
			wantStatus: http.StatusOK,
			wantBytes:  5,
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
			wantBytes:  7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			writer := &spyResponseWriter{ResponseWriter: recorder}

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

			if writer.bytesWritten != tt.wantBytes {
				t.Errorf("bytes = %d, want %d",
					writer.bytesWritten, tt.wantBytes)
			}

			if recorder.Code != tt.wantStatus {
				t.Errorf("recorded status = %d, want %d",
					recorder.Code, tt.wantStatus)
			}
		})
	}
}

// recordingResponseWriter records informational and final status codes.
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

func TestSpyResponseWriterInformational(t *testing.T) {
	t.Run("informational before final status", func(t *testing.T) {
		recorder := &recordingResponseWriter{}
		writer := &spyResponseWriter{ResponseWriter: recorder}

		writer.WriteHeader(http.StatusEarlyHints)
		writer.WriteHeader(http.StatusCreated)
		writer.WriteHeader(http.StatusInternalServerError)

		if got := writer.StatusCode(); got != http.StatusCreated {
			t.Errorf("status = %d, want 201", got)
		}

		if len(recorder.headers) != 2 {
			t.Fatalf("headers = %v, want [103 201]", recorder.headers)
		}

		if recorder.headers[0] != 103 || recorder.headers[1] != 201 {
			t.Errorf("headers = %v, want [103 201]", recorder.headers)
		}
	})

	t.Run("informational before implicit status", func(t *testing.T) {
		recorder := &recordingResponseWriter{}
		writer := &spyResponseWriter{ResponseWriter: recorder}

		writer.WriteHeader(http.StatusEarlyHints)

		if _, err := writer.Write([]byte("hello")); err != nil {
			t.Fatal(err)
		}

		if got := writer.StatusCode(); got != http.StatusOK {
			t.Errorf("status = %d, want 200", got)
		}

		if writer.bytesWritten != 5 {
			t.Errorf("bytes = %d, want 5", writer.bytesWritten)
		}
	})
}
