package spec

import (
	"fmt"
	"sort"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

const (
	CorpusManifestSchema         = "rag-corpus-snapshot-manifest/v1"
	ChunkSetManifestSchema       = "rag-chunk-set-manifest/v1"
	BM25ManifestSchema           = "rag-bm25-index-manifest/v1"
	EmbeddingManifestSchema      = "rag-embedding-set-manifest/v1"
	EvaluationManifestSchema     = "rag-evaluation-dataset-manifest/v1"
	RepresentationManifestSchema = "rag-representation-set-manifest/v1"
)

type CorpusSnapshotManifest struct {
	SchemaVersion       string   `json:"schemaVersion"`
	SourceDigest        string   `json:"sourceDigest"`
	SelectionAlgorithm  string   `json:"selectionAlgorithm"`
	DocumentRevisionIDs []string `json:"documentRevisionIds"`
}

type ChunkSetManifest struct {
	SchemaVersion        string `json:"schemaVersion"`
	CorpusSnapshotDigest string `json:"corpusSnapshotDigest"`
	ChunkPlanDigest      string `json:"chunkPlanDigest"`
	ChunkDataDigest      string `json:"chunkDataDigest"`
	ChunkCount           int    `json:"chunkCount"`
}

type BM25IndexManifest struct {
	SchemaVersion  string         `json:"schemaVersion"`
	ChunkSetDigest string         `json:"chunkSetDigest"`
	Implementation string         `json:"implementation"`
	Config         map[string]any `json:"config"`
	TreeDigest     string         `json:"treeDigest"`
	ChunkCount     int            `json:"chunkCount"`
}

type EmbeddingSetManifest struct {
	SchemaVersion  string         `json:"schemaVersion"`
	ChunkSetDigest string         `json:"chunkSetDigest"`
	Provider       string         `json:"provider"`
	Model          string         `json:"model"`
	ModelRevision  string         `json:"modelRevision,omitempty"`
	Dimensions     int            `json:"dimensions"`
	Config         map[string]any `json:"config"`
	VectorsDigest  string         `json:"vectorsDigest"`
	EmbeddingCount int            `json:"embeddingCount"`
}

type EvaluationDatasetManifest struct {
	SchemaVersion        string `json:"schemaVersion"`
	CorpusSnapshotDigest string `json:"corpusSnapshotDigest"`
	Status               string `json:"status"`
	GradeSchema          string `json:"gradeSchema"`
	CardsDigest          string `json:"cardsDigest"`
	QueryCount           int    `json:"queryCount"`
}

type RepresentationSetManifest struct {
	SchemaVersion  string         `json:"schemaVersion"`
	ChunkSetDigest string         `json:"chunkSetDigest"`
	Kind           string         `json:"kind"`
	Generator      string         `json:"generator"`
	Config         map[string]any `json:"config"`
	ItemsDigest    string         `json:"itemsDigest"`
	ItemCount      int            `json:"itemCount"`
}

// ManifestIdentity uses the same strict canonical JSON implementation as the
// laboratory while keeping the domain manifest schema outside core storage.
func ManifestIdentity(manifest any) (string, []byte, error) {
	return lab.ContentDigestJSON(manifest)
}

type Lineage struct {
	CorpusSnapshotDigest string
	ChunkSetDigest       string
}

// ValidateManifestLineage checks parent digest relationships after manifests
// have independently passed artifact digest verification.
func ValidateManifestLineage(corpusDigest, chunkDigest string, chunk ChunkSetManifest, bm25 *BM25IndexManifest, embedding *EmbeddingSetManifest, evaluation EvaluationDatasetManifest, representations []RepresentationSetManifest) error {
	if chunk.SchemaVersion != ChunkSetManifestSchema || chunk.CorpusSnapshotDigest != corpusDigest {
		return fmt.Errorf("RAG_LINEAGE_CHUNK_SET: chunk set does not reference the selected corpus snapshot")
	}
	if bm25 != nil && (bm25.SchemaVersion != BM25ManifestSchema || bm25.ChunkSetDigest != chunkDigest) {
		return fmt.Errorf("RAG_LINEAGE_BM25: BM25 index does not reference the selected chunk set")
	}
	if embedding != nil && (embedding.SchemaVersion != EmbeddingManifestSchema || embedding.ChunkSetDigest != chunkDigest) {
		return fmt.Errorf("RAG_LINEAGE_EMBEDDING: embedding set does not reference the selected chunk set")
	}
	if evaluation.SchemaVersion != EvaluationManifestSchema || evaluation.CorpusSnapshotDigest != corpusDigest {
		return fmt.Errorf("RAG_LINEAGE_EVALUATION: evaluation dataset does not reference the selected corpus snapshot")
	}
	for index, representation := range representations {
		if representation.SchemaVersion != RepresentationManifestSchema || representation.ChunkSetDigest != chunkDigest {
			return fmt.Errorf("RAG_LINEAGE_REPRESENTATION: representationSets[%d] does not reference the selected chunk set", index)
		}
	}
	return nil
}

func NormalizeCorpusManifest(input CorpusSnapshotManifest) CorpusSnapshotManifest {
	result := input
	result.DocumentRevisionIDs = append([]string(nil), input.DocumentRevisionIDs...)
	sort.Strings(result.DocumentRevisionIDs)
	return result
}
