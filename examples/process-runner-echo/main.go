// Command process-runner-echo is a domain-neutral conformance worker for the
// researchctl external-runner protocol. It echoes the requested opaque domain
// and emits one event, trace, metric, artifact, and successful completion.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/go-go-golems/researchctl/pkg/lab"
	"github.com/go-go-golems/researchctl/pkg/lab/processrunner"
)

const (
	runnerName    = "researchctl-echo"
	runnerVersion = "researchctl-echo/v1"
)

func main() {
	decoder := json.NewDecoder(os.Stdin)
	decoder.DisallowUnknownFields()
	var request processrunner.Request
	if err := decoder.Decode(&request); err != nil {
		fatal(err)
	}
	if request.ProtocolVersion != processrunner.ProtocolVersion {
		fatal(fmt.Errorf("unsupported protocol %q", request.ProtocolVersion))
	}
	domain := request.Attempt.Specification.CanonicalIdentity.Domain
	version := request.Attempt.Specification.CanonicalIdentity.DomainSchemaVersion
	frames := []processrunner.Frame{
		{Type: "hello", Hello: &processrunner.Hello{
			ProtocolVersion: processrunner.ProtocolVersion,
			Runner:          lab.RunnerRecord{Name: runnerName, ResolvedVersion: runnerVersion},
			Domains:         []lab.DomainVersion{{Domain: domain, SchemaVersion: version}},
		}},
		{Type: "event", Event: &lab.EventInput{Type: "echo.started", Payload: json.RawMessage(`{"inputCount":0}`)}},
		{Type: "trace", Trace: &lab.TraceInput{Kind: "echo.trace.v1", Value: json.RawMessage(`{"message":"echo"}`)}},
		{Type: "metric", Metric: &lab.MetricInput{Name: "echo.count", Value: json.RawMessage(`1`), Unit: "items"}},
		{Type: "artifact", Artifact: &processrunner.ArtifactFrame{
			Role: "echo-output", Kind: "echo-json", Name: "echo.json", MediaType: "application/json", Data: []byte("{}\n"),
		}},
		{Type: "complete", Complete: &processrunner.CompleteFrame{Status: "succeeded", Payload: json.RawMessage(`{"echoed":true}`)}},
	}
	encoder := json.NewEncoder(os.Stdout)
	for _, frame := range frames {
		if err := encoder.Encode(frame); err != nil {
			fatal(err)
		}
	}
}

func fatal(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
