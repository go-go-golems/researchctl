package labrunner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-go-golems/researchctl/pkg/lab"
	ragspec "github.com/go-go-golems/researchctl/pkg/rag/spec"
)

type processCollector struct{ events, traces, metrics, artifacts int }

func (c *processCollector) Event(context.Context, Event) error { c.events++; return nil }
func (c *processCollector) QueryTrace(context.Context, ragspec.QueryTrace) error {
	c.traces++
	return nil
}
func (c *processCollector) Metric(context.Context, Metric) error     { c.metrics++; return nil }
func (c *processCollector) Artifact(context.Context, Artifact) error { c.artifacts++; return nil }

func TestProcessExecutorDispatchesNDJSONWithoutShell(t *testing.T) {
	script := filepath.Join(t.TempDir(), "runner.sh")
	content := `#!/bin/sh
cat >/dev/null
printf '%s\n' \
'{"type":"event","event":{"type":"rag.execution.started","payload":{}}}' \
'{"type":"trace","trace":{"schemaVersion":"rag-query-trace/v1","queryCardId":"q","query":"x","datasetSplit":"development","channels":[],"results":[],"relevance":{"expectedDocumentRevisionIds":[],"firstRelevantRank":0,"relevantDocumentRecallAtResults":0},"timing":{"embeddingMilliseconds":0,"retrievalMilliseconds":0,"fusionMilliseconds":0,"rerankingMilliseconds":0,"totalMilliseconds":0}}}' \
'{"type":"metric","metric":{"name":"rag.query_count","value":1,"numericProjection":1,"unit":"queries"}}' \
'{"type":"artifact","artifact":{"role":"rag-metrics","kind":"rag-metrics","name":"metrics.json","data":"e30K"}}'
`
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	collector := &processCollector{}
	executor := &ProcessExecutor{Command: []string{script}}
	if err := executor.Execute(context.Background(), ExecutionRequest{}, collector); err != nil {
		t.Fatal(err)
	}
	if collector.events != 1 || collector.traces != 1 || collector.metrics != 1 || collector.artifacts != 1 {
		t.Fatalf("collector = %#v", collector)
	}
}

func TestProcessExecutorClassifiesLaunchFailureAndCancellation(t *testing.T) {
	err := (&ProcessExecutor{Command: []string{filepath.Join(t.TempDir(), "missing")}}).Execute(context.Background(), ExecutionRequest{}, &processCollector{})
	if !errors.Is(err, lab.ErrLaunchFailure) {
		t.Fatalf("expected launch failure, got %v", err)
	}
	script := filepath.Join(t.TempDir(), "runner.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\ncat >/dev/null\nexec sleep 10\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err = (&ProcessExecutor{Command: []string{script}}).Execute(ctx, ExecutionRequest{}, &processCollector{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}

func TestProcessExecutorRedactsWorkerStderr(t *testing.T) {
	script := filepath.Join(t.TempDir(), "runner.sh")
	secret := "provider-secret-must-not-escape"
	content := "#!/bin/sh\ncat >/dev/null\necho '" + secret + "' >&2\nexit 7\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	err := (&ProcessExecutor{Command: []string{script}}).Execute(context.Background(), ExecutionRequest{}, &processCollector{})
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Fatalf("stderr secret leaked: %v", err)
	}
	if !strings.Contains(err.Error(), "content redacted") || !strings.Contains(err.Error(), "stderrSHA256=") {
		t.Fatalf("missing redacted diagnostic identity: %v", err)
	}
}

func TestProcessExecutorRejectsContaminatedStdout(t *testing.T) {
	script := filepath.Join(t.TempDir(), "runner.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\ncat >/dev/null\necho not-json\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := (&ProcessExecutor{Command: []string{script}}).Execute(context.Background(), ExecutionRequest{}, &processCollector{})
	if err == nil {
		t.Fatal("expected protocol contamination failure")
	}
}
