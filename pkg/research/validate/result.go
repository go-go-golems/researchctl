package validate

import (
	"sort"

	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

type Issue struct {
	Severity Severity `json:"severity" yaml:"severity"`
	Code     string   `json:"code" yaml:"code"`
	Path     string   `json:"path" yaml:"path"`
	EntityID spec.ID  `json:"entityId,omitempty" yaml:"entityId,omitempty"`
	Message  string   `json:"message" yaml:"message"`
}

type Result struct {
	Issues []Issue `json:"issues" yaml:"issues"`
}

func (r Result) OK() bool {
	for _, issue := range r.Issues {
		if issue.Severity == SeverityError {
			return false
		}
	}
	return true
}

func (r *Result) Add(issue Issue) {
	if r == nil {
		return
	}
	r.Issues = append(r.Issues, issue)
}

func (r *Result) AddResult(other Result) {
	if r == nil {
		return
	}
	r.Issues = append(r.Issues, other.Issues...)
}

func (r *Result) Error(code, path string, entityID spec.ID, message string) {
	r.Add(Issue{Severity: SeverityError, Code: code, Path: path, EntityID: entityID, Message: message})
}

func (r *Result) Warning(code, path string, entityID spec.ID, message string) {
	r.Add(Issue{Severity: SeverityWarning, Code: code, Path: path, EntityID: entityID, Message: message})
}

func (r *Result) Sort() {
	sort.SliceStable(r.Issues, func(i, j int) bool {
		a, b := r.Issues[i], r.Issues[j]
		if a.Severity != b.Severity {
			return severityRank(a.Severity) < severityRank(b.Severity)
		}
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		return a.Message < b.Message
	})
}

func severityRank(s Severity) int {
	switch s {
	case SeverityError:
		return 0
	case SeverityWarning:
		return 1
	case SeverityInfo:
		return 2
	default:
		return 3
	}
}
