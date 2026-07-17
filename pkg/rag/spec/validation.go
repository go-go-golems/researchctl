package spec

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	IssueNilSpecification      = "RAG_SPEC_NIL"
	IssueUnsupportedSchema     = "RAG_SCHEMA_UNSUPPORTED"
	IssueRequired              = "RAG_REQUIRED"
	IssueInvalidName           = "RAG_NAME_INVALID"
	IssueDuplicateName         = "RAG_NAME_DUPLICATE"
	IssueInvalidValue          = "RAG_VALUE_INVALID"
	IssueUnknownReference      = "RAG_REFERENCE_UNKNOWN"
	IssueUnsupportedCapability = "RAG_EXECUTION_UNSUPPORTED"
	IssueEmbedderRequired      = "RAG_EMBEDDER_REQUIRED"
	IssueRerankerRequired      = "RAG_RERANKER_REQUIRED"
)

var contractNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)

type Issue struct {
	Code    string `json:"code" yaml:"code"`
	Path    string `json:"path" yaml:"path"`
	Message string `json:"message" yaml:"message"`
}

type ValidationResult struct {
	Issues []Issue `json:"issues" yaml:"issues"`
}

func (r ValidationResult) OK() bool { return len(r.Issues) == 0 }

func (r ValidationResult) Error() error {
	if r.OK() {
		return nil
	}
	return fmt.Errorf("RAG specification has %d validation issue(s): %v", len(r.Issues), r.Issues)
}

func (r *ValidationResult) add(code, path, message string) {
	r.Issues = append(r.Issues, Issue{Code: code, Path: path, Message: message})
}

// Normalize returns a copy with set-like fields sorted and deduplicated. It
// deliberately preserves representation and channel order because those lists
// are author-visible execution/trace order in v1.
func Normalize(input Specification) Specification {
	result := input
	result.Metrics.RecallAt = normalizedPositiveInts(input.Metrics.RecallAt)
	result.Metrics.PrecisionAt = normalizedPositiveInts(input.Metrics.PrecisionAt)
	result.Metrics.NDCGAt = normalizedPositiveInts(input.Metrics.NDCGAt)
	result.Retrieval.Filter = normalizeFilter(input.Retrieval.Filter)
	result.Retrieval.Channels = append([]Channel(nil), input.Retrieval.Channels...)
	for i := range result.Retrieval.Channels {
		result.Retrieval.Channels[i].Filter = normalizeFilter(result.Retrieval.Channels[i].Filter)
	}
	if len(result.Tags) == 0 {
		result.Tags = nil
	}
	return result
}

