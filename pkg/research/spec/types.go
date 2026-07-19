package spec

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	SupportedSchemaVersion = 2
	KindResearchProject    = "ResearchProject"
)

type ID string

type Status string

const (
	StatusDraft     Status = "draft"
	StatusPlanned   Status = "planned"
	StatusActive    Status = "active"
	StatusBlocked   Status = "blocked"
	StatusRunning   Status = "running"
	StatusAnalyzing Status = "analyzing"
	StatusReview    Status = "review"
	StatusDone      Status = "done"
	StatusArchived  Status = "archived"
)

type Priority string

const (
	PriorityP0 Priority = "P0"
	PriorityP1 Priority = "P1"
	PriorityP2 Priority = "P2"
	PriorityP3 Priority = "P3"
)

type Confidence string

const (
	ConfidenceLow     Confidence = "low"
	ConfidenceMedium  Confidence = "medium"
	ConfidenceHigh    Confidence = "high"
	ConfidenceUnknown Confidence = "unknown"
)

type JsonValue any
type JsonObject map[string]any

type ResearchProjectSpec struct {
	SchemaVersion int               `json:"schemaVersion" yaml:"schemaVersion"`
	Kind          string            `json:"kind" yaml:"kind"`
	ID            ID                `json:"id" yaml:"id"`
	Name          string            `json:"name" yaml:"name"`
	Description   string            `json:"description,omitempty" yaml:"description,omitempty"`
	Plugins       []PluginUseSpec   `json:"plugins,omitempty" yaml:"plugins,omitempty"`
	Goals         []GoalSpec        `json:"goals,omitempty" yaml:"goals,omitempty"`
	Questions     []QuestionSpec    `json:"questions,omitempty" yaml:"questions,omitempty"`
	Hypotheses    []HypothesisSpec  `json:"hypotheses,omitempty" yaml:"hypotheses,omitempty"`
	WorkPackages  []WorkPackageSpec `json:"workPackages,omitempty" yaml:"workPackages,omitempty"`
	Experiments   []ExperimentSpec  `json:"experiments,omitempty" yaml:"experiments,omitempty"`
	Sources       []SourceSpec      `json:"sources,omitempty" yaml:"sources,omitempty"`
	Evidence      []EvidenceSpec    `json:"evidence,omitempty" yaml:"evidence,omitempty"`
	Decisions     []DecisionSpec    `json:"decisions,omitempty" yaml:"decisions,omitempty"`
	Reports       []ReportSpec      `json:"reports,omitempty" yaml:"reports,omitempty"`
	ReviewRules   []ReviewRuleSpec  `json:"reviewRules,omitempty" yaml:"reviewRules,omitempty"`
	Views         []ViewSpec        `json:"views,omitempty" yaml:"views,omitempty"`
	Metadata      JsonObject        `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

type PluginUseSpec struct {
	Name    string     `json:"name" yaml:"name"`
	Version string     `json:"version,omitempty" yaml:"version,omitempty"`
	Config  JsonObject `json:"config,omitempty" yaml:"config,omitempty"`
}

type GoalSpec struct {
	ID          ID       `json:"id" yaml:"id"`
	Title       string   `json:"title" yaml:"title"`
	Description string   `json:"description,omitempty" yaml:"description,omitempty"`
	Status      Status   `json:"status" yaml:"status"`
	Priority    Priority `json:"priority" yaml:"priority"`
	Asks        []ID     `json:"asks,omitempty" yaml:"asks,omitempty"`
	Tags        []string `json:"tags,omitempty" yaml:"tags,omitempty"`
}

type QuestionSpec struct {
	ID         ID       `json:"id" yaml:"id"`
	Text       string   `json:"text" yaml:"text"`
	Status     Status   `json:"status" yaml:"status"`
	Priority   Priority `json:"priority" yaml:"priority"`
	Hypotheses []ID     `json:"hypotheses,omitempty" yaml:"hypotheses,omitempty"`
	SourceRefs []ID     `json:"sourceRefs,omitempty" yaml:"sourceRefs,omitempty"`
	Tags       []string `json:"tags,omitempty" yaml:"tags,omitempty"`
}

type HypothesisStatus string

const (
	HypothesisOpen         HypothesisStatus = "open"
	HypothesisSupported    HypothesisStatus = "supported"
	HypothesisRejected     HypothesisStatus = "rejected"
	HypothesisInconclusive HypothesisStatus = "inconclusive"
	HypothesisSuperseded   HypothesisStatus = "superseded"
)

type HypothesisSpec struct {
	ID                ID               `json:"id" yaml:"id"`
	Claim             string           `json:"claim" yaml:"claim"`
	Status            HypothesisStatus `json:"status" yaml:"status"`
	Priority          Priority         `json:"priority" yaml:"priority"`
	TestedBy          []ID             `json:"testedBy,omitempty" yaml:"testedBy,omitempty"`
	Evidence          []ID             `json:"evidence,omitempty" yaml:"evidence,omitempty"`
	Decisions         []ID             `json:"decisions,omitempty" yaml:"decisions,omitempty"`
	Confidence        Confidence       `json:"confidence" yaml:"confidence"`
	ReversalCondition string           `json:"reversalCondition,omitempty" yaml:"reversalCondition,omitempty"`
	Tags              []string         `json:"tags,omitempty" yaml:"tags,omitempty"`
}

type WorkPackageSpec struct {
	ID                 ID       `json:"id" yaml:"id"`
	Title              string   `json:"title" yaml:"title"`
	Kind               string   `json:"kind" yaml:"kind"`
	Status             Status   `json:"status" yaml:"status"`
	Priority           Priority `json:"priority" yaml:"priority"`
	Owner              string   `json:"owner,omitempty" yaml:"owner,omitempty"`
	Team               string   `json:"team,omitempty" yaml:"team,omitempty"`
	DependsOn          []ID     `json:"dependsOn,omitempty" yaml:"dependsOn,omitempty"`
	Blocks             []ID     `json:"blocks,omitempty" yaml:"blocks,omitempty"`
	Inputs             []ID     `json:"inputs,omitempty" yaml:"inputs,omitempty"`
	Outputs            []ID     `json:"outputs,omitempty" yaml:"outputs,omitempty"`
	AcceptanceCriteria []string `json:"acceptanceCriteria,omitempty" yaml:"acceptanceCriteria,omitempty"`
	Tags               []string `json:"tags,omitempty" yaml:"tags,omitempty"`
}

type ExperimentSpec struct {
	ID                ID                        `json:"id" yaml:"id"`
	Title             string                    `json:"title" yaml:"title"`
	Status            Status                    `json:"status" yaml:"status"`
	Priority          Priority                  `json:"priority" yaml:"priority"`
	Hypotheses        []ID                      `json:"hypotheses,omitempty" yaml:"hypotheses,omitempty"`
	WorkPackages      []ID                      `json:"workPackages,omitempty" yaml:"workPackages,omitempty"`
	ConfigPath        string                    `json:"configPath,omitempty" yaml:"configPath,omitempty"`
	RunbookPath       string                    `json:"runbookPath,omitempty" yaml:"runbookPath,omitempty"`
	ExpectedArtifacts []ArtifactExpectationSpec `json:"expectedArtifacts,omitempty" yaml:"expectedArtifacts,omitempty"`
	Metrics           []MetricExpectationSpec   `json:"metrics,omitempty" yaml:"metrics,omitempty"`
	SuccessCriteria   []string                  `json:"successCriteria,omitempty" yaml:"successCriteria,omitempty"`
	Tags              []string                  `json:"tags,omitempty" yaml:"tags,omitempty"`
}

type ArtifactExpectationSpec struct {
	Type        string `json:"type" yaml:"type"`
	Required    bool   `json:"required" yaml:"required"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

type MetricExpectationSpec struct {
	Name      string           `json:"name" yaml:"name"`
	Unit      string           `json:"unit,omitempty" yaml:"unit,omitempty"`
	Required  bool             `json:"required" yaml:"required"`
	Threshold *MetricThreshold `json:"threshold,omitempty" yaml:"threshold,omitempty"`
}

type MetricThreshold struct {
	Op    string  `json:"op" yaml:"op"`
	Value float64 `json:"value" yaml:"value"`
}

type SourceStatus string

const (
	SourceUnread    SourceStatus = "unread"
	SourceSkimmed   SourceStatus = "skimmed"
	SourceRead      SourceStatus = "read"
	SourceExtracted SourceStatus = "extracted"
	SourceRejected  SourceStatus = "rejected"
)

type SourceSpec struct {
	ID                ID                `json:"id" yaml:"id"`
	Title             string            `json:"title" yaml:"title"`
	Kind              string            `json:"kind" yaml:"kind"`
	URL               string            `json:"url,omitempty" yaml:"url,omitempty"`
	LocalPath         string            `json:"localPath,omitempty" yaml:"localPath,omitempty"`
	Status            SourceStatus      `json:"status" yaml:"status"`
	Claims            []SourceClaimSpec `json:"claims,omitempty" yaml:"claims,omitempty"`
	LinkedHypotheses  []ID              `json:"linkedHypotheses,omitempty" yaml:"linkedHypotheses,omitempty"`
	LinkedExperiments []ID              `json:"linkedExperiments,omitempty" yaml:"linkedExperiments,omitempty"`
	Tags              []string          `json:"tags,omitempty" yaml:"tags,omitempty"`
}

type SourceClaimSpec struct {
	ID         string     `json:"id" yaml:"id"`
	Text       string     `json:"text" yaml:"text"`
	Confidence Confidence `json:"confidence" yaml:"confidence"`
	Action     string     `json:"action,omitempty" yaml:"action,omitempty"`
}

type EvidenceStatus string

const (
	EvidenceRaw       EvidenceStatus = "raw"
	EvidenceProcessed EvidenceStatus = "processed"
	EvidenceReviewed  EvidenceStatus = "reviewed"
	EvidenceAccepted  EvidenceStatus = "accepted"
	EvidenceRejected  EvidenceStatus = "rejected"
)

type EvidenceSpec struct {
	ID              ID             `json:"id" yaml:"id"`
	Summary         string         `json:"summary" yaml:"summary"`
	Kind            string         `json:"kind" yaml:"kind"`
	Status          EvidenceStatus `json:"status" yaml:"status"`
	Supports        []ID           `json:"supports,omitempty" yaml:"supports,omitempty"`
	Rejects         []ID           `json:"rejects,omitempty" yaml:"rejects,omitempty"`
	InconclusiveFor []ID           `json:"inconclusiveFor,omitempty" yaml:"inconclusiveFor,omitempty"`
	ArtifactRefs    []string       `json:"artifactRefs,omitempty" yaml:"artifactRefs,omitempty"`
	SourceRefs      []ID           `json:"sourceRefs,omitempty" yaml:"sourceRefs,omitempty"`
	Tags            []string       `json:"tags,omitempty" yaml:"tags,omitempty"`
	Metadata        JsonObject     `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

type DecisionStatus string

const (
	DecisionProposed   DecisionStatus = "proposed"
	DecisionAccepted   DecisionStatus = "accepted"
	DecisionRejected   DecisionStatus = "rejected"
	DecisionSuperseded DecisionStatus = "superseded"
)

type DecisionSpec struct {
	ID                ID             `json:"id" yaml:"id"`
	Title             string         `json:"title" yaml:"title"`
	Status            DecisionStatus `json:"status" yaml:"status"`
	Conclusion        string         `json:"conclusion,omitempty" yaml:"conclusion,omitempty"`
	Evidence          []ID           `json:"evidence,omitempty" yaml:"evidence,omitempty"`
	Confidence        Confidence     `json:"confidence" yaml:"confidence"`
	ReversalCondition string         `json:"reversalCondition,omitempty" yaml:"reversalCondition,omitempty"`
	Supersedes        []ID           `json:"supersedes,omitempty" yaml:"supersedes,omitempty"`
	FollowUps         []ID           `json:"followUps,omitempty" yaml:"followUps,omitempty"`
	Tags              []string       `json:"tags,omitempty" yaml:"tags,omitempty"`
}

type ReportSpec struct {
	ID          ID                `json:"id" yaml:"id"`
	Title       string            `json:"title" yaml:"title"`
	Status      Status            `json:"status" yaml:"status"`
	Description string            `json:"description,omitempty" yaml:"description,omitempty"`
	Includes    []ID              `json:"includes,omitempty" yaml:"includes,omitempty"`
	Blocks      []ReportBlockSpec `json:"blocks,omitempty" yaml:"blocks,omitempty"`
	Tags        []string          `json:"tags,omitempty" yaml:"tags,omitempty"`
}

type ReportBlockSpec struct {
	Type    string     `json:"type" yaml:"type"`
	Title   string     `json:"title,omitempty" yaml:"title,omitempty"`
	Refs    []ID       `json:"refs,omitempty" yaml:"refs,omitempty"`
	Options JsonObject `json:"options,omitempty" yaml:"options,omitempty"`
}

type ReviewRuleSpec struct {
	ID          ID         `json:"id" yaml:"id"`
	Name        string     `json:"name" yaml:"name"`
	Type        string     `json:"type" yaml:"type"`
	AppliesTo   []string   `json:"appliesTo,omitempty" yaml:"appliesTo,omitempty"`
	TargetState string     `json:"targetState,omitempty" yaml:"targetState,omitempty"`
	Config      JsonObject `json:"config,omitempty" yaml:"config,omitempty"`
}

type ViewSpec struct {
	ID          ID         `json:"id" yaml:"id"`
	Title       string     `json:"title" yaml:"title"`
	Type        string     `json:"type" yaml:"type"`
	Description string     `json:"description,omitempty" yaml:"description,omitempty"`
	Refs        []ID       `json:"refs,omitempty" yaml:"refs,omitempty"`
	Options     JsonObject `json:"options,omitempty" yaml:"options,omitempty"`
}

func ReadProject(path string) (*ResearchProjectSpec, error) {
	// codeql[go/path-injection] -- ReadProject is intentionally a local-file library API; network-facing callers validate their paths at the boundary.
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		return DecodeProjectJSON(f)
	case ".yaml", ".yml", "":
		return DecodeProjectYAML(f)
	default:
		return nil, fmt.Errorf("unsupported project file extension %q", filepath.Ext(path))
	}
}

func DecodeProjectYAML(r io.Reader) (*ResearchProjectSpec, error) {
	var project ResearchProjectSpec
	dec := yaml.NewDecoder(r)
	dec.KnownFields(true)
	if err := dec.Decode(&project); err != nil {
		return nil, err
	}
	return &project, nil
}

func DecodeProjectJSON(r io.Reader) (*ResearchProjectSpec, error) {
	var project ResearchProjectSpec
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&project); err != nil {
		return nil, err
	}
	return &project, nil
}

func WriteProjectYAML(w io.Writer, project *ResearchProjectSpec) error {
	enc := yaml.NewEncoder(w)
	enc.SetIndent(2)
	if err := enc.Encode(project); err != nil {
		_ = enc.Close()
		return err
	}
	return enc.Close()
}

func WriteProjectJSON(w io.Writer, project *ResearchProjectSpec, pretty bool) error {
	enc := json.NewEncoder(w)
	if pretty {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(project)
}
