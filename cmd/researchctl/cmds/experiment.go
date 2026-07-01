package cmds

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/codesign/artifacts"
	"github.com/go-go-golems/researchctl/pkg/codesign/builtin"
	"github.com/go-go-golems/researchctl/pkg/codesign/simulator"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
	"github.com/go-go-golems/researchctl/pkg/codesign/sweeps"
	"github.com/go-go-golems/researchctl/pkg/research/experimentrun"
	"github.com/go-go-golems/researchctl/pkg/research/graph"
	"github.com/go-go-golems/researchctl/pkg/research/projectio"
	researchspec "github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/spf13/cobra"
)

func NewExperimentCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "experiment", Short: "Run and import CPU/GPU codesign experiments"}
	cmd.AddCommand(NewExperimentRunCommand())
	cmd.AddCommand(NewExperimentRunSweepCommand())
	cmd.AddCommand(NewExperimentScaffoldRunCommand())
	cmd.AddCommand(NewExperimentImportManifestCommand())
	return cmd
}

func NewExperimentRunCommand() *cobra.Command {
	var outDir string
	var output string
	var writeEvents bool
	var runID string
	cmd := &cobra.Command{
		Use:   "run <run-spec.yaml>",
		Short: "Run a CodesignRun spec with the built-in CPU simulator",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			runSpec, err := codesignspec.ReadRun(args[0])
			if err != nil {
				return err
			}
			if result := codesignspec.ValidateRun(runSpec); !result.OK() {
				_ = writeOutput(cmd.OutOrStdout(), output, result)
				return fmt.Errorf("codesign run validation failed with %d issue(s)", len(result.Issues))
			}
			reg, err := builtin.NewRegistry()
			if err != nil {
				return err
			}
			opts := []simulator.Option{}
			if strings.TrimSpace(runID) != "" {
				opts = append(opts, simulator.WithRunID(runID))
			}
			runResult, err := simulator.New(reg, opts...).Run(cmd.Context(), runSpec)
			if err != nil {
				return err
			}
			writeResult, err := artifacts.WriteRunArtifacts(outDir, runSpec, runResult, artifacts.WriteOptions{WriteEvents: writeEvents})
			if err != nil {
				return err
			}
			return writeOutput(cmd.OutOrStdout(), output, writeResult)
		},
	}
	cmd.Flags().StringVar(&outDir, "out", ".", "Output root directory for experiment artifacts")
	cmd.Flags().StringVarP(&output, "output", "o", "json", "Output format: json or yaml")
	cmd.Flags().BoolVar(&writeEvents, "events", false, "Write full events.jsonl trace")
	cmd.Flags().StringVar(&runID, "run-id", "", "Override run ID for reproducible tests")
	return cmd
}

func NewExperimentRunSweepCommand() *cobra.Command {
	var outDir string
	var output string
	var writeEvents bool
	cmd := &cobra.Command{
		Use:   "run-sweep <sweep-spec.yaml>",
		Short: "Run a CodesignSweep spec with the built-in CPU simulator",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sweepSpec, err := sweeps.ReadSweep(args[0])
			if err != nil {
				return err
			}
			result, err := sweeps.Execute(cmd.Context(), sweepSpec, sweeps.ExecuteOptions{OutDir: outDir, WriteEvents: writeEvents})
			if err != nil {
				return err
			}
			return writeOutput(cmd.OutOrStdout(), output, result)
		},
	}
	cmd.Flags().StringVar(&outDir, "out", ".", "Output root directory for sweep artifacts")
	cmd.Flags().StringVarP(&output, "output", "o", "json", "Output format: json or yaml")
	cmd.Flags().BoolVar(&writeEvents, "events", false, "Write full events.jsonl traces")
	return cmd
}

