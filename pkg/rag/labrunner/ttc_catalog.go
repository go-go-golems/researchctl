package labrunner

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"

	ragspec "github.com/go-go-golems/researchctl/pkg/rag/spec"
	_ "github.com/mattn/go-sqlite3"
)

const TTCCatalogNamespace = "rag-eval-ttc"

type TTCSQLiteCatalog struct {
	db *sql.DB
}

// OpenTTCSQLiteCatalog opens the prototype catalog in WAL-aware read-only mode.
// It never runs migrations. The connection must observe committed WAL content;
// SQLite's immutable=1 mode is intentionally not used because it ignores WAL.
func OpenTTCSQLiteCatalog(ctx context.Context, path string) (*TTCSQLiteCatalog, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	query.Set("mode", "ro")
	query.Set("_query_only", "1")
	db, err := sql.Open("sqlite3", "file:"+filepath.ToSlash(absolute)+"?"+query.Encode())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &TTCSQLiteCatalog{db: db}, nil
}

func (c *TTCSQLiteCatalog) Close() error {
	if c == nil || c.db == nil {
		return nil
	}
	return c.db.Close()
}

func (c *TTCSQLiteCatalog) ResolveCatalog(ctx context.Context, reference InputReference) (ResolvedInput, error) {
	if c == nil || c.db == nil {
		return ResolvedInput{}, fmt.Errorf("TTC catalog is closed")
	}
	if reference.CatalogSource != TTCCatalogNamespace {
		return ResolvedInput{}, fmt.Errorf("unsupported catalog namespace %q", reference.CatalogSource)
	}
	id := reference.CatalogID
	resolved := ResolvedInput{Role: reference.Role, Kind: reference.Kind, ID: id, Metadata: map[string]string{}}
	var manifest string
	switch reference.Role {
	case ragspec.InputRoleCorpusSnapshot:
		if err := c.db.QueryRowContext(ctx, `SELECT manifest_json FROM corpus_snapshots WHERE id=?`, id).Scan(&manifest); err != nil {
			return ResolvedInput{}, catalogError(reference, err)
		}
	case ragspec.InputRoleChunkSet:
		var parent string
		if err := c.db.QueryRowContext(ctx, `SELECT corpus_snapshot_id,manifest_json FROM chunk_sets WHERE id=?`, id).Scan(&parent, &manifest); err != nil {
			return ResolvedInput{}, catalogError(reference, err)
		}
		resolved.Metadata["corpusSnapshotId"] = parent
	case ragspec.InputRoleBM25Index:
		var parent, kind string
		if err := c.db.QueryRowContext(ctx, `SELECT chunk_set_id,kind,manifest_json FROM retrieval_artifacts WHERE id=?`, id).Scan(&parent, &kind, &manifest); err != nil {
			return ResolvedInput{}, catalogError(reference, err)
		}
		if kind != "bm25" {
			return ResolvedInput{}, fmt.Errorf("catalog object %q is kind %q, not bm25", id, kind)
		}
		resolved.Metadata["chunkSetId"] = parent
	case ragspec.InputRoleEmbeddingSet:
		var parent string
		if err := c.db.QueryRowContext(ctx, `SELECT chunk_set_id,manifest_json FROM embedding_sets WHERE id=?`, id).Scan(&parent, &manifest); err != nil {
			return ResolvedInput{}, catalogError(reference, err)
		}
		resolved.Metadata["chunkSetId"] = parent
	case ragspec.InputRoleEvaluationDataset:
		var parent, status string
		if err := c.db.QueryRowContext(ctx, `SELECT corpus_snapshot_id,status,manifest_json FROM evaluation_datasets WHERE id=?`, id).Scan(&parent, &status, &manifest); err != nil {
			return ResolvedInput{}, catalogError(reference, err)
		}
		resolved.Metadata["corpusSnapshotId"] = parent
		resolved.Metadata["status"] = status
	case ragspec.InputRoleRepresentationSet:
		var parent string
		if err := c.db.QueryRowContext(ctx, `SELECT chunk_set_id,manifest_json FROM representation_sets WHERE id=?`, id).Scan(&parent, &manifest); err != nil {
			return ResolvedInput{}, catalogError(reference, err)
		}
		resolved.Metadata["chunkSetId"] = parent
	default:
		return ResolvedInput{}, fmt.Errorf("TTC catalog does not resolve role %q", reference.Role)
	}
	resolved.Manifest = []byte(manifest)
	return resolved, nil
}

func ValidateResolvedLineage(inputs ResolvedInputs) error {
	corpus := inputs.ByRole[ragspec.InputRoleCorpusSnapshot]
	chunk := inputs.ByRole[ragspec.InputRoleChunkSet]
	if parent := chunk.Metadata["corpusSnapshotId"]; parent != "" && corpus.ID != "" && parent != corpus.ID {
		return fmt.Errorf("RAG_LINEAGE_CHUNK_SET: chunk set belongs to %q, not %q", parent, corpus.ID)
	}
	for _, role := range []string{ragspec.InputRoleBM25Index, ragspec.InputRoleEmbeddingSet, ragspec.InputRoleRepresentationSet} {
		child, ok := inputs.ByRole[role]
		if !ok {
			continue
		}
		if parent := child.Metadata["chunkSetId"]; parent != "" && chunk.ID != "" && parent != chunk.ID {
			return fmt.Errorf("RAG_LINEAGE_INPUT: %s belongs to %q, not %q", role, parent, chunk.ID)
		}
	}
	if evaluation, ok := inputs.ByRole[ragspec.InputRoleEvaluationDataset]; ok {
		if parent := evaluation.Metadata["corpusSnapshotId"]; parent != "" && corpus.ID != "" && parent != corpus.ID {
			return fmt.Errorf("RAG_LINEAGE_EVALUATION: evaluation belongs to %q, not %q", parent, corpus.ID)
		}
	}
	return nil
}

func catalogError(reference InputReference, err error) error {
	if err == sql.ErrNoRows {
		return fmt.Errorf("catalog object %q for role %q does not exist", reference.CatalogID, reference.Role)
	}
	return fmt.Errorf("resolve catalog object %q for role %q: %w", reference.CatalogID, reference.Role, err)
}
