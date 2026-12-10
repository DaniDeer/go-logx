package main

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DaniDeer/go-logx/logx"
)

func TestAuthenticationLogging(t *testing.T) {
	tests := []struct {
		name       string
		token      string
		wantStatus int
		wantUser   bool
	}{
		{"missing token", "", http.StatusUnauthorized, false},
		{"invalid token", "private-test-token", http.StatusUnauthorized, false},
		{"valid demo token", "demo-token", http.StatusOK, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&output, nil))

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				logx.FromContext(r.Context()).Info("handler reached")
				w.WriteHeader(http.StatusOK)
			})

			chain := requestIDMiddleware()(
				reqLoggerMiddleware(logger)(
					authMiddleware()(handler),
				),
			)

			request := httptest.NewRequest(http.MethodGet, "/users", nil)
			if tt.token != "" {
				request.Header.Set("Authorization", "Bearer "+tt.token)
			}

			recorder := httptest.NewRecorder()
			chain.ServeHTTP(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}

			logs := output.String()

			if tt.token != "" && strings.Contains(logs, tt.token) {
				t.Error("authorization token leaked into logs")
			}

			hasUser := strings.Contains(logs, `"user_id":"demo-user"`)
			if hasUser != tt.wantUser {
				t.Errorf("demo identity present = %t, want %t", hasUser, tt.wantUser)
			}

			if strings.Contains(logs, "handler reached") != tt.wantUser {
				t.Error("unexpected handler execution")
			}
		})
	}
}
