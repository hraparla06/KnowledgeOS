package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	response := httptest.NewRecorder()
	NewHandler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected health response: %d %v", response.Code, response.Header())
	}
	var status struct{ Status string }
	if err := json.Unmarshal(response.Body.Bytes(), &status); err != nil || status.Status != "ok" {
		t.Fatalf("invalid health response: %q (%v)", response.Body.String(), err)
	}
}

func TestHealthRejectsPost(t *testing.T) {
	response := httptest.NewRecorder()
	NewHandler().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/healthz", nil))
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got status %d, want 405", response.Code)
	}
}
