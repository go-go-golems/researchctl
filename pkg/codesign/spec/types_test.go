package spec_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

func fixture(name string) string {
	return filepath.Join("..", "..", "..", "testdata", "codesign", name, "run.yaml")
}

func TestReadValidTwoDeviceRun(t *testing.T) {
	run, err := codesignspec.ReadRun(fixture("valid_two_device"))
	if err != nil {
		t.Fatalf("read run: %v", err)
	}
	if run.Kind != codesignspec.KindCodesignRun || run.ExperimentID != "EXP-001" || run.Backend != "cpu-sim" {
		t.Fatalf("unexpected run root: %#v", run)
	}
	if len(run.Topology.Devices) != 2 || len(run.Workload.Stages) != 1 || len(run.Metrics) != 2 {
		t.Fatalf("unexpected run shape: %#v", run)
	}
	if result := codesignspec.ValidateRun(run); !result.OK() {
		t.Fatalf("valid run should pass: %#v", result.Issues)
	}
}

func TestRunYAMLAndJSONRoundTrip(t *testing.T) {
	run, err := codesignspec.ReadRun(fixture("valid_two_device"))
	if err != nil {
		t.Fatalf("read run: %v", err)
	}
	var yamlBuf bytes.Buffer
	if err := codesignspec.WriteRunYAML(&yamlBuf, run); err != nil {
		t.Fatalf("write yaml: %v", err)
	}
	decodedYAML, err := codesignspec.DecodeRunYAML(bytes.NewReader(yamlBuf.Bytes()))
	if err != nil {
		t.Fatalf("decode written yaml: %v", err)
	}
	if decodedYAML.Name != run.Name || len(decodedYAML.Topology.Devices) != 2 {
		t.Fatalf("bad yaml round trip: %#v", decodedYAML)
	}

	var jsonBuf bytes.Buffer
	if err := codesignspec.WriteRunJSON(&jsonBuf, run, true); err != nil {
		t.Fatalf("write json: %v", err)
	}
	decodedJSON, err := codesignspec.DecodeRunJSON(bytes.NewReader(jsonBuf.Bytes()))
	if err != nil {
		t.Fatalf("decode written json: %v", err)
	}
	if decodedJSON.Name != run.Name || len(decodedJSON.Metrics) != 2 {
		t.Fatalf("bad json round trip: %#v", decodedJSON)
	}
}

func TestStrictDecodersRejectUnknownFields(t *testing.T) {
	_, err := codesignspec.DecodeRunYAML(strings.NewReader(`schemaVersion: 1
kind: CodesignRun
name: bad
experimentId: EXP
backend: cpu-sim
unknown: true
`))
	if err == nil {
		t.Fatalf("expected yaml unknown field error")
	}
	_, err = codesignspec.DecodeRunJSON(strings.NewReader(`{"schemaVersion":1,"kind":"CodesignRun","name":"bad","experimentId":"EXP","backend":"cpu-sim","unknown":true}`))
	if err == nil {
		t.Fatalf("expected json unknown field error")
	}
}

func TestValidateMissingRootFields(t *testing.T) {
	run, err := codesignspec.ReadRun(fixture("invalid_missing_root"))
	if err != nil {
		t.Fatalf("read invalid run: %v", err)
	}
	result := codesignspec.ValidateRun(run)
	if result.OK() {
		t.Fatalf("expected invalid run")
	}
	wantCodes := map[string]bool{
		"unsupported_schema_version": true,
		"invalid_kind":               true,
		"required":                   true,
	}
	for _, issue := range result.Issues {
		delete(wantCodes, issue.Code)
	}
	if len(wantCodes) != 0 {
		t.Fatalf("missing expected issue codes: %#v in %#v", wantCodes, result.Issues)
	}
}

func TestValidateInvalidWorkload(t *testing.T) {
	run, err := codesignspec.ReadRun(fixture("invalid_workload"))
	if err != nil {
		t.Fatalf("read invalid run: %v", err)
	}
	result := codesignspec.ValidateRun(run)
	if result.OK() {
		t.Fatalf("expected invalid workload")
	}
	wantCodes := map[string]bool{
		"duplicate_device_id":      true,
		"invalid_count":            true,
		"invalid_interarrival":     true,
		"duplicate_stage_id":       true,
		"invalid_compute_units":    true,
		"invalid_bytes":            true,
		"missing_device_reference": true,
	}
	for _, issue := range result.Issues {
		delete(wantCodes, issue.Code)
	}
	if len(wantCodes) != 0 {
		t.Fatalf("missing expected issue codes: %#v in %#v", wantCodes, result.Issues)
	}
}
