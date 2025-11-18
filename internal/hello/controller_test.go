package hello

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHelloWorldHandler(t *testing.T) {
	tests := []struct {
		name        string
		query       string
		wantStatus  int
		wantMessage string
		wantError   string
	}{
		{"Valid A-M name", "name=Alice", http.StatusOK, "Hello Alice", ""},
		{"Valid lowercase a-m", "name=cathy", http.StatusOK, "Hello cathy", ""},
		{"Invalid N-Z name", "name=Zulfer", http.StatusBadRequest, "", "Invalid Input"},
		{"Missing name", "", http.StatusBadRequest, "", "Invalid Input"},
		{"Empty name", "name=", http.StatusBadRequest, "", "Invalid Input"},
		{"Non-alphabetic first char", "name=123", http.StatusBadRequest, "", "Invalid Input"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel() // run in parallel

			req := httptest.NewRequest(http.MethodGet, "/hello-world?"+tt.query, nil)
			rr := httptest.NewRecorder()

			HelloWorldHandler(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rr.Code)
			}

			var resp Response
			if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if resp.Message != tt.wantMessage {
				t.Errorf("expected message %q, got %q", tt.wantMessage, resp.Message)
			}

			if resp.Error != tt.wantError {
				t.Errorf("expected error %q, got %q", tt.wantError, resp.Error)
			}
		})
	}
}
