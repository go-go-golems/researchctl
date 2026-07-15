package labsqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

func (l *Laboratory) Execute(ctx context.Context, specification lab.SpecificationRecord, projectID, experimentID string, runner lab.Runner, options lab.ExecuteOptions) (*lab.ExecutionResult, error) {
	if err := l.requireExecute(); err != nil {
		return nil, err
	}
	if runner == nil {
		return nil, fmt.Errorf("runner is required")
	}
	if !runnerSupports(runner, specification.CanonicalIdentity.Domain, specification.CanonicalIdentity.DomainSchemaVersion) {
		return nil, fmt.Errorf("runner %q does not support %s %s", runner.Name(), specification.CanonicalIdentity.Domain, specification.CanonicalIdentity.DomainSchemaVersion)
	}
	specificationID, err := l.PersistSpecification(ctx, specification)
	if err != nil {
		return nil, err
	}
	specification.ID = specificationID
	specification.IdentityScheme = lab.ExecutionIdentityScheme
	run, err := l.CreateRun(ctx, specificationID, projectID, experimentID, options.Run)
	if err != nil {
		return nil, err
	}
	maxAttempts := options.MaxAttempts
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	result := &lab.ExecutionResult{SpecificationID: specificationID, RunID: run.ID, Attempts: []lab.AttemptInfo{}}
	finalStatus := "failed"
	for attemptNumber := 0; attemptNumber < maxAttempts; attemptNumber++ {
		if ctx.Err() != nil && attemptNumber > 0 {
			finalStatus, _ = classifyAttemptFailure(ctx.Err())
			break
		}
		attempt, sink, startErr := l.StartAttempt(ctx, run.ID, lab.StartOptions{
			Runner:      lab.RunnerRecord{Name: runner.Name(), ResolvedVersion: runner.Version()},
			Environment: options.Environment,
		})
		if startErr != nil {
			return nil, startErr
		}
		request := lab.AttemptRequest{Specification: specification, Run: run, AttemptID: attempt.ID, AttemptIndex: attempt.Index, ArtifactRoot: l.ArtifactRoot()}
		attemptCtx := ctx
		cancel := func() {}
		if options.Timeout > 0 {
			attemptCtx, cancel = context.WithTimeout(ctx, options.Timeout)
		}
		runErr := invokeRunner(attemptCtx, runner, request, sink)
		cancel()

		persistCtx, persistCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		summary, summaryErr := l.AttemptSummary(persistCtx, attempt.ID)
		if errors.Is(summaryErr, sql.ErrNoRows) {
			status, kind := classifyAttemptFailure(runErr)
			payload, marshalErr := json.Marshal(map[string]any{"kind": kind, "error": errorString(runErr)})
			if marshalErr != nil {
				persistCancel()
				return nil, marshalErr
			}
			if completeErr := sink.CompleteAttempt(persistCtx, lab.AttemptSummary{Status: status, Payload: payload}); completeErr != nil {
				persistCancel()
				return nil, fmt.Errorf("record terminal attempt after runner failure: %w", completeErr)
			}
			summary, summaryErr = l.AttemptSummary(persistCtx, attempt.ID)
		}
		persistCancel()
		if summaryErr != nil {
			return nil, summaryErr
		}
		attempt.Status = summary.Status
		result.Attempts = append(result.Attempts, attempt)
		finalStatus = summary.Status
		if summary.Status == "succeeded" {
			result.Status = "succeeded"
			result.SelectedAttemptID = attempt.ID
			closePayload, _ := json.Marshal(map[string]any{"attemptCount": len(result.Attempts)})
			if err := l.CloseRun(context.WithoutCancel(ctx), run.ID, "succeeded", attempt.ID, closePayload); err != nil {
				return nil, err
			}
			exported, err := l.ExportRun(context.WithoutCancel(ctx), run.ID)
			if err != nil {
				return nil, err
			}
			result.Export = exported
			return result, nil
		}
		if ctx.Err() != nil {
			break
		}
	}
	result.Status = finalStatus
	closePayload, _ := json.Marshal(map[string]any{"attemptCount": len(result.Attempts), "outcome": "no successful attempt"})
	if err := l.CloseRun(context.WithoutCancel(ctx), run.ID, finalStatus, "", closePayload); err != nil {
		return nil, err
	}
	exported, err := l.ExportRun(context.WithoutCancel(ctx), run.ID)
	if err != nil {
		return nil, err
	}
	result.Export = exported
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	return result, fmt.Errorf("run %s closed %s after %d attempt(s)", run.ID, finalStatus, len(result.Attempts))
}

func invokeRunner(ctx context.Context, runner lab.Runner, request lab.AttemptRequest, sink lab.ObservationSink) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("runner panic: %v", recovered)
		}
	}()
	return runner.Start(ctx, request, sink)
}

func runnerSupports(runner lab.Runner, domain, version string) bool {
	for _, supported := range runner.Domains() {
		if supported.Domain == domain && supported.SchemaVersion == version {
			return true
		}
	}
	return false
}

func errorString(err error) string {
	if err == nil {
		return "runner returned without a terminal summary"
	}
	return err.Error()
}
