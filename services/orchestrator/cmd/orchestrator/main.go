package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hraparla06/KnowledgeOS/services/orchestrator/internal/jobs"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const subject = "knowledgeos.source.registered.v1"

type publisher struct{ jetstream.JetStream }

func (p publisher) Deliver(ctx context.Context, event jobs.Registration) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = p.Publish(ctx, subject, data, jetstream.WithMsgID(event.EventID))
	return err
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	catalog, err := openDB(ctx, "KNOWLEDGEOS_CATALOG_DSN")
	if err != nil {
		return err
	}
	defer catalog.Close()
	jobDB, err := openDB(ctx, "KNOWLEDGEOS_JOBS_DSN")
	if err != nil {
		return err
	}
	defer jobDB.Close()

	url := os.Getenv("KNOWLEDGEOS_NATS_URL")
	if url == "" {
		return errors.New("KNOWLEDGEOS_NATS_URL is required")
	}
	connection, err := nats.Connect(url, nats.Timeout(5*time.Second))
	if err != nil {
		return errors.New("could not connect to NATS")
	}
	defer connection.Close()
	broker, err := jetstream.New(connection)
	if err != nil {
		return err
	}
	setup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	stream, err := broker.CreateOrUpdateStream(setup, jetstream.StreamConfig{
		Name: "KNOWLEDGEOS_REGISTRATIONS", Subjects: []string{subject},
		Storage: jetstream.FileStorage, MaxAge: 7 * 24 * time.Hour, MaxBytes: 64 << 20,
		Discard: jetstream.DiscardNew,
	})
	if err != nil {
		return err
	}
	consumer, err := stream.CreateOrUpdateConsumer(setup, jetstream.ConsumerConfig{
		Durable: "pdf-orchestrator", FilterSubject: subject, AckPolicy: jetstream.AckExplicitPolicy,
		AckWait: 30 * time.Second, MaxAckPending: 32,
	})
	if err != nil {
		return err
	}

	sink := jobs.PostgresRegistrationSink{DB: jobDB}
	consumption, err := consumer.Consume(func(message jetstream.Msg) {
		if ctx.Err() != nil {
			return
		}
		var event jobs.Registration
		if err := json.Unmarshal(message.Data(), &event); err != nil ||
			event.EventID == "" || event.TenantID == "" || event.JobID == "" || event.SourceVersionID == "" {
			log.Print("discarding malformed registration message")
			_ = message.Term()
			return
		}
		delivery, closeDelivery := context.WithTimeout(ctx, 5*time.Second)
		defer closeDelivery()
		if err := sink.Deliver(delivery, event); err != nil {
			log.Print("registration delivery deferred")
			_ = message.NakWithDelay(2 * time.Second)
			return
		}
		if err := message.DoubleAck(delivery); err != nil {
			log.Print("registration acknowledgment not confirmed")
		}
	})
	if err != nil {
		return err
	}
	defer func() {
		consumption.Stop()
		<-consumption.Closed()
	}()

	worker := jobs.PDFWorker{
		VerifyS3: os.Getenv("KNOWLEDGEOS_ARTIFACT_S3_ENDPOINT") != "",
		Catalog:  catalog, Jobs: jobDB,
		ArtifactRoot:         os.Getenv("KNOWLEDGEOS_ARTIFACT_ROOT"),
		PortableArtifactRoot: os.Getenv("KNOWLEDGEOS_PORTABLE_ARTIFACT_ROOT"),
		Python:               os.Getenv("KNOWLEDGEOS_WORKER_PYTHON"),
		WorkerDir:            os.Getenv("KNOWLEDGEOS_WORKER_DIR"),
		CacheProfile:         os.Getenv("KNOWLEDGEOS_PDF_CACHE_PROFILE"),
	}
	if worker.ArtifactRoot != "" || worker.Python != "" || worker.WorkerDir != "" {
		if worker.ArtifactRoot == "" || worker.Python == "" || worker.WorkerDir == "" {
			return errors.New("artifact root, Python executable, and worker directory are required together")
		}
		workerContext, stopWorker := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			pollWorker(workerContext, worker)
		}()
		defer func() {
			stopWorker()
			<-done
		}()
	}

	outbox := jobs.PostgresOutbox{DB: catalog}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			batch, cancelBatch := context.WithTimeout(ctx, 5*time.Second)
			if err := jobs.Relay(batch, outbox, publisher{broker}, 25); err != nil && ctx.Err() == nil {
				log.Print("catalog outbox relay deferred")
			}
			cancelBatch()
		}
	}
}

func openDB(ctx context.Context, variable string) (*sql.DB, error) {
	dsn := os.Getenv(variable)
	if dsn == "" {
		return nil, errors.New(variable + " is required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, errors.New("invalid PostgreSQL connection configuration")
	}
	db.SetMaxOpenConns(8)
	probe, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(probe); err != nil {
		_ = db.Close()
		return nil, errors.New("PostgreSQL is unavailable")
	}
	return db, nil
}

func pollWorker(ctx context.Context, worker jobs.PDFWorker) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			task, cancel := context.WithTimeout(ctx, 60*time.Second)
			if err := worker.ProcessNext(task); err != nil && ctx.Err() == nil {
				log.Print("PDF task did not complete")
			}
			if err := worker.PublishNext(task); err != nil && ctx.Err() == nil {
				log.Print("PDF publication deferred")
			}
			cancel()
		}
	}
}
