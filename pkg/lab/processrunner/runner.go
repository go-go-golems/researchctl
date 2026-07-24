package processrunner

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

const defaultMaxFrameBytes = 32 * 1024 * 1024

var artifactLeafPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)

type Config struct {
	Command                 []string
	Environment             []string
	SecretCanaries          []string
	Runner                  lab.RunnerRecord
	Domains                 []lab.DomainVersion
	Resolver                InputResolver
	MaxFrameBytes           int
	CancellationGracePeriod time.Duration
}

type Runner struct {
	config Config
}

func New(config Config) (*Runner, error) {
	if len(config.Command) == 0 || strings.TrimSpace(config.Command[0]) == "" {
		return nil, fmt.Errorf("PROCESS_RUNNER_COMMAND: command is required")
	}
	if strings.TrimSpace(config.Runner.Name) == "" || strings.TrimSpace(config.Runner.ResolvedVersion) == "" {
		return nil, fmt.Errorf("PROCESS_RUNNER_IDENTITY: runner name and resolved version are required")
	}
	if len(config.Domains) == 0 {
		return nil, fmt.Errorf("PROCESS_RUNNER_DOMAINS: at least one domain/version is required")
	}
	if config.Resolver == nil {
		config.Resolver = VerifiedInputResolver{}
	}
	if config.MaxFrameBytes <= 0 {
		config.MaxFrameBytes = defaultMaxFrameBytes
	}
	if config.CancellationGracePeriod <= 0 {
		config.CancellationGracePeriod = 250 * time.Millisecond
	}
	config.Command = append([]string(nil), config.Command...)
	config.Environment = append([]string(nil), config.Environment...)
	config.SecretCanaries = append([]string(nil), config.SecretCanaries...)
	config.Domains = append([]lab.DomainVersion(nil), config.Domains...)
	return &Runner{config: config}, nil
}

func (r *Runner) Name() string { return r.config.Runner.Name }

func (r *Runner) Version() string { return r.config.Runner.ResolvedVersion }

func (r *Runner) Domains() []lab.DomainVersion {
	return append([]lab.DomainVersion(nil), r.config.Domains...)
}

