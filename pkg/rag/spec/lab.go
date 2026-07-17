package spec

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

// BuildSpecification validates and normalizes the RAG domain value, validates
// the immutable input-role envelope, and lets the core derive the authoritative
// execution specification ID.
func BuildSpecification(input Specification, inputs []lab.ArtifactRef, provenance json.RawMessage) (lab.SpecificationRecord, error) {
	normalized := Normalize(input)
	if validation := ValidateStructural(&normalized); !validation.OK() {
		return lab.SpecificationRecord{}, validation.Error()
	}
	if err := ValidateInputEnvelope(normalized, inputs); err != nil {
		return lab.SpecificationRecord{}, err
	}
	domainConfig, err := lab.CanonicalJSON(normalized)
	if err != nil {
		return lab.SpecificationRecord{}, fmt.Errorf("canonicalize RAG domain config: %w", err)
	}
	if len(provenance) == 0 {
		provenance = json.RawMessage(`{}`)
	}
	canonicalProvenance, err := lab.CanonicalizeJSON(provenance)
	if err != nil {
		return lab.SpecificationRecord{}, fmt.Errorf("canonicalize RAG provenance: %w", err)
	}
	var provenanceObject map[string]any
	if err := json.Unmarshal(canonicalProvenance, &provenanceObject); err != nil || provenanceObject == nil {
		return lab.SpecificationRecord{}, fmt.Errorf("RAG provenance must be a JSON object")
	}
	provenance = canonicalProvenance
	normalizedInputs := append([]lab.ArtifactRef(nil), inputs...)
	sort.Slice(normalizedInputs, func(i, j int) bool { return normalizedInputs[i].Role < normalizedInputs[j].Role })
	identity := lab.ExecutionIdentity{
		SchemaVersion:       lab.ExecutionSpecSchemaVersion,
		IdentityScheme:      lab.ExecutionIdentityScheme,
		Domain:              Domain,
		DomainSchemaVersion: DomainSchemaVersion,
		Inputs:              normalizedInputs,
		DomainConfig:        domainConfig,
		RequestedMeasures:   RequestedMeasures(normalized.Metrics),
		Factors:             json.RawMessage(`{}`),
	}
	id, _, err := lab.ExecutionID(identity)
	if err != nil {
		return lab.SpecificationRecord{}, err
	}
	return lab.SpecificationRecord{
		ID:                id,
		IdentityScheme:    lab.ExecutionIdentityScheme,
		CanonicalIdentity: identity,
		DisplayName:       normalized.Name,
		Provenance:        provenance,
		Labels:            map[string]string{"domain": Domain, "datasetSplit": normalized.Dataset.Split},
	}, nil
}

func RequestedMeasures(plan MetricPlan) []lab.MeasureDefinition {
	measures := []lab.MeasureDefinition{
		{Name: "rag.query_count", ValueKind: "number", Unit: "queries", Required: true},
		{Name: "rag.answerable_query_count", ValueKind: "number", Unit: "queries", Required: true},
	}
	if plan.MRR {
		measures = append(measures, lab.MeasureDefinition{Name: "rag.mean_reciprocal_rank", ValueKind: "number", Unit: "ratio", Required: true})
	}
	for _, cutoff := range normalizedPositiveInts(plan.RecallAt) {
		measures = append(measures, cutoffMeasure("rag.mean_relevant_document_recall_at_%d", cutoff))
	}
	for _, cutoff := range normalizedPositiveInts(plan.PrecisionAt) {
		measures = append(measures, cutoffMeasure("rag.mean_precision_at_%d", cutoff))
	}
	for _, cutoff := range normalizedPositiveInts(plan.NDCGAt) {
		measures = append(measures, cutoffMeasure("rag.mean_ndcg_at_%d", cutoff))
	}
	measures = append(measures, lab.MeasureDefinition{Name: "rag.wall_clock_duration_ms", ValueKind: "number", Unit: "ms", Required: true})
	return measures
}

