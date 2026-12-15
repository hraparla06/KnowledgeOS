package pdfapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type PostgresBackend struct {
	Catalog              *sql.DB
	Jobs                 *sql.DB
	ArtifactRoot         string
	PortableArtifactRoot string
	S3ManifestReads      bool
}

const localTenant = "local"

func (backend PostgresBackend) Import(ctx context.Context, request ImportRequest) (ImportResult, error) {
	digest := sha256.Sum256(request.PDF)
	key := hex.EncodeToString(digest[:])
	var available bool
	err := backend.Catalog.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM catalog.collections
		WHERE tenant_id = $1 AND collection_id = $2)`,
		localTenant, request.CollectionID).Scan(&available)
	if err != nil {
		return ImportResult{}, err
	}
	if !available {
		return ImportResult{}, ErrNotFound
	}
	if err := stagePDF(backend.ArtifactRoot, key, request.PDF); err != nil {
		return ImportResult{}, err
	}

	var result ImportResult
	err = backend.Catalog.QueryRowContext(ctx, `
		SELECT source_id, source_version_id, operation_id, job_id
		FROM catalog.register_source($1, $2, $3, $4, $5)`,
		localTenant, request.CollectionID, request.SourceKey, request.Key, key,
	).Scan(&result.SourceID, &result.SourceVersionID, &result.OperationID, &result.JobID)
	var postgresError interface{ SQLState() string }
	if errors.As(err, &postgresError) && postgresError.SQLState() == "23505" {
		return ImportResult{}, ErrConflict
	}
	return result, err
}

func stagePDF(root, key string, payload []byte) error {
	directory := filepath.Join(root, localTenant, "pdf")
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	staged, err := os.CreateTemp(directory, ".staged-")
	if err != nil {
		return err
	}
	defer os.Remove(staged.Name())
	_, writeErr := staged.Write(payload)
	syncErr := staged.Sync()
	if err := errors.Join(writeErr, syncErr, staged.Close()); err != nil {
		return err
	}
	destination := filepath.Join(directory, key+".pdf")
	if err := os.Link(staged.Name(), destination); !errors.Is(err, os.ErrExist) {
		return err
	}
	existing, err := os.Open(destination)
	if err != nil {
		return err
	}
	defer existing.Close()
	content, err := io.ReadAll(io.LimitReader(existing, int64(len(payload))+1))
	if err != nil {
		return err
	}
	if !bytes.Equal(content, payload) {
		return errors.New("stored PDF checksum mismatch")
	}
	return nil
}

var uuid = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)
var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)
var words = regexp.MustCompile(`[\p{L}\p{N}]+`)

func (backend PostgresBackend) Job(ctx context.Context, id string) (JobResult, error) {
	if !uuid.MatchString(id) {
		return JobResult{}, ErrNotFound
	}
	result := JobResult{JobID: id}
	err := backend.Jobs.QueryRowContext(ctx, `
		SELECT source_version_id, state FROM orchestrator.jobs WHERE tenant_id = $1 AND job_id = $2`,
		localTenant, id).Scan(&result.SourceVersionID, &result.State)
	if errors.Is(err, sql.ErrNoRows) {
		err = backend.Catalog.QueryRowContext(ctx, `
			SELECT source_version_id FROM catalog.source_versions WHERE tenant_id = $1 AND job_id = $2`,
			localTenant, id).Scan(&result.SourceVersionID)
		result.State = "queued"
	}
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return result, err
}

func (backend PostgresBackend) Search(ctx context.Context, query SearchRequest) (SearchResult, error) {
	result := SearchResult{Hits: []Hit{}, GenerationByCollection: map[string]string{}}
	terms := make(map[string]bool)
	for _, term := range words.FindAllString(strings.ToLower(query.Query), -1) {
		terms[term] = true
	}
	if len(terms) == 0 {
		return result, nil
	}
	rows, err := backend.Catalog.QueryContext(ctx, `
		SELECT c.collection_id, g.generation_id, g.source_version_id, g.manifest_sha256
		FROM catalog.collections AS c
		JOIN catalog.pdf_generation_members AS g
		  ON g.tenant_id = c.tenant_id AND g.collection_id = c.collection_id
		  AND g.generation_id = c.active_generation_id
		WHERE c.tenant_id = $1 AND c.collection_id = ANY($2::text[])`,
		localTenant, query.CollectionIDs)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	type scoredHit struct {
		score int
		hit   Hit
	}
	var matches []scoredHit
	for rows.Next() {
		var collection, generation, version, digest string
		if err := rows.Scan(&collection, &generation, &version, &digest); err != nil {
			return result, err
		}
		result.GenerationByCollection[collection] = generation
		hits, err := backend.readPublishedManifest(ctx, digest, version)
		if err != nil {
			return result, err
		}
		for _, hit := range hits {
			score := 0
			for _, word := range words.FindAllString(strings.ToLower(hit.Snippet), -1) {
				if terms[word] {
					score++
				}
			}
			if score > 0 {
				matches = append(matches, scoredHit{score, hit})
			}
		}
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].hit.EvidenceID < matches[j].hit.EvidenceID
	})
	limit := 10
	if query.TopK != nil {
		limit = *query.TopK
	}
	for i, match := range matches[:min(limit, len(matches))] {
		match.hit.Rank = i + 1
		result.Hits = append(result.Hits, match.hit)
	}
	return result, nil
}

func readManifest(root, portableRoot, digest, version string) ([]Hit, error) {
	if !sha256Hex.MatchString(digest) {
		return nil, errors.New("invalid manifest digest")
	}
	path := filepath.Join(root, localTenant, "manifest", digest+".json")
	if portableRoot != "" {
		path = filepath.Join(portableRoot, "v1", localTenant, "manifest", digest)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, (32<<20)+1))
	if err != nil {
		return nil, err
	}
	return decodeManifest(data, digest, version)
}

func decodeManifest(data []byte, digest, version string) ([]Hit, error) {
	checksum := sha256.Sum256(data)
	if len(data) > 32<<20 || hex.EncodeToString(checksum[:]) != digest {
		return nil, errors.New("manifest failed content verification")
	}
	var manifest struct {
		SchemaVersion int `json:"schema_version"`
		Spans         []struct {
			Page    int
			Ordinal int
			Text    string
			Box     [4]float64
		}
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	if manifest.SchemaVersion != 1 {
		return nil, errors.New("unsupported manifest version")
	}
	var hits []Hit
	for _, span := range manifest.Spans {
		hits = append(hits, Hit{
			EvidenceID:      fmt.Sprintf("%s:%d:%d", version, span.Page, span.Ordinal),
			SourceVersionID: version,
			Snippet:         span.Text,
			Locator:         Locator{span.Page, span.Box[0], span.Box[1], span.Box[2], span.Box[3]},
		})
	}
	return hits, nil
}

func (backend PostgresBackend) ControlJob(ctx context.Context, id, action string) error {
	if !uuid.MatchString(id) {
		return ErrNotFound
	}
	var query string
	switch action {
	case "cancel":
		query = "SELECT orchestrator.cancel_pdf_job($1, $2)"
	case "retry":
		query = "SELECT orchestrator.retry_pdf_job($1, $2)"
	default:
		return ErrInvalid
	}
	var applied bool
	if err := backend.Jobs.QueryRowContext(ctx, query, localTenant, id).Scan(&applied); err != nil {
		return err
	}
	if applied {
		return nil
	}
	if _, err := backend.Job(ctx, id); err != nil {
		return err
	}
	return ErrJobState
}