func (r *Runner) Start(ctx context.Context, request lab.AttemptRequest, sink lab.ObservationSink) error {
	if r == nil {
		return fmt.Errorf("PROCESS_RUNNER_CONFIGURATION: runner is nil")
	}
	if sink == nil {
		return fmt.Errorf("PROCESS_RUNNER_SINK: observation sink is required")
	}
	resolved, err := r.config.Resolver.Resolve(ctx, request.ArtifactRoot, request.Specification.CanonicalIdentity.Inputs)
	if err != nil {
		return fmt.Errorf("PROCESS_RUNNER_RESOLVE_INPUTS: %w", err)
	}
	wireRequest := Request{
		ProtocolVersion: ProtocolVersion,
		Attempt: WorkerAttemptRequest{
			Specification: request.Specification,
			Run:           request.Run,
			AttemptID:     request.AttemptID,
			AttemptIndex:  request.AttemptIndex,
		},
		Inputs: resolved,
	}
	payload, err := lab.CanonicalJSON(wireRequest)
	if err != nil {
		return fmt.Errorf("PROCESS_RUNNER_ENCODE_REQUEST: %w", err)
	}

	command := exec.CommandContext(ctx, r.config.Command[0], r.config.Command[1:]...)
	command.Cancel = func() error {
		if command.Process == nil {
			return os.ErrProcessDone
		}
		return command.Process.Signal(os.Interrupt)
	}
	command.WaitDelay = r.config.CancellationGracePeriod
	command.Stdin = bytes.NewReader(append(payload, '\n'))
	if len(r.config.Environment) > 0 {
		command.Env = append(os.Environ(), r.config.Environment...)
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		return fmt.Errorf("PROCESS_RUNNER_STDOUT: %w", err)
	}
	stderrDigest := sha256.New()
	stderrCount := &countingWriter{}
	command.Stderr = io.MultiWriter(stderrDigest, stderrCount)
	if err := command.Start(); err != nil {
		return fmt.Errorf("%w: start external runner: %v", lab.ErrLaunchFailure, err)
	}

	state := frameState{}
	scanner := bufio.NewScanner(stdout)
	initialBufferBytes := 64 * 1024
	if r.config.MaxFrameBytes < initialBufferBytes {
		initialBufferBytes = r.config.MaxFrameBytes
	}
	scanner.Buffer(make([]byte, initialBufferBytes), r.config.MaxFrameBytes)
	for scanner.Scan() {
		frame, err := decodeFrame(scanner.Bytes())
		if err != nil {
			_ = command.Process.Kill()
			_ = command.Wait()
			return err
		}
		if frameContainsCanary(frame, r.config.SecretCanaries) {
			_ = command.Process.Kill()
			_ = command.Wait()
			return fmt.Errorf("PROCESS_RUNNER_SECRET_OUTPUT: worker output contained a configured secret canary; content redacted")
		}
		if err := r.dispatchFrame(ctx, request, sink, frame, &state); err != nil {
			_ = command.Process.Kill()
			_ = command.Wait()
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		_ = command.Process.Kill()
		_ = command.Wait()
		return fmt.Errorf("PROCESS_RUNNER_READ: %w", err)
	}
	if err := command.Wait(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("PROCESS_RUNNER_EXIT: %w (stderrBytes=%d stderrSHA256=%s; content redacted)", err, stderrCount.bytes, hex.EncodeToString(stderrDigest.Sum(nil)))
	}
	if !state.helloSeen {
		return fmt.Errorf("PROCESS_RUNNER_HELLO_REQUIRED: worker exited without hello frame")
	}
	if state.remoteError != nil {
		return state.remoteError
	}
	if state.complete == nil {
		return fmt.Errorf("PROCESS_RUNNER_COMPLETE_REQUIRED: worker exited without complete frame")
	}
	payload = state.complete.Payload
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	return sink.CompleteAttempt(ctx, lab.AttemptSummary{
		Status:             state.complete.Status,
		ProducerFinishedAt: state.complete.ProducerFinishedAt,
		Payload:            payload,
	})
}

type frameState struct {
	helloSeen   bool
	observed    bool
	complete    *CompleteFrame
	remoteError *RemoteError
}

func (r *Runner) dispatchFrame(ctx context.Context, request lab.AttemptRequest, sink lab.ObservationSink, frame Frame, state *frameState) error {
	if state.complete != nil || state.remoteError != nil {
		return fmt.Errorf("PROCESS_RUNNER_FRAME_AFTER_TERMINAL: frame %q followed terminal frame", frame.Type)
	}
	if !state.helloSeen && frame.Type != "hello" {
		return fmt.Errorf("PROCESS_RUNNER_HELLO_REQUIRED: first frame must be hello, got %q", frame.Type)
	}
	switch frame.Type {
	case "hello":
		if state.helloSeen || state.observed || frame.Hello == nil {
			return fmt.Errorf("PROCESS_RUNNER_HELLO_INVALID: exactly one initial hello payload is required")
		}
		if err := r.validateHello(request, *frame.Hello); err != nil {
			return err
		}
		state.helloSeen = true
		return nil
	case "event":
		if frame.Event == nil {
			return fmt.Errorf("PROCESS_RUNNER_FRAME_EVENT: payload is required")
		}
		_, err := sink.AppendEvent(ctx, *frame.Event)
		state.observed = true
		return err
	case "trace":
		if frame.Trace == nil {
			return fmt.Errorf("PROCESS_RUNNER_FRAME_TRACE: payload is required")
		}
		_, err := sink.RecordTrace(ctx, *frame.Trace)
		state.observed = true
		return err
	case "metric":
		if frame.Metric == nil {
			return fmt.Errorf("PROCESS_RUNNER_FRAME_METRIC: payload is required")
		}
		_, err := sink.RecordMetric(ctx, *frame.Metric)
		state.observed = true
		return err
	case "artifact":
		if frame.Artifact == nil {
			return fmt.Errorf("PROCESS_RUNNER_FRAME_ARTIFACT: payload is required")
		}
		state.observed = true
		return recordArtifact(ctx, request, sink, *frame.Artifact)
	case "complete":
		if frame.Complete == nil {
			return fmt.Errorf("PROCESS_RUNNER_FRAME_COMPLETE: payload is required")
		}
		if strings.TrimSpace(frame.Complete.Status) == "" {
			return fmt.Errorf("PROCESS_RUNNER_FRAME_COMPLETE: status is required")
		}
		state.complete = frame.Complete
		return nil
	case "error":
		if frame.Error == nil || strings.TrimSpace(frame.Error.Message) == "" {
			return fmt.Errorf("PROCESS_RUNNER_FRAME_ERROR: message is required")
		}
		state.remoteError = &RemoteError{Code: frame.Error.Code, Message: frame.Error.Message, Retryable: frame.Error.Retryable}
		return nil
	default:
		return fmt.Errorf("PROCESS_RUNNER_FRAME_TYPE: unsupported frame type %q", frame.Type)
	}
}

func (r *Runner) validateHello(request lab.AttemptRequest, hello Hello) error {
	if hello.ProtocolVersion != ProtocolVersion {
		return fmt.Errorf("PROCESS_RUNNER_PROTOCOL: worker uses %q, expected %q", hello.ProtocolVersion, ProtocolVersion)
	}
	if hello.Runner.Name != r.config.Runner.Name || hello.Runner.ResolvedVersion != r.config.Runner.ResolvedVersion {
		return fmt.Errorf("PROCESS_RUNNER_IDENTITY: worker is %s@%s, expected %s@%s", hello.Runner.Name, hello.Runner.ResolvedVersion, r.config.Runner.Name, r.config.Runner.ResolvedVersion)
	}
	domain := request.Specification.CanonicalIdentity.Domain
	version := request.Specification.CanonicalIdentity.DomainSchemaVersion
	for _, supported := range hello.Domains {
		if supported.Domain == domain && supported.SchemaVersion == version {
			return nil
		}
	}
	return fmt.Errorf("PROCESS_RUNNER_DOMAIN: worker does not advertise %s %s", domain, version)
}

func recordArtifact(ctx context.Context, request lab.AttemptRequest, sink lab.ObservationSink, artifact ArtifactFrame) error {
	if !artifactLeafPattern.MatchString(artifact.Name) {
		return fmt.Errorf("PROCESS_RUNNER_ARTIFACT_NAME: invalid artifact name %q", artifact.Name)
	}
	relative := filepath.ToSlash(filepath.Join("runs", request.Run.ID, request.AttemptID, "external", artifact.Name))
	path, err := lab.PrepareArtifactPath(request.ArtifactRoot, relative)
	if err != nil {
		return err
	}
	// Artifact files are content-addressed outputs written into a private
	// artifact root and created with O_EXCL (never overwriting an existing
	// file). 0600 is sufficient and satisfies gosec G302.
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("PROCESS_RUNNER_ARTIFACT_CREATE: %w", err)
	}
	if _, err := file.Write(artifact.Data); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return fmt.Errorf("PROCESS_RUNNER_ARTIFACT_WRITE: %w", err)
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("PROCESS_RUNNER_ARTIFACT_CLOSE: %w", err)
	}
	metadata := artifact.Metadata
	if len(metadata) == 0 {
		metadata = json.RawMessage(`{}`)
	}
	_, err = sink.RecordArtifact(ctx, lab.ArtifactInput{
		Role: artifact.Role, Kind: artifact.Kind, ID: artifact.ID, URI: relative,
		SchemaVersion: artifact.SchemaVersion, MediaType: artifact.MediaType, Metadata: metadata,
	})
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}