func cutoffMeasure(format string, cutoff int) lab.MeasureDefinition {
	config, _ := lab.CanonicalJSON(map[string]int{"cutoff": cutoff})
	return lab.MeasureDefinition{Name: fmt.Sprintf(format, cutoff), ValueKind: "number", Unit: "ratio", Required: true, Config: config}
}

// ValidateInputEnvelope checks role/kind presence and channel requirements. Deep
// parent-manifest lineage is intentionally delegated to the read-only resolver,
// which has access to verified manifests rather than mutable prototype columns.
func ValidateInputEnvelope(specification Specification, inputs []lab.ArtifactRef) error {
	byRole := map[string]lab.ArtifactRef{}
	for i, input := range inputs {
		if !KnownInputRole(input.Role) {
			return fmt.Errorf("RAG_INPUT_ROLE: inputs[%d].role %q is unknown", i, input.Role)
		}
		if _, exists := byRole[input.Role]; exists {
			return fmt.Errorf("RAG_INPUT_DUPLICATE: inputs[%d].role %q is duplicated", i, input.Role)
		}
		byRole[input.Role] = input
	}
	required := []struct {
		role string
		kind string
	}{
		{InputRoleCorpusSnapshot, InputKindCorpusSnapshot},
		{InputRoleChunkSet, InputKindChunkSet},
		{InputRoleEvaluationDataset, InputKindEvaluationDataset},
	}
	needsBM25, needsVector := false, false
	for _, channel := range specification.Retrieval.Channels {
		needsBM25 = needsBM25 || channel.Backend == BackendBM25
		needsVector = needsVector || channel.Backend == BackendVector
	}
	if needsBM25 {
		required = append(required, struct{ role, kind string }{InputRoleBM25Index, InputKindBM25Index})
	}
	if needsVector {
		required = append(required, struct{ role, kind string }{InputRoleEmbeddingSet, InputKindEmbeddingSet})
	}
	if specification.Retrieval.Reranking != nil {
		if model, ok := byRole[InputRoleRerankerModel]; ok && model.Kind != InputKindModel {
			return fmt.Errorf("RAG_INPUT_KIND: role %q expects kind %q, got %q", InputRoleRerankerModel, InputKindModel, model.Kind)
		}
	}
	for _, expected := range required {
		input, ok := byRole[expected.role]
		if !ok {
			return fmt.Errorf("RAG_INPUT_REQUIRED: role %q is required", expected.role)
		}
		if input.Kind != expected.kind {
			return fmt.Errorf("RAG_INPUT_KIND: role %q expects kind %q, got %q", expected.role, expected.kind, input.Kind)
		}
	}
	if err := lab.ValidateExecutionIdentity(lab.ExecutionIdentity{
		SchemaVersion:       lab.ExecutionSpecSchemaVersion,
		IdentityScheme:      lab.ExecutionIdentityScheme,
		Domain:              Domain,
		DomainSchemaVersion: DomainSchemaVersion,
		Inputs:              inputs,
		DomainConfig:        json.RawMessage(`{}`),
		RequestedMeasures:   []lab.MeasureDefinition{},
		Factors:             json.RawMessage(`{}`),
	}); err != nil {
		return fmt.Errorf("RAG_INPUT_INVALID: %w", err)
	}
	return nil
}

// InputRoles returns stable role names for documentation, schema generation,
// and callers that need to detect unknown roles without learning core storage.
func InputRoles() []string {
	roles := []string{
		InputRoleCorpusSnapshot, InputRoleChunkSet, InputRoleBM25Index,
		InputRoleEmbeddingSet, InputRoleEvaluationDataset,
		InputRoleRepresentationSet, InputRoleRerankerModel,
	}
	sort.Strings(roles)
	return roles
}

func KnownInputRole(role string) bool {
	roles := InputRoles()
	trimmed := strings.TrimSpace(role)
	index := sort.SearchStrings(roles, trimmed)
	return index < len(roles) && roles[index] == trimmed
}
