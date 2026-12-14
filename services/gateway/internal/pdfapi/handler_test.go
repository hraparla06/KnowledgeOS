package pdfapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fixtureBackend struct {
	query string
}

func (*fixtureBackend) Import(_ context.Context, request ImportRequest) (ImportResult, error) {
	if request.Key != "unique" || request.CollectionID != "papers" || string(request.PDF) != "%PDF-1.4" {
		return ImportResult{}, errors.New("unexpected import input")
	}
	return ImportResult{JobID: "job-a"}, nil
}
func (*fixtureBackend) Job(context.Context, string) (JobResult, error) {
	return JobResult{}, ErrNotFound
}
func (backend *fixtureBackend) Search(_ context.Context, request SearchRequest) (SearchResult, error) {
	backend.query = request.Query
	return SearchResult{Hits: []Hit{}}, nil
}

func TestSearchAuthenticatesBeforeDispatch(t *testing.T) {
	backend := &fixtureBackend{}
	handler := NewHandler("session-secret", backend)
	request := httptest.NewRequest(http.MethodPost, "/v1/search", strings.NewReader(`{"collection_ids":["papers"],"query":"test"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized || backend.query != "" {
		t.Fatalf("unexpected unauthorized response %d and query %q", response.Code, backend.query)
	}
	request = httptest.NewRequest(http.MethodPost, "/v1/search", strings.NewReader(`{"collection_ids":["papers"],"query":"test"}`))
	request.Header.Set("Authorization", "Bearer session-secret")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || backend.query != "test" {
		t.Fatalf("unexpected search response %d and query %q", response.Code, backend.query)
	}
}

func TestImportDispatchesStagedBytesAndIdempotencyKey(t *testing.T) {
	body := "--test-boundary\r\nContent-Disposition: form-data; name=\"collection_id\"\r\n\r\npapers\r\n" +
		"--test-boundary\r\nContent-Disposition: form-data; name=\"source_key\"\r\n\r\npaper.pdf\r\n" +
		"--test-boundary\r\nContent-Disposition: form-data; name=\"file\"; filename=\"paper.pdf\"\r\n\r\n%PDF-1.4\r\n" +
		"--test-boundary--\r\n"
	request := httptest.NewRequest(http.MethodPost, "/v1/sources/import", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer session-secret")
	request.Header.Set("Idempotency-Key", "unique")
	request.Header.Set("Content-Type", "multipart/form-data; boundary=test-boundary")
	response := httptest.NewRecorder()
	NewHandler("session-secret", &fixtureBackend{}).ServeHTTP(response, request)
	var result ImportResult
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil ||
		response.Code != http.StatusAccepted || result.JobID != "job-a" {
		t.Fatalf("unexpected import response %d %+v (%v)", response.Code, result, err)
	}
}

func (backend *fixtureBackend) ControlJob(_ context.Context, id, action string) error {
	backend.query = action + ":" + id
	return nil
}

func TestJobControlsRequireAuthentication(t *testing.T) {
	for _, action := range []string{"cancel", "retry"} {
		backend := &fixtureBackend{}
		handler := NewHandler("session-secret", backend)
		request := httptest.NewRequest(http.MethodPost, "/v1/jobs/test-job/"+action, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusUnauthorized || backend.query != "" {
			t.Fatalf("unauthorized %s dispatched: %d %q", action, response.Code, backend.query)
		}
		request.Header.Set("Authorization", "Bearer session-secret")
		response = httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusNoContent || backend.query != action+":test-job" {
			t.Fatalf("authorized %s returned %d and dispatched %q", action, response.Code, backend.query)
		}
	}
}

func (*fixtureBackend) JobEvents(context.Context, string, int64) ([]JobEvent, error) {
	return nil, nil
}

func TestJobEventStreamRejectsInvalidCursor(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/v1/jobs/test-job/events", nil)
	request.Header.Set("Authorization", "Bearer session-secret")
	request.Header.Set("Last-Event-ID", "-1")
	response := httptest.NewRecorder()
	NewHandler("session-secret", &fixtureBackend{}).ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid event cursor returned %d", response.Code)
	}
}