func NewExperimentImportManifestCommand() *cobra.Command {
	var output string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "import-manifest <project> <manifest.json>",
		Short: "Plan research graph patches from a codesign run manifest",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !dryRun {
				return fmt.Errorf("import-manifest only supports --dry-run in this phase")
			}
			project, err := projectio.LoadProject(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			manifest, err := artifacts.ReadManifest(args[1])
			if err != nil {
				return err
			}
			plan, err := experimentrun.PlanManifestImport(project, manifest, experimentrun.Options{ManifestPath: args[1]})
			if err != nil {
				return err
			}
			return writeOutput(cmd.OutOrStdout(), output, plan)
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview graph patches without mutating the project")
	cmd.Flags().StringVarP(&output, "output", "o", "json", "Output format: json or yaml")
	return cmd
}

func NewExperimentScaffoldRunCommand() *cobra.Command {
	var outDir string
	var output string
	cmd := &cobra.Command{
		Use:   "scaffold-run <project> <experiment-id>",
		Short: "Write a starter CodesignRun YAML for a research experiment",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			project, err := projectio.LoadProject(context.Background(), args[0])
			if err != nil {
				return err
			}
			experiment, err := findExperiment(project, researchspec.ID(args[1]))
			if err != nil {
				return err
			}
			runSpec := scaffoldRunSpec(experiment)
			path := filepath.Join(outDir, "experiments", safePathSegment(string(experiment.ID)), "run.yaml")
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			f, err := os.Create(path)
			if err != nil {
				return err
			}
			defer func() { _ = f.Close() }()
			if err := codesignspec.WriteRunYAML(f, runSpec); err != nil {
				return err
			}
			return writeOutput(cmd.OutOrStdout(), output, map[string]any{"path": filepath.ToSlash(path), "run": runSpec})
		},
	}
	cmd.Flags().StringVar(&outDir, "out", ".", "Output root directory")
	cmd.Flags().StringVarP(&output, "output", "o", "json", "Output format: json or yaml")
	return cmd
}

func findExperiment(project *researchspec.ResearchProjectSpec, id researchspec.ID) (*researchspec.ExperimentSpec, error) {
	idx := graph.NewIndex(project)
	node, ok := idx.Find(id)
	if !ok {
		return nil, fmt.Errorf("experiment %q not found", id)
	}
	experiment, ok := node.Source.(*researchspec.ExperimentSpec)
	if !ok {
		return nil, fmt.Errorf("entity %q is a %s, not an experiment", id, node.Kind)
	}
	return experiment, nil
}

func scaffoldRunSpec(experiment *researchspec.ExperimentSpec) *codesignspec.RunSpec {
	metrics := []codesignspec.MetricSpec{}
	for _, m := range experiment.Metrics {
		metricType := m.Name
		if metricType == "" {
			continue
		}
		metrics = append(metrics, codesignspec.MetricSpec{ID: m.Name, Type: metricType})
	}
	if len(metrics) == 0 {
		metrics = []codesignspec.MetricSpec{{ID: "latency_p95", Type: "latency_p95"}, {ID: "tasks_by_device", Type: "tasks_by_device"}}
	}
	return &codesignspec.RunSpec{
		SchemaVersion: codesignspec.SupportedSchemaVersion,
		Kind:          codesignspec.KindCodesignRun,
		Name:          experiment.Title,
		ExperimentID:  string(experiment.ID),
		Backend:       "cpu-sim",
		Topology: codesignspec.TopologySpec{Devices: []codesignspec.DeviceSpec{
			{ID: "cpu0", Type: "simple_device", Config: codesignspec.JsonObject{"speed": 1}},
			{ID: "accel0", Type: "simple_device", Config: codesignspec.JsonObject{"speed": 10, "setupNs": 500}},
		}},
		Workload: codesignspec.WorkloadSpec{Type: "fixed", Count: 100, InterarrivalNS: 100, Stages: []codesignspec.StageSpec{{ID: "infer", ComputeUnits: 10000, SupportedDevices: []string{"cpu0", "accel0"}}}},
		Policy:   codesignspec.PolicySpec{ID: "min_finish_time", Type: "min_finish_time"},
		Metrics:  metrics,
	}
}

func safePathSegment(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, string(filepath.Separator), "-"))
	if s == "" {
		return "untitled"
	}
	return s
}
