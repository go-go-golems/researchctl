package labrunner

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"

	"github.com/go-go-golems/researchctl/pkg/lab"
	ragspec "github.com/go-go-golems/researchctl/pkg/rag/spec"
)

const ProcessProtocolVersion = "researchctl-rag-runner-stdio/v1"

type ProcessExecutor struct {
	Command           []string
	CapabilitiesValue Capabilities
}

func (e *ProcessExecutor) Capabilities() Capabilities { return e.CapabilitiesValue }

func (e *ProcessExecutor) Execute(ctx context.Context, request ExecutionRequest, observer Observer) error {
	if e == nil || len(e.Command) == 0 || e.Command[0] == "" {
		return fmt.Errorf("RAG_PROCESS_COMMAND: runner command is required")
	}
	payload, err := json.Marshal(struct {
		ProtocolVersion string           `json:"protocolVersion"`
		Request         ExecutionRequest `json:"request"`
	}{ProcessProtocolVersion, request})
	if err != nil {
		return err
	}
	command := exec.CommandContext(ctx, e.Command[0], e.Command[1:]...)
	command.Stdin = bytes.NewReader(append(payload, '\n'))
	stdout, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		return fmt.Errorf("%w: start RAG process runner: %v", lab.ErrLaunchFailure, err)
	}
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64*1024), 32*1024*1024)
	for scanner.Scan() {
		var frame processFrame
		if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
			_ = command.Process.Kill()
			_ = command.Wait()
			return fmt.Errorf("decode RAG process frame: %w", err)
		}
		if err := dispatchProcessFrame(ctx, observer, frame); err != nil {
			_ = command.Process.Kill()
			_ = command.Wait()
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		_ = command.Process.Kill()
		_ = command.Wait()
		return fmt.Errorf("read RAG process frames: %w", err)
	}
	if err := command.Wait(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("RAG process runner failed: %w: %s", err, stderr.String())
	}
	return nil
}

type processFrame struct {
	Type     string           `json:"type"`
	Event    *Event           `json:"event,omitempty"`
	Trace    *json.RawMessage `json:"trace,omitempty"`
	Metric   *Metric          `json:"metric,omitempty"`
	Artifact *Artifact        `json:"artifact,omitempty"`
	Error    string           `json:"error,omitempty"`
}

func dispatchProcessFrame(ctx context.Context, observer Observer, frame processFrame) error {
	switch frame.Type {
	case "event":
		if frame.Event == nil {
			return fmt.Errorf("RAG_PROCESS_FRAME: event payload is required")
		}
		return observer.Event(ctx, *frame.Event)
	case "trace":
		if frame.Trace == nil {
			return fmt.Errorf("RAG_PROCESS_FRAME: trace payload is required")
		}
		var trace ragspec.QueryTrace
		if err := json.Unmarshal(*frame.Trace, &trace); err != nil {
			return fmt.Errorf("RAG_PROCESS_FRAME: decode query trace: %w", err)
		}
		return observer.QueryTrace(ctx, trace)
	case "metric":
		if frame.Metric == nil {
			return fmt.Errorf("RAG_PROCESS_FRAME: metric payload is required")
		}
		return observer.Metric(ctx, *frame.Metric)
	case "artifact":
		if frame.Artifact == nil {
			return fmt.Errorf("RAG_PROCESS_FRAME: artifact payload is required")
		}
		return observer.Artifact(ctx, *frame.Artifact)
	case "error":
		return fmt.Errorf("RAG process runner: %s", frame.Error)
	default:
		return fmt.Errorf("RAG_PROCESS_FRAME: unsupported frame type %q", frame.Type)
	}
}
