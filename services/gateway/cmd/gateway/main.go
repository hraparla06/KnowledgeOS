package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/hraparla06/KnowledgeOS/services/gateway/internal/health"
	"github.com/hraparla06/KnowledgeOS/services/gateway/internal/pdfapi"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	address := os.Getenv("KNOWLEDGEOS_LISTEN_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	handler := health.NewHandler()
	if catalogDSN := os.Getenv("KNOWLEDGEOS_CATALOG_DSN"); catalogDSN != "" {
		token := os.Getenv("KNOWLEDGEOS_SESSION_TOKEN")
		jobsDSN := os.Getenv("KNOWLEDGEOS_JOBS_DSN")
		root := os.Getenv("KNOWLEDGEOS_ARTIFACT_ROOT")
		if token == "" || jobsDSN == "" || root == "" {
			log.Fatal("PDF gateway requires session token, jobs DSN, and artifact root")
		}
		catalog := connect(catalogDSN)
		defer catalog.Close()
		jobs := connect(jobsDSN)
		defer jobs.Close()
		handler = pdfapi.NewHandler(token, pdfapi.PostgresBackend{
			Catalog: catalog, Jobs: jobs, ArtifactRoot: root,
			PortableArtifactRoot: os.Getenv("KNOWLEDGEOS_PORTABLE_ARTIFACT_ROOT"),
			S3ManifestReads:      os.Getenv("KNOWLEDGEOS_ARTIFACT_S3_ENDPOINT") != "",
		})
	}
	server := &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}

func connect(dsn string) *sql.DB {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("invalid PostgreSQL connection configuration")
	}
	db.SetMaxOpenConns(8)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatal("PostgreSQL is unavailable")
	}
	return db
}