func decodeFrame(raw []byte) (Frame, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	var frame Frame
	if err := decoder.Decode(&frame); err != nil {
		return Frame{}, fmt.Errorf("PROCESS_RUNNER_DECODE_FRAME: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return Frame{}, fmt.Errorf("PROCESS_RUNNER_DECODE_FRAME: trailing JSON value")
		}
		return Frame{}, fmt.Errorf("PROCESS_RUNNER_DECODE_FRAME: trailing content: %w", err)
	}
	payloads := map[string]bool{
		"hello": frame.Hello != nil, "event": frame.Event != nil, "trace": frame.Trace != nil,
		"metric": frame.Metric != nil, "artifact": frame.Artifact != nil,
		"complete": frame.Complete != nil, "error": frame.Error != nil,
	}
	count := 0
	for _, present := range payloads {
		if present {
			count++
		}
	}
	if count != 1 || !payloads[frame.Type] {
		return Frame{}, fmt.Errorf("PROCESS_RUNNER_FRAME_SHAPE: type %q requires exactly its matching payload", frame.Type)
	}
	return frame, nil
}

func frameContainsCanary(frame Frame, canaries []string) bool {
	if len(canaries) == 0 {
		return false
	}
	payload, err := json.Marshal(frame)
	if err != nil {
		return true
	}
	var value any
	if err := json.Unmarshal(payload, &value); err != nil {
		return true
	}
	var contains func(any) bool
	contains = func(current any) bool {
		switch typed := current.(type) {
		case string:
			for _, canary := range canaries {
				if canary != "" && strings.Contains(typed, canary) {
					return true
				}
			}
		case []any:
			for _, item := range typed {
				if contains(item) {
					return true
				}
			}
		case map[string]any:
			for key, item := range typed {
				if contains(key) || contains(item) {
					return true
				}
			}
		}
		return false
	}
	if contains(value) {
		return true
	}
	if frame.Artifact != nil {
		for _, canary := range canaries {
			if canary != "" && bytes.Contains(frame.Artifact.Data, []byte(canary)) {
				return true
			}
		}
	}
	return false
}

type countingWriter struct{ bytes int64 }

func (w *countingWriter) Write(value []byte) (int, error) {
	w.bytes += int64(len(value))
	return len(value), nil
}

func Environment(secretEnvironmentVariables ...string) json.RawMessage {
	value, _ := lab.CanonicalJSON(map[string]any{"os": runtime.GOOS, "arch": runtime.GOARCH, "secrets": secretEnvironmentVariables})
	return value
}
