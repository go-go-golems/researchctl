package processrunner

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

type collectingSink struct {
	events    []lab.EventInput
	traces    []lab.TraceInput
	metrics   []lab.MetricInput
	artifacts []lab.ArtifactInput
	complete  *lab.AttemptSummary
}

func (s *collectingSink) AppendEvent(_ context.Context, input lab.EventInput) (lab.EventRecord, error) {
	s.events = append(s.events, input)
	return lab.EventRecord{}, nil
}
func (s *collectingSink) RecordArtifact(_ context.Context, input lab.ArtifactInput) (lab.RunArtifact, error) {
	s.artifacts = append(s.artifacts, input)
	return lab.RunArtifact{}, nil
}
func (s *collectingSink) RecordMetric(_ context.Context, input lab.MetricInput) (lab.MetricRecord, error) {
	s.metrics = append(s.metrics, input)
	return lab.MetricRecord{}, nil
}
func (s *collectingSink) RecordTrace(_ context.Context, input lab.TraceInput) (lab.TraceRecord, error) {
	s.traces = append(s.traces, input)
	return lab.TraceRecord{}, nil
}
func (s *collectingSink) CompleteAttempt(_ context.Context, input lab.AttemptSummary) error {
	s.complete = &input
	return nil
}

func TestRunnerDispatchesGenericFramesAndRecordsArtifact(t *testing.T) {
	script := writeScript(t, `#!/bin/sh
cat >/dev/null
printf '%s\n' \
'{"type":"hello","hello":{"protocolVersion":"researchctl-runner-stdio/v1","runner":{"name":"echo","resolvedVersion":"echo/v1"},"domains":[{"domain":"echo","schemaVersion":"echo/v1"}]}}' \
'{"type":"event","event":{"type":"echo.started","payload":{}}}' \
'{"type":"trace","trace":{"kind":"echo.trace.v1","value":{"message":"ok"}}}' \
'{"type":"metric","metric":{"name":"echo.count","value":1,"unit":"items"}}' \
'{"type":"artifact","artifact":{"role":"echo-output","kind":"echo-json","name":"echo.json","mediaType":"application/json","data":"e30K"}}' \
'{"type":"complete","complete":{"status":"succeeded","payload":{"frames":4}}}'
`)
	runner := newTestRunner(t, []string{script})
	sink := &collectingSink{}
	request := testAttemptRequest(t)
	if err := runner.Start(context.Background(), request, sink); err != nil {
		t.Fatal(err)
	}
	if len(sink.events) != 1 || len(sink.traces) != 1 || len(sink.metrics) != 1 || len(sink.artifacts) != 1 {
		t.Fatalf("unexpected observations: %#v", sink)
	}
	if sink.complete == nil || sink.complete.Status != "succeeded" {
		t.Fatalf("completion = %#v", sink.complete)
	}
	artifactPath, err := lab.ResolveArtifactPath(request.ArtifactRoot, sink.artifacts[0].URI)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(artifactPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "{}\n" {
		t.Fatalf("artifact = %q", data)
	}
}

func TestRunnerRequiresHelloAndCompletion(t *testing.T) {
	tests := []struct {
		name   string
		frames string
		want   string
	}{
		{"missing-hello", `'{"type":"complete","complete":{"status":"succeeded","payload":{}}}'`, "HELLO_REQUIRED"},
		{"missing-complete", `'{"type":"hello","hello":{"protocolVersion":"researchctl-runner-stdio/v1","runner":{"name":"echo","resolvedVersion":"echo/v1"},"domains":[{"domain":"echo","schemaVersion":"echo/v1"}]}}'`, "COMPLETE_REQUIRED"},
		{"wrong-domain", `'{"type":"hello","hello":{"protocolVersion":"researchctl-runner-stdio/v1","runner":{"name":"echo","resolvedVersion":"echo/v1"},"domains":[{"domain":"other","schemaVersion":"other/v1"}]}}'`, "PROCESS_RUNNER_DOMAIN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			script := writeScript(t, "#!/bin/sh\ncat >/dev/null\nprintf '%s\\n' "+tt.frames+"\n")
			err := newTestRunner(t, []string{script}).Start(context.Background(), testAttemptRequest(t), &collectingSink{})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want %s", err, tt.want)
			}
		})
	}
}

func TestRunnerRejectsUnknownAndContaminatedFrames(t *testing.T) {
	for _, frame := range []string{
		`not-json`,
		`{"type":"mystery"}`,
		`{"type":"hello","hello":{"protocolVersion":"researchctl-runner-stdio/v1","runner":{"name":"echo","resolvedVersion":"echo/v1"},"domains":[]},"unknown":true}`,
		`{"type":"event","event":{"type":"x","payload":{}},"metric":{"name":"x","value":1}}`,
	} {
		script := writeScript(t, "#!/bin/sh\ncat >/dev/null\nprintf '%s\\n' '"+frame+"'\n")
		err := newTestRunner(t, []string{script}).Start(context.Background(), testAttemptRequest(t), &collectingSink{})
		if err == nil {
			t.Fatalf("expected frame %q to fail", frame)
		}
	}
}

