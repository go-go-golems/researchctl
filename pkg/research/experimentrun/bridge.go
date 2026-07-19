package experimentrun

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/codesign/artifacts"
	"github.com/go-go-golems/researchctl/pkg/research/graph"
	researchspec "github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/go-go-golems/researchctl/pkg/research/validate"
)

type Options struct {
	ManifestPath string
}

type ProjectPatchPlan struct {
	ProjectName  string          `json:"projectName" yaml:"projectName"`
	ExperimentID researchspec.ID `json:"experimentId" yaml:"experimentId"`
	ManifestPath string          `json:"manifestPath" yaml:"manifestPath"`
	Patches      []ProjectPatch  `json:"patches" yaml:"patches"`
}

type ProjectPatch struct {
	Operation string `json:"operation" yaml:"operation"`
	Path      string `json:"path" yaml:"path"`
	Reason    string `json:"reason" yaml:"reason"`
	Value     any    `json:"value" yaml:"value"`
}

func PlanManifestImport(project *researchspec.ResearchProjectSpec, manifest *artifacts.RunManifest, opts Options) (ProjectPatchPlan, error) {
	if manifest == nil {
		return ProjectPatchPlan{}, fmt.Errorf("manifest is nil")
	}
	if res := validate.ValidateProject(project); !res.OK() {
		return ProjectPatchPlan{}, fmt.Errorf("project structural validation failed with %d issue(s)", len(res.Issues))
	}
	idx := graph.NewIndex(project)
	node, ok := idx.Find(researchspec.ID(manifest.ExperimentID))
	if !ok {
		return ProjectPatchPlan{}, fmt.Errorf("experiment %q not found", manifest.ExperimentID)
	}
	experiment, ok := node.Source.(*researchspec.ExperimentSpec)
	if !ok {
		return ProjectPatchPlan{}, fmt.Errorf("entity %q is a %s, not an experiment", manifest.ExperimentID, node.Kind)
	}
	plan := ProjectPatchPlan{ProjectName: project.Name, ExperimentID: experiment.ID, ManifestPath: opts.ManifestPath}
	evidence := researchspec.EvidenceSpec{
		ID:           StableEvidenceID(experiment.ID, manifest.RunID),
		Summary:      fmt.Sprintf("Codesign %s run %s for %s", manifest.Backend, manifest.RunID, experiment.Title),
		Kind:         "codesign_run_manifest",
		Status:       researchspec.EvidenceProcessed,
		Supports:     append([]researchspec.ID(nil), experiment.Hypotheses...),
		ArtifactRefs: []string{opts.ManifestPath},
		Metadata: researchspec.JsonObject{
			"backend":    manifest.Backend,
			"runId":      manifest.RunID,
			"eventCount": manifest.EventCount,
			"metrics":    manifest.Metrics,
		},
	}
	plan.Patches = append(plan.Patches, ProjectPatch{Operation: "add-evidence", Path: "evidence", Reason: "codesign run manifest can be attached as processed evidence", Value: evidence})
	if requiredMetricsPresent(*experiment, manifest) && experiment.Status != researchspec.StatusReview && experiment.Status != researchspec.StatusDone {
		plan.Patches = append(plan.Patches, ProjectPatch{Operation: "update-experiment-status", Path: node.Path + ".status", Reason: "manifest contains all required experiment metrics", Value: researchspec.StatusReview})
	}
	return plan, nil
}

func requiredMetricsPresent(experiment researchspec.ExperimentSpec, manifest *artifacts.RunManifest) bool {
	required := map[string]bool{}
	for _, metric := range experiment.Metrics {
		if metric.Required {
			required[metric.Name] = false
		}
	}
	if len(required) == 0 {
		return false
	}
	for _, metric := range manifest.Metrics {
		if _, ok := required[metric.ID]; ok {
			required[metric.ID] = true
		}
	}
	for _, ok := range required {
		if !ok {
			return false
		}
	}
	return true
}

var unsafeID = regexp.MustCompile(`[^A-Za-z0-9]+`)

func StableEvidenceID(experimentID researchspec.ID, runID string) researchspec.ID {
	segment := strings.Trim(unsafeID.ReplaceAllString(runID, "-"), "-")
	if segment == "" {
		segment = "run"
	}
	return researchspec.ID("EVD-" + string(experimentID) + "-" + segment)
}
