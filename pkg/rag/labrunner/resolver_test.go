package labrunner_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-go-golems/researchctl/pkg/rag/labrunner"
	ragspec "github.com/go-go-golems/researchctl/pkg/rag/spec"
	_ "github.com/mattn/go-sqlite3"
)

func TestTTCCatalogReadOnlyResolutionAndLineage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rag.db")
	seedTTC(t, path)
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := labrunner.OpenTTCSQLiteCatalog(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	resolver := &labrunner.VerifiedInputResolver{Catalog: catalog}
	references := []labrunner.InputReference{
		catalogRef(ragspec.InputRoleCorpusSnapshot, ragspec.InputKindCorpusSnapshot, "corpus"),
		catalogRef(ragspec.InputRoleChunkSet, ragspec.InputKindChunkSet, "chunks"),
		catalogRef(ragspec.InputRoleBM25Index, ragspec.InputKindBM25Index, "bm25"),
		catalogRef(ragspec.InputRoleEmbeddingSet, ragspec.InputKindEmbeddingSet, "embeddings"),
		catalogRef(ragspec.InputRoleEvaluationDataset, ragspec.InputKindEvaluationDataset, "evaluation"),
	}
	resolved, err := resolver.Resolve(context.Background(), references)
	if err != nil {
		t.Fatal(err)
	}
	if err := labrunner.ValidateResolvedLineage(resolved); err != nil {
		t.Fatal(err)
	}
	if resolved.ByRole[ragspec.InputRoleEvaluationDataset].Metadata["status"] != "candidate" {
		t.Fatalf("evaluation metadata = %#v", resolved.ByRole[ragspec.InputRoleEvaluationDataset].Metadata)
	}
	if err := catalog.Close(); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		t.Fatalf("read-only catalog changed: before=%v after=%v", before, after)
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, err := os.Stat(path + suffix); !os.IsNotExist(err) {
			t.Fatalf("read-only resolver created %s", path+suffix)
		}
	}
}

func TestTTCCatalogReadsCommittedRecordsStillInWAL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rag.db")
	seedTTC(t, path)
	writer, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = writer.Close() }()
	if _, err := writer.Exec(`PRAGMA journal_mode=WAL; PRAGMA wal_autocheckpoint=0;`); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Exec(`INSERT INTO evaluation_datasets VALUES('evaluation-in-wal','corpus','candidate','{}')`); err != nil {
		t.Fatal(err)
	}
	catalog, err := labrunner.OpenTTCSQLiteCatalog(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = catalog.Close() }()
	resolved, err := catalog.ResolveCatalog(context.Background(), catalogRef(ragspec.InputRoleEvaluationDataset, ragspec.InputKindEvaluationDataset, "evaluation-in-wal"))
	if err != nil {
		t.Fatalf("read committed WAL record: %v", err)
	}
	if resolved.ID != "evaluation-in-wal" {
		t.Fatalf("resolved = %#v", resolved)
	}
}

func TestTTCCatalogRejectsLineageMismatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rag.db")
	seedTTC(t, path)
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE evaluation_datasets SET corpus_snapshot_id='other'`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	catalog, err := labrunner.OpenTTCSQLiteCatalog(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = catalog.Close() }()
	resolver := &labrunner.VerifiedInputResolver{Catalog: catalog}
	resolved, err := resolver.Resolve(context.Background(), []labrunner.InputReference{
		catalogRef(ragspec.InputRoleCorpusSnapshot, ragspec.InputKindCorpusSnapshot, "corpus"),
		catalogRef(ragspec.InputRoleChunkSet, ragspec.InputKindChunkSet, "chunks"),
		catalogRef(ragspec.InputRoleEvaluationDataset, ragspec.InputKindEvaluationDataset, "evaluation"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := labrunner.ValidateResolvedLineage(resolved); err == nil {
		t.Fatal("expected evaluation lineage mismatch")
	}
}

func catalogRef(role, kind, id string) labrunner.InputReference {
	return labrunner.InputReference{Role: role, Kind: kind, CatalogSource: labrunner.TTCCatalogNamespace, CatalogID: id}
}

func seedTTC(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	statements := []string{
		`CREATE TABLE corpus_snapshots(id TEXT PRIMARY KEY, manifest_json TEXT NOT NULL)`,
		`CREATE TABLE chunk_sets(id TEXT PRIMARY KEY, corpus_snapshot_id TEXT NOT NULL, manifest_json TEXT NOT NULL)`,
		`CREATE TABLE retrieval_artifacts(id TEXT PRIMARY KEY, chunk_set_id TEXT NOT NULL, kind TEXT NOT NULL, manifest_json TEXT NOT NULL)`,
		`CREATE TABLE embedding_sets(id TEXT PRIMARY KEY, chunk_set_id TEXT NOT NULL, manifest_json TEXT NOT NULL)`,
		`CREATE TABLE evaluation_datasets(id TEXT PRIMARY KEY, corpus_snapshot_id TEXT NOT NULL, status TEXT NOT NULL, manifest_json TEXT NOT NULL)`,
		`CREATE TABLE representation_sets(id TEXT PRIMARY KEY, chunk_set_id TEXT NOT NULL, manifest_json TEXT NOT NULL)`,
		`INSERT INTO corpus_snapshots VALUES('corpus','{}')`,
		`INSERT INTO chunk_sets VALUES('chunks','corpus','{}')`,
		`INSERT INTO retrieval_artifacts VALUES('bm25','chunks','bm25','{}')`,
		`INSERT INTO embedding_sets VALUES('embeddings','chunks','{}')`,
		`INSERT INTO evaluation_datasets VALUES('evaluation','corpus','candidate','{}')`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	// Ensure modtime granularity cannot hide a write performed by the resolver.
	time.Sleep(10 * time.Millisecond)
}