func ValidateStructural(input *Specification) ValidationResult {
	var result ValidationResult
	if input == nil {
		result.add(IssueNilSpecification, "$", "specification is required")
		return result
	}
	if input.SchemaVersion != SchemaVersion {
		result.add(IssueUnsupportedSchema, "$.schemaVersion", fmt.Sprintf("expected %q", SchemaVersion))
	}
	requireName(&result, "$.name", input.Name)
	if strings.TrimSpace(input.Dataset.Split) == "" {
		result.add(IssueRequired, "$.dataset.split", "dataset split is required")
	}

	representations := map[string]Representation{}
	if len(input.Representations) == 0 {
		result.add(IssueRequired, "$.representations", "at least one representation is required")
	}
	for i, representation := range input.Representations {
		path := fmt.Sprintf("$.representations[%d]", i)
		requireName(&result, path+".name", representation.Name)
		if _, exists := representations[representation.Name]; exists && representation.Name != "" {
			result.add(IssueDuplicateName, path+".name", fmt.Sprintf("duplicate representation %q", representation.Name))
		}
		representations[representation.Name] = representation
		switch representation.Kind {
		case RepresentationRawChunks, RepresentationSummary, RepresentationQuestions:
		default:
			result.add(IssueInvalidValue, path+".kind", fmt.Sprintf("unsupported representation kind %q", representation.Kind))
		}
	}

	channels := map[string]Channel{}
	if len(input.Retrieval.Channels) == 0 {
		result.add(IssueRequired, "$.retrieval.channels", "at least one retrieval channel is required")
	}
	for i, channel := range input.Retrieval.Channels {
		path := fmt.Sprintf("$.retrieval.channels[%d]", i)
		requireName(&result, path+".name", channel.Name)
		if _, exists := channels[channel.Name]; exists && channel.Name != "" {
			result.add(IssueDuplicateName, path+".name", fmt.Sprintf("duplicate channel %q", channel.Name))
		}
		channels[channel.Name] = channel
		switch channel.Backend {
		case BackendBM25, BackendVector:
		default:
			result.add(IssueInvalidValue, path+".backend", fmt.Sprintf("unsupported backend %q", channel.Backend))
		}
		if _, exists := representations[channel.Representation]; !exists {
			result.add(IssueUnknownReference, path+".representation", fmt.Sprintf("unknown representation %q", channel.Representation))
		}
		if channel.TopK < 1 || channel.TopK > 10000 {
			result.add(IssueInvalidValue, path+".topK", "topK must be between 1 and 10000")
		}
		validateFilter(&result, path+".filter", channel.Filter)
	}
	validateFilter(&result, "$.retrieval.filter", input.Retrieval.Filter)

	if len(input.Retrieval.Channels) > 1 && input.Retrieval.Fusion == nil {
		result.add(IssueRequired, "$.retrieval.fusion", "fusion is required for multiple channels")
	}
	if input.Retrieval.Fusion != nil {
		if input.Retrieval.Fusion.Kind != FusionRRF {
			result.add(IssueInvalidValue, "$.retrieval.fusion.kind", fmt.Sprintf("unsupported fusion kind %q", input.Retrieval.Fusion.Kind))
		}
		if input.Retrieval.Fusion.RankConstant < 1 {
			result.add(IssueInvalidValue, "$.retrieval.fusion.rankConstant", "rankConstant must be positive")
		}
		for name, weight := range input.Retrieval.Fusion.Weights {
			if _, exists := channels[name]; !exists {
				result.add(IssueUnknownReference, "$.retrieval.fusion.weights."+name, "weight refers to an unknown channel")
			}
			if weight <= 0 {
				result.add(IssueInvalidValue, "$.retrieval.fusion.weights."+name, "weight must be positive")
			}
		}
	}

	switch input.Retrieval.Collapse {
	case CollapseNone, CollapseDocument, CollapseParentChunk:
	default:
		result.add(IssueInvalidValue, "$.retrieval.collapse", fmt.Sprintf("unsupported collapse scope %q", input.Retrieval.Collapse))
	}
	if input.Retrieval.Results < 1 || input.Retrieval.Results > 10000 {
		result.add(IssueInvalidValue, "$.retrieval.results", "results must be between 1 and 10000")
	}
	if input.Retrieval.Reranking != nil {
		r := input.Retrieval.Reranking
		requireName(&result, "$.retrieval.reranking.kind", r.Kind)
		if strings.TrimSpace(r.Model) == "" {
			result.add(IssueRequired, "$.retrieval.reranking.model", "reranker model is required")
		}
		if r.CandidateCount < input.Retrieval.Results || r.CandidateCount < 1 {
			result.add(IssueInvalidValue, "$.retrieval.reranking.candidateCount", "candidateCount must be at least retrieval results")
		}
		if r.Results < 1 || r.Results > r.CandidateCount {
			result.add(IssueInvalidValue, "$.retrieval.reranking.results", "reranker results must be positive and no greater than candidateCount")
		}
	}
	validateMetricPlan(&result, input.Metrics)
	return result
}

type Capabilities struct {
	EmbedderConfigured bool
	RerankerConfigured bool
}

// ValidateCapabilities describes the deliberately narrow v1 execution slice.
// Filters remain in the authoring contract for future versions but are rejected
// until every channel applies and traces them.
func ValidateCapabilities(input *Specification, capabilities Capabilities) ValidationResult {
	result := ValidateStructural(input)
	if input == nil || !result.OK() {
		return result
	}
	for i, representation := range input.Representations {
		if representation.Kind != RepresentationRawChunks {
			result.add(IssueUnsupportedCapability, fmt.Sprintf("$.representations[%d].kind", i), "v1 runner executes rawChunks representations only")
		}
	}
	if !input.Retrieval.Filter.Empty() {
		result.add(IssueUnsupportedCapability, "$.retrieval.filter", "filters are not executable until all channels enforce and trace them")
	}
	for i, channel := range input.Retrieval.Channels {
		if !channel.Filter.Empty() {
			result.add(IssueUnsupportedCapability, fmt.Sprintf("$.retrieval.channels[%d].filter", i), "channel filters are not executable until retrieval enforces and traces them")
		}
		if channel.Backend == BackendVector && !capabilities.EmbedderConfigured {
			result.add(IssueEmbedderRequired, fmt.Sprintf("$.retrieval.channels[%d].backend", i), "vector retrieval requires an explicit compatible query embedder")
		}
	}
	if input.Retrieval.Collapse == CollapseParentChunk {
		result.add(IssueUnsupportedCapability, "$.retrieval.collapse", "parentChunk collapse requires materialized parent mappings")
	}
	if input.Retrieval.Reranking != nil && !capabilities.RerankerConfigured {
		result.add(IssueRerankerRequired, "$.retrieval.reranking", "reranking requires an explicit compatible reranker")
	}
	return result
}

