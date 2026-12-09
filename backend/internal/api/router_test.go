package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/monabadarni666/FailureVerse/backend/internal/api"
)

func TestRouter(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   map[string]string
		wantAllow  string
	}{
		{
			name:       "root",
			method:     http.MethodGet,
			path:       "/",
			wantStatus: http.StatusOK,
			wantBody: map[string]string{
				"name":    "FailureVerse",
				"message": "Distributed Systems Failure Simulation Platform",
			},
		},
		{
			name:       "health",
			method:     http.MethodGet,
			path:       "/health",
			wantStatus: http.StatusOK,
			wantBody: map[string]string{
				"status":  "ok",
				"service": "failureverse-api",
			},
		},
		{
			name:       "unknown route",
			method:     http.MethodGet,
			path:       "/missing",
			wantStatus: http.StatusNotFound,
			wantBody: map[string]string{
				"error": "route not found",
			},
		},
		{
			name:       "health rejects POST",
			method:     http.MethodPost,
			path:       "/health",
			wantStatus: http.StatusMethodNotAllowed,
			wantBody: map[string]string{
				"error": "method not allowed",
			},
			wantAllow: http.MethodGet,
		},
		{
			name:       "root rejects DELETE",
			method:     http.MethodDelete,
			path:       "/",
			wantStatus: http.StatusMethodNotAllowed,
			wantBody: map[string]string{
				"error": "method not allowed",
			},
			wantAllow: http.MethodGet,
		},
	}

	router := api.NewRouter()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				tt.method,
				tt.path,
				nil,
			)

			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf(
					"status = %d, want %d",
					rec.Code,
					tt.wantStatus,
				)
			}

			if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Errorf("unexpected Content-Type: %q", got)
			}

			if got := rec.Header().Get("Allow"); got != tt.wantAllow {
				t.Errorf(
					"Allow = %q, want %q",
					got,
					tt.wantAllow,
				)
			}

			var body map[string]string

			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			if !reflect.DeepEqual(body, tt.wantBody) {
				t.Errorf(
					"body = %v, want %v",
					body,
					tt.wantBody,
				)
			}
		})
	}
}
