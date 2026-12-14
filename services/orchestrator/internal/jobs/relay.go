package jobs

import (
	"context"
	"database/sql"
	"fmt"
)

type Registration struct {
	EventID         string
	TenantID        string
	JobID           string
	SourceVersionID string
}

type Outbox interface {
	Pending(context.Context, int) ([]Registration, error)
	Ack(context.Context, string) error
}

type RegistrationSink interface {
	Deliver(context.Context, Registration) error
}

func Relay(ctx context.Context, outbox Outbox, sink RegistrationSink, limit int) error {
	if limit < 1 || limit > 100 {
		return fmt.Errorf("outbox batch size must be between 1 and 100")
	}
	records, err := outbox.Pending(ctx, limit)
	if err != nil {
		return fmt.Errorf("read catalog outbox: %w", err)
	}
	for _, record := range records {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := sink.Deliver(ctx, record); err != nil {
			return fmt.Errorf("deliver registration %s: %w", record.EventID, err)
		}
		if err := outbox.Ack(ctx, record.EventID); err != nil {
			return fmt.Errorf("acknowledge registration %s: %w", record.EventID, err)
		}
	}
	return nil
}

type PostgresOutbox struct {
	DB *sql.DB
}

func (outbox PostgresOutbox) Pending(ctx context.Context, limit int) ([]Registration, error) {
	rows, err := outbox.DB.QueryContext(ctx, `
		SELECT o.event_id, o.tenant_id, v.job_id, v.source_version_id
		FROM catalog.outbox AS o
		JOIN catalog.source_versions AS v
		  ON v.tenant_id = o.tenant_id AND v.source_version_id = o.source_version_id
		WHERE o.published_at IS NULL AND o.event_type = 'source.registered.v1'
		ORDER BY o.occurred_at, o.event_id
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []Registration
	for rows.Next() {
		var record Registration
		if err := rows.Scan(&record.EventID, &record.TenantID, &record.JobID, &record.SourceVersionID); err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

func (outbox PostgresOutbox) Ack(ctx context.Context, eventID string) error {
	_, err := outbox.DB.ExecContext(ctx, `
		UPDATE catalog.outbox
		SET published_at = clock_timestamp()
		WHERE event_id = $1 AND published_at IS NULL
		  AND event_type = 'source.registered.v1'`, eventID)
	return err
}

type PostgresRegistrationSink struct {
	DB *sql.DB
}

func (sink PostgresRegistrationSink) Deliver(ctx context.Context, record Registration) error {
	// A false result is a duplicate already recorded by the durable inbox.
	var inserted bool
	return sink.DB.QueryRowContext(ctx,
		"SELECT orchestrator.accept_registration($1, $2, $3, $4)",
		record.TenantID, record.EventID, record.JobID, record.SourceVersionID,
	).Scan(&inserted)
}