func requireName(result *ValidationResult, path, value string) {
	if strings.TrimSpace(value) == "" {
		result.add(IssueRequired, path, "value is required")
	} else if !contractNamePattern.MatchString(value) {
		result.add(IssueInvalidName, path, "value must use letters, digits, dot, underscore, or hyphen and be at most 128 characters")
	}
}

func validateMetricPlan(result *ValidationResult, metrics MetricPlan) {
	switch metrics.RelevanceAt {
	case "1_PARTIAL", "2_SUBSTANTIAL", "3_AUTHORITATIVE":
	default:
		result.add(IssueInvalidValue, "$.metrics.relevanceAt", "relevanceAt must be 1_PARTIAL, 2_SUBSTANTIAL, or 3_AUTHORITATIVE")
	}
	cutoffGroups := []struct {
		name   string
		values []int
	}{{"recallAt", metrics.RecallAt}, {"precisionAt", metrics.PrecisionAt}, {"ndcgAt", metrics.NDCGAt}}
	for _, group := range cutoffGroups {
		seen := map[int]bool{}
		for i, value := range group.values {
			path := fmt.Sprintf("$.metrics.%s[%d]", group.name, i)
			if value < 1 || value > 10000 {
				result.add(IssueInvalidValue, path, "cutoff must be between 1 and 10000")
			}
			if seen[value] {
				result.add(IssueInvalidValue, path, fmt.Sprintf("duplicate cutoff %d", value))
			}
			seen[value] = true
		}
	}
	if !metrics.MRR && len(metrics.RecallAt) == 0 && len(metrics.PrecisionAt) == 0 && len(metrics.NDCGAt) == 0 {
		result.add(IssueRequired, "$.metrics", "at least one metric is required")
	}
}

func validateFilter(result *ValidationResult, path string, filter FilterSpec) {
	groups := []struct {
		name   string
		values []string
	}{{"sourceIds", filter.SourceIDs}, {"documentIds", filter.DocumentIDs}, {"contentTypes", filter.ContentTypes}}
	for _, group := range groups {
		for i, value := range group.values {
			if strings.TrimSpace(value) == "" {
				result.add(IssueInvalidValue, fmt.Sprintf("%s.%s[%d]", path, group.name, i), "filter value must be non-empty")
			}
		}
	}
	for key, value := range filter.MetadataEquals {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			result.add(IssueInvalidValue, path+".metadataEquals", "metadata filter keys and values must be non-empty")
		}
	}
}

func normalizeFilter(input FilterSpec) FilterSpec {
	result := input
	result.SourceIDs = normalizedStrings(input.SourceIDs)
	result.DocumentIDs = normalizedStrings(input.DocumentIDs)
	result.ContentTypes = normalizedStrings(input.ContentTypes)
	if len(result.MetadataEquals) == 0 {
		result.MetadataEquals = nil
	}
	return result
}

func normalizedStrings(input []string) []string {
	seen := map[string]bool{}
	for _, value := range input {
		seen[value] = true
	}
	result := make([]string, 0, len(seen))
	for value := range seen {
		result = append(result, value)
	}
	sort.Strings(result)
	if len(result) == 0 {
		return nil
	}
	return result
}

func normalizedPositiveInts(input []int) []int {
	seen := map[int]bool{}
	for _, value := range input {
		seen[value] = true
	}
	result := make([]int, 0, len(seen))
	for value := range seen {
		result = append(result, value)
	}
	sort.Ints(result)
	if len(result) == 0 {
		return nil
	}
	return result
}
