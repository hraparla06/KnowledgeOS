package pdfapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type JobEvent struct {
	ID        int64  `json:"id"`
	State     string `json:"state"`
	Attempt   int64  `json:"attempt"`
	Published bool   `json:"published"`
}

func streamJobEvents(backend Backend, w http.ResponseWriter, r *http.Request) {
	var cursor int64
	if last := r.Header.Get("Last-Event-ID"); last != "" {
		var err error
		cursor, err = strconv.ParseInt(last, 10, 64)
		if err != nil || cursor < 0 {
			writeError(w, ErrInvalid)
			return
		}
	}
	job := r.PathValue("id")
	if _, err := backend.Job(r.Context(), job); err != nil {
		writeError(w, err)
		return
	}
	events, err := backend.JobEvents(r.Context(), job, cursor)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	if _, err := fmt.Fprint(w, ": connected\n\n"); err != nil {
		return
	}
	controller := http.NewResponseController(w)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		for _, event := range events {
			data, err := json.Marshal(event)
			if err != nil {
				return
			}
			if _, err := fmt.Fprintf(w, "id: %d\nevent: job\ndata: %s\n\n", event.ID, data); err != nil {
				return
			}
			cursor = event.ID
		}
		if err := controller.Flush(); err != nil {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
		}
		events, err = backend.JobEvents(r.Context(), job, cursor)
		if err != nil {
			return
		}
	}
}

func (backend PostgresBackend) JobEvents(ctx context.Context, job string, after int64) ([]JobEvent, error) {
	rows, err := backend.Jobs.QueryContext(ctx, `
		SELECT event_id, state, attempt, published
		FROM orchestrator.job_events
		WHERE tenant_id = $1 AND job_id = $2 AND event_id > $3
		ORDER BY event_id LIMIT 100`, localTenant, job, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []JobEvent
	for rows.Next() {
		var event JobEvent
		if err := rows.Scan(&event.ID, &event.State, &event.Attempt, &event.Published); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}
