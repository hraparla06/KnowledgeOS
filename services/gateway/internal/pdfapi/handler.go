// Package pdfapi implements the local authenticated PDF retrieval routes.
package pdfapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/hraparla06/KnowledgeOS/services/gateway/internal/health"
)

const maxPDF = 20 << 20

var (
	ErrInvalid  = errors.New("invalid request")
	ErrJobState = errors.New("job state does not allow this action")
	ErrConflict = errors.New("idempotency key conflict")
	ErrNotFound = errors.New("resource unavailable")
)

type ImportRequest struct {
	Key, CollectionID, SourceKey string
	PDF                          []byte
}

type ImportResult struct {
	OperationID     string `json:"operation_id"`
	SourceID        string `json:"source_id"`
	SourceVersionID string `json:"source_version_id"`
	JobID           string `json:"job_id"`
}

type JobResult struct {
	JobID           string `json:"job_id"`
	SourceVersionID string `json:"source_version_id"`
	State           string `json:"state"`
}

type SearchRequest struct {
	CollectionIDs []string `json:"collection_ids"`
	Query         string   `json:"query"`
	TopK          *int     `json:"top_k"`
}

type Locator struct {
	Page   int     `json:"page"`
	Left   float64 `json:"left"`
	Top    float64 `json:"top"`
	Right  float64 `json:"right"`
	Bottom float64 `json:"bottom"`
}

type Hit struct {
	EvidenceID      string  `json:"evidence_id"`
	SourceVersionID string  `json:"source_version_id"`
	Snippet         string  `json:"snippet"`
	Rank            int     `json:"rank"`
	Locator         Locator `json:"locator"`
}

type SearchResult struct {
	Hits                   []Hit             `json:"hits"`
	GenerationByCollection map[string]string `json:"generation_by_collection"`
}

type Backend interface {
	JobEvents(context.Context, string, int64) ([]JobEvent, error)
	ControlJob(context.Context, string, string) error
	Import(context.Context, ImportRequest) (ImportResult, error)
	Job(context.Context, string) (JobResult, error)
	Search(context.Context, SearchRequest) (SearchResult, error)
}

func NewHandler(token string, backend Backend) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", health.NewHandler())
	expected := sha256.Sum256([]byte("Bearer " + token))
	authorized := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			presented := sha256.Sum256([]byte(r.Header.Get("Authorization")))
			if token == "" || subtle.ConstantTimeCompare(expected[:], presented[:]) != 1 {
				w.Header().Set("WWW-Authenticate", "Bearer")
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid session"})
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
			defer cancel()
			next(w, r.WithContext(ctx))
		}
	}
	mux.HandleFunc("POST /v1/sources/import", authorized(func(w http.ResponseWriter, r *http.Request) {
		input, err := readImport(w, r)
		if err != nil {
			writeError(w, err)
			return
		}
		result, err := backend.Import(r.Context(), input)
		writeResult(w, http.StatusAccepted, result, err)
	}))
	for _, action := range []string{"cancel", "retry"} {
		mux.HandleFunc("POST /v1/jobs/{id}/"+action, authorized(func(w http.ResponseWriter, r *http.Request) {
			if err := backend.ControlJob(r.Context(), r.PathValue("id"), action); err != nil {
				writeError(w, err)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}))
	}
	mux.HandleFunc("GET /v1/jobs/{id}/events", authorized(func(w http.ResponseWriter, r *http.Request) {
		streamJobEvents(backend, w, r)
	}))
	mux.HandleFunc("GET /v1/jobs/{id}", authorized(func(w http.ResponseWriter, r *http.Request) {
		result, err := backend.Job(r.Context(), r.PathValue("id"))
		writeResult(w, http.StatusOK, result, err)
	}))
	mux.HandleFunc("POST /v1/search", authorized(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
		var query SearchRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&query); err != nil {
			writeError(w, invalidInput(err))
			return
		}
		var trailing any
		if err := decoder.Decode(&trailing); err != io.EOF {
			writeError(w, invalidInput(err))
			return
		}
		if len(query.CollectionIDs) == 0 || len(query.CollectionIDs) > 50 ||
			len(query.Query) > 1024 || strings.TrimSpace(query.Query) == "" ||
			(query.TopK != nil && (*query.TopK < 1 || *query.TopK > 100)) {
			writeError(w, ErrInvalid)
			return
		}
		for _, collection := range query.CollectionIDs {
			if len(collection) == 0 || len(collection) > 128 {
				writeError(w, ErrInvalid)
				return
			}
		}
		result, err := backend.Search(r.Context(), query)
		writeResult(w, http.StatusOK, result, err)
	}))
	return mux
}

func readImport(w http.ResponseWriter, r *http.Request) (ImportRequest, error) {
	input := ImportRequest{Key: r.Header.Get("Idempotency-Key")}
	if input.Key == "" || len(input.Key) > 128 {
		return input, ErrInvalid
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxPDF+(64<<10))
	if err := r.ParseMultipartForm(maxPDF); err != nil {
		return input, invalidInput(err)
	}
	defer r.MultipartForm.RemoveAll()
	collection := r.MultipartForm.Value["collection_id"]
	source := r.MultipartForm.Value["source_key"]
	files := r.MultipartForm.File["file"]
	if len(collection) != 1 || len(source) != 1 || len(files) != 1 ||
		len(collection[0]) == 0 || len(collection[0]) > 128 ||
		len(source[0]) == 0 || len(source[0]) > 256 {
		return input, ErrInvalid
	}
	file, err := files[0].Open()
	if err != nil {
		return input, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxPDF+1))
	if err != nil {
		return input, err
	}
	if len(data) > maxPDF {
		return input, &http.MaxBytesError{Limit: maxPDF}
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		return input, ErrInvalid
	}
	input.CollectionID, input.SourceKey, input.PDF = collection[0], source[0], data
	return input, nil
}

func invalidInput(err error) error {
	var size *http.MaxBytesError
	if errors.As(err, &size) {
		return size
	}
	return ErrInvalid
}

func writeResult(w http.ResponseWriter, status int, data any, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, status, data)
}

func writeError(w http.ResponseWriter, err error) {
	status, message := http.StatusServiceUnavailable, "temporarily unavailable"
	var size *http.MaxBytesError
	switch {
	case errors.As(err, &size):
		status, message = http.StatusRequestEntityTooLarge, "request exceeds size limit"
	case errors.Is(err, ErrInvalid):
		status, message = http.StatusBadRequest, ErrInvalid.Error()
	case errors.Is(err, ErrJobState):
		status, message = http.StatusConflict, ErrJobState.Error()
	case errors.Is(err, ErrConflict):
		status, message = http.StatusConflict, ErrConflict.Error()
	case errors.Is(err, ErrNotFound):
		status, message = http.StatusNotFound, ErrNotFound.Error()
	}
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