func TestRunnerClassifiesLaunchFailureCancellationAndRedactsStderr(t *testing.T) {
	runner := newTestRunner(t, []string{filepath.Join(t.TempDir(), "missing")})
	err := runner.Start(context.Background(), testAttemptRequest(t), &collectingSink{})
	if !errors.Is(err, lab.ErrLaunchFailure) {
		t.Fatalf("expected launch failure, got %v", err)
	}

	script := writeScript(t, "#!/bin/sh\ncat >/dev/null\nexec sleep 10\n")
	runner = newTestRunner(t, []string{script})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err = runner.Start(ctx, testAttemptRequest(t), &collectingSink{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline, got %v", err)
	}

	secret := "runner-secret-must-not-escape"
	script = writeScript(t, "#!/bin/sh\ncat >/dev/null\necho '"+secret+"' >&2\nexit 7\n")
	runner = newTestRunner(t, []string{script})
	err = runner.Start(context.Background(), testAttemptRequest(t), &collectingSink{})
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Fatalf("stderr leaked: %v", err)
	}
	if !strings.Contains(err.Error(), "content redacted") || !strings.Contains(err.Error(), "stderrSHA256=") {
		t.Fatalf("missing redacted stderr identity: %v", err)
	}
}

func TestRunnerCancellationSignalsWorkerBeforeForcedTermination(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "canceled")
	script := writeScript(t, "#!/bin/sh\ntrap 'touch \""+marker+"\"; exit 0' INT TERM\ncat >/dev/null\nwhile :; do sleep 1 & wait $!; done\n")
	runner, err := New(Config{
		Command:                 []string{script},
		Runner:                  lab.RunnerRecord{Name: "echo", ResolvedVersion: "echo/v1"},
		Domains:                 []lab.DomainVersion{{Domain: "echo", SchemaVersion: "echo/v1"}},
		CancellationGracePeriod: 2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err = runner.Start(ctx, testAttemptRequest(t), &collectingSink{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline, got %v", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("worker did not handle cancellation signal: %v", err)
	}
}

func TestRunnerRejectsArtifactTraversalAndOverwrite(t *testing.T) {
	hello := `{"type":"hello","hello":{"protocolVersion":"researchctl-runner-stdio/v1","runner":{"name":"echo","resolvedVersion":"echo/v1"},"domains":[{"domain":"echo","schemaVersion":"echo/v1"}]}}`
	artifact := `{"type":"artifact","artifact":{"role":"echo-output","kind":"echo-json","name":"echo.json","data":"e30="}}`
	for _, frames := range [][]string{
		{hello, `{"type":"artifact","artifact":{"role":"echo-output","kind":"echo-json","name":"../escape","data":"e30="}}`},
		{hello, artifact, artifact},
	} {
		script := writeScript(t, "#!/bin/sh\ncat >/dev/null\nprintf '%s\\n' '"+strings.Join(frames, "' '")+"'\n")
		err := newTestRunner(t, []string{script}).Start(context.Background(), testAttemptRequest(t), &collectingSink{})
		if err == nil {
			t.Fatalf("expected artifact frames to fail: %v", frames)
		}
	}
}

func TestRunnerRejectsOversizedFramesAndPreservesEarlierObservations(t *testing.T) {
	script := writeScript(t, `#!/bin/sh
cat >/dev/null
printf '%s\n' \
'{"type":"hello","hello":{"protocolVersion":"researchctl-runner-stdio/v1","runner":{"name":"echo","resolvedVersion":"echo/v1"},"domains":[{"domain":"echo","schemaVersion":"echo/v1"}]}}' \
'{"type":"metric","metric":{"name":"echo.count","value":1}}'
printf '%0500d\n' 0
`)
	runner, err := New(Config{
		Command: []string{script}, Runner: lab.RunnerRecord{Name: "echo", ResolvedVersion: "echo/v1"},
		Domains: []lab.DomainVersion{{Domain: "echo", SchemaVersion: "echo/v1"}}, MaxFrameBytes: 256,
	})
	if err != nil {
		t.Fatal(err)
	}
	sink := &collectingSink{}
	err = runner.Start(context.Background(), testAttemptRequest(t), sink)
	if err == nil || !strings.Contains(err.Error(), "PROCESS_RUNNER_READ") {
		t.Fatalf("expected bounded-frame error, got %v", err)
	}
	if len(sink.metrics) != 1 {
		t.Fatalf("earlier observation was lost: %#v", sink.metrics)
	}
}

func TestRunnerRejectsSecretCanariesBeforeAnyObservationEscapes(t *testing.T) {
	secret := "worker-output-secret-canary"
	hello := `{"type":"hello","hello":{"protocolVersion":"researchctl-runner-stdio/v1","runner":{"name":"echo","resolvedVersion":"echo/v1"},"domains":[{"domain":"echo","schemaVersion":"echo/v1"}]}}`
	leaks := []string{
		`{"type":"event","event":{"type":"echo.secret","payload":{"value":"` + secret + `"}}}`,
		`{"type":"trace","trace":{"kind":"echo.secret.v1","value":{"value":"` + secret + `"}}}`,
		`{"type":"metric","metric":{"name":"echo.secret","value":"` + secret + `"}}`,
		`{"type":"artifact","artifact":{"role":"echo-output","kind":"echo-secret","name":"secret.bin","data":"` + base64.StdEncoding.EncodeToString([]byte(secret)) + `"}}`,
		`{"type":"error","error":{"code":"SECRET","message":"` + secret + `"}}`,
		`{"type":"complete","complete":{"status":"failed","payload":{"value":"` + secret + `"}}}`,
	}
	for _, leak := range leaks {
		script := writeScript(t, "#!/bin/sh\ncat >/dev/null\nprintf '%s\\n' '"+hello+"' '"+leak+"'\n")
		runner, err := New(Config{
			Command: []string{script}, SecretCanaries: []string{secret},
			Runner:  lab.RunnerRecord{Name: "echo", ResolvedVersion: "echo/v1"},
			Domains: []lab.DomainVersion{{Domain: "echo", SchemaVersion: "echo/v1"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		sink := &collectingSink{}
		err = runner.Start(context.Background(), testAttemptRequest(t), sink)
		if err == nil || strings.Contains(err.Error(), secret) || !strings.Contains(err.Error(), "SECRET_OUTPUT") {
			t.Fatalf("secret rejection = %v", err)
		}
		if len(sink.events)+len(sink.traces)+len(sink.metrics)+len(sink.artifacts) != 0 || sink.complete != nil {
			t.Fatalf("secret observation escaped: %#v", sink)
		}
	}
}

func TestRunnerDoesNotCommitCompletionBeforeSuccessfulExit(t *testing.T) {
	script := writeScript(t, `#!/bin/sh
cat >/dev/null
printf '%s\n' \
'{"type":"hello","hello":{"protocolVersion":"researchctl-runner-stdio/v1","runner":{"name":"echo","resolvedVersion":"echo/v1"},"domains":[{"domain":"echo","schemaVersion":"echo/v1"}]}}' \
'{"type":"complete","complete":{"status":"succeeded","payload":{}}}'
exit 9
`)
	sink := &collectingSink{}
	err := newTestRunner(t, []string{script}).Start(context.Background(), testAttemptRequest(t), sink)
	if err == nil || sink.complete != nil {
		t.Fatalf("completion was committed before successful exit: err=%v complete=%#v", err, sink.complete)
	}
}

func newTestRunner(t *testing.T, command []string) *Runner {
	t.Helper()
	runner, err := New(Config{
		Command: command,
		Runner:  lab.RunnerRecord{Name: "echo", ResolvedVersion: "echo/v1"},
		Domains: []lab.DomainVersion{{Domain: "echo", SchemaVersion: "echo/v1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return runner
}

func testAttemptRequest(t *testing.T) lab.AttemptRequest {
	t.Helper()
	identity := lab.ExecutionIdentity{
		SchemaVersion:       lab.ExecutionSpecSchemaVersion,
		IdentityScheme:      lab.ExecutionIdentityScheme,
		Domain:              "echo",
		DomainSchemaVersion: "echo/v1",
		Inputs:              []lab.ArtifactRef{},
		DomainConfig:        json.RawMessage(`{"message":"hello"}`),
		RequestedMeasures:   []lab.MeasureDefinition{},
		Factors:             json.RawMessage(`{}`),
	}
	id, _, err := lab.ExecutionID(identity)
	if err != nil {
		t.Fatal(err)
	}
	return lab.AttemptRequest{
		Specification: lab.SpecificationRecord{
			ID: id, IdentityScheme: lab.ExecutionIdentityScheme, CanonicalIdentity: identity,
			DisplayName: "echo", Provenance: json.RawMessage(`{}`), Labels: map[string]string{},
		},
		Run:          lab.RunRecord{ID: "run-echo", ReplicateIndex: 1, CreatedAt: "2026-07-17T00:00:00Z"},
		AttemptID:    "attempt-echo",
		AttemptIndex: 1,
		ArtifactRoot: t.TempDir(),
	}
}

func writeScript(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "runner.sh")
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}
