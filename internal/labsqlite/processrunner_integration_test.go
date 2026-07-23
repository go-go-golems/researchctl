package labsqlite

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/lab"
	"github.com/go-go-golems/researchctl/pkg/lab/processrunner"
)

func TestGenericProcessRunnerCompletesLaboratoryRunAndExport(t *testing.T) {
	ctx := context.Background()
	database := filepath.Join(t.TempDir(), "lab.sqlite")
	if _, err := Migrate(ctx, database, "PRJ-ECHO", false); err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, database, ModeExecute)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	laboratory, err := NewLaboratory(store)
	if err != nil {
		t.Fatal(err)
	}

	identity := lab.ExecutionIdentity{
		SchemaVersion:       lab.ExecutionSpecSchemaVersion,
		IdentityScheme:      lab.ExecutionIdentityScheme,
		Domain:              "echo",
		DomainSchemaVersion: "echo/v1",
		Inputs:              []lab.ArtifactRef{},
		DomainConfig:        json.RawMessage(`{"message":"integration"}`),
		RequestedMeasures: []lab.MeasureDefinition{
			{Name: "echo.count", ValueKind: "number", Unit: "items", Required: true},
		},
		Factors: json.RawMessage(`{}`),
	}
	id, _, err := lab.ExecutionID(identity)
	if err != nil {
		t.Fatal(err)
	}
	specification := lab.SpecificationRecord{
		ID: id, IdentityScheme: lab.ExecutionIdentityScheme, CanonicalIdentity: identity,
		DisplayName: "echo integration", Provenance: json.RawMessage(`{}`), Labels: map[string]string{},
	}
	script := filepath.Join(t.TempDir(), "echo.sh")
	contents := `#!/bin/sh
cat >/dev/null
printf '%s\n' \
'{"type":"hello","hello":{"protocolVersion":"researchctl-runner-stdio/v1","runner":{"name":"echo","resolvedVersion":"echo/v1"},"domains":[{"domain":"echo","schemaVersion":"echo/v1"}]}}' \
'{"type":"trace","trace":{"kind":"z-echo-trace/v1","value":{"ok":true}}}' \
'{"type":"trace","trace":{"kind":"a-echo-trace/v1","value":{"ok":true}}}' \
'{"type":"metric","metric":{"name":"echo.count","value":1,"numericProjection":1,"unit":"items"}}' \
'{"type":"complete","complete":{"status":"succeeded","payload":{"ok":true}}}'
`
	if err := os.WriteFile(script, []byte(contents), 0o755); err != nil {
		t.Fatal(err)
	}
	runner, err := processrunner.New(processrunner.Config{
		Command: []string{script}, Runner: lab.RunnerRecord{Name: "echo", ResolvedVersion: "echo/v1"},
		Domains: []lab.DomainVersion{{Domain: "echo", SchemaVersion: "echo/v1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := laboratory.Execute(ctx, specification, "PRJ-ECHO", "EXP-ECHO", runner, lab.ExecuteOptions{MaxAttempts: 1})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "succeeded" || result.Export == nil || len(result.Export.Attempts) != 1 {
		t.Fatalf("result = %#v", result)
	}
	if err := lab.ValidateRunExport(*result.Export); err != nil {
		t.Fatalf("export invalid: %v", err)
	}
	if got := result.Export.Attempts[0].Metrics; len(got) != 1 || got[0].Name != "echo.count" {
		t.Fatalf("metrics = %#v", got)
	}
	if got := result.Export.Attempts[0].Traces; len(got) != 2 || got[0].Kind != "z-echo-trace/v1" || got[1].Kind != "a-echo-trace/v1" {
		t.Fatalf("traces = %#v", got)
	}
}

func TestGenericProcessRunnerSecretCanaryCannotEnterErrorsExportsOrArtifacts(t *testing.T) {
	ctx := context.Background()
	databaseRoot := t.TempDir()
	database := filepath.Join(databaseRoot, "lab.sqlite")
	if _, err := Migrate(ctx, database, "PRJ-SECRET", false); err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, database, ModeExecute)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	laboratory, err := NewLaboratory(store)
	if err != nil {
		t.Fatal(err)
	}
	identity := lab.ExecutionIdentity{
		SchemaVersion: lab.ExecutionSpecSchemaVersion, IdentityScheme: lab.ExecutionIdentityScheme,
		Domain: "echo", DomainSchemaVersion: "echo/v1", Inputs: []lab.ArtifactRef{},
		DomainConfig: json.RawMessage(`{"message":"secret-check"}`), RequestedMeasures: []lab.MeasureDefinition{}, Factors: json.RawMessage(`{}`),
	}
	id, _, err := lab.ExecutionID(identity)
	if err != nil {
		t.Fatal(err)
	}
	specification := lab.SpecificationRecord{ID: id, IdentityScheme: lab.ExecutionIdentityScheme, CanonicalIdentity: identity, DisplayName: "secret check", Provenance: json.RawMessage(`{}`), Labels: map[string]string{}}
	secret := "never-persist-this-worker-secret"
	script := filepath.Join(t.TempDir(), "secret.sh")
	contents := `#!/bin/sh
cat >/dev/null
printf '%s\n' \
'{"type":"hello","hello":{"protocolVersion":"researchctl-runner-stdio/v1","runner":{"name":"echo","resolvedVersion":"echo/v1"},"domains":[{"domain":"echo","schemaVersion":"echo/v1"}]}}' \
'{"type":"event","event":{"type":"echo.started","payload":{}}}' \
'{"type":"trace","trace":{"kind":"echo.secret.v1","value":{"secret":"` + secret + `"}}}'
`
	if err := os.WriteFile(script, []byte(contents), 0o755); err != nil {
		t.Fatal(err)
	}
	runner, err := processrunner.New(processrunner.Config{
		Command: []string{script}, SecretCanaries: []string{secret},
		Runner: lab.RunnerRecord{Name: "echo", ResolvedVersion: "echo/v1"}, Domains: []lab.DomainVersion{{Domain: "echo", SchemaVersion: "echo/v1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	result, executeErr := laboratory.Execute(ctx, specification, "PRJ-SECRET", "EXP-SECRET", runner, lab.ExecuteOptions{MaxAttempts: 1})
	if executeErr == nil || result == nil || result.Export == nil {
		t.Fatalf("expected failed exported run, result=%#v err=%v", result, executeErr)
	}
	exported, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(executeErr.Error(), secret) || strings.Contains(string(exported), secret) {
		t.Fatalf("secret escaped through error/export: err=%v export=%s", executeErr, exported)
	}
	if got := result.Export.Attempts[0].Events; len(got) != 1 || got[0].Type != "echo.started" {
		t.Fatalf("safe partial observation was not preserved: %#v", got)
	}
	if got := result.Export.Attempts[0].Traces; len(got) != 0 {
		t.Fatalf("secret trace was persisted: %#v", got)
	}
	if _, statErr := os.Stat(store.ArtifactRoot()); statErr != nil && !os.IsNotExist(statErr) {
		t.Fatal(statErr)
	} else if statErr == nil {
		if err := filepath.Walk(store.ArtifactRoot(), func(path string, info os.FileInfo, walkErr error) error {
			if walkErr != nil || info.IsDir() {
				return walkErr
			}
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			if strings.Contains(string(data), secret) {
				t.Fatalf("secret persisted in artifact %s", path)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
}
