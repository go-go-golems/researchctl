package experimentanalysis

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"
)

func LoadSpec(ctx context.Context, path string) (Spec, string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return Spec{}, "", err
	}
	if strings.ToLower(filepath.Ext(absolute)) != ".js" {
		return Spec{}, "", fmt.Errorf("analysis source must be a .js file")
	}
	source, err := os.ReadFile(absolute)
	if err != nil {
		return Spec{}, "", err
	}
	sum := sha256.Sum256(source)
	sourceDigest := "sha256:" + hex.EncodeToString(sum[:])
	vm := goja.New()
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			vm.Interrupt(ctx.Err())
		case <-done:
		}
	}()
	defer close(done)
	wrapped := "'use strict'; const require = undefined; const process = undefined; const Date = undefined; Math.random = undefined; const module={exports:{}}; const exports=module.exports;\n" + string(source) + "\n;module.exports;"
	value, err := vm.RunScript(absolute, wrapped)
	if err != nil {
		return Spec{}, "", fmt.Errorf("evaluate analysis source: %w", err)
	}
	jsonObject := vm.Get("JSON").ToObject(vm)
	stringify, _ := goja.AssertFunction(jsonObject.Get("stringify"))
	encoded, err := stringify(jsonObject, value)
	if err != nil {
		return Spec{}, "", err
	}
	decoder := json.NewDecoder(bytes.NewReader([]byte(encoded.String())))
	decoder.DisallowUnknownFields()
	var spec Spec
	if err := decoder.Decode(&spec); err != nil {
		return Spec{}, "", fmt.Errorf("decode analysis spec: %w", err)
	}
	if err := ValidateSpec(spec); err != nil {
		return Spec{}, "", err
	}
	return spec, sourceDigest, nil
}

func ValidateSpec(spec Spec) error {
	if spec.SchemaVersion != SpecSchema {
		return fmt.Errorf("unsupported analysis schema %q", spec.SchemaVersion)
	}
	if strings.TrimSpace(spec.ID) == "" || len(spec.Reducers) == 0 {
		return fmt.Errorf("analysis ID and reducers are required")
	}
	seen := map[string]bool{}
	allowed := map[string]bool{"count": true, "count-failed": true, "count-missing": true, "sum": true, "mean": true, "median": true, "min": true, "max": true, "stddev": true, "mean-ci": true, "coverage": true, "ratio": true, "quantile": true, "difference": true, "percent-change": true, "speedup": true}
	for _, r := range spec.Reducers {
		if r.Name == "" || seen[r.Name] {
			return fmt.Errorf("reducer names must be nonempty and unique")
		}
		seen[r.Name] = true
		if !allowed[r.Kind] {
			return fmt.Errorf("unsupported reducer kind %q", r.Kind)
		}
		if r.Kind != "count" && r.Kind != "count-failed" && r.Metric == "" && r.Kind != "ratio" {
			return fmt.Errorf("reducer %s requires metric", r.Name)
		}
		if r.Kind == "ratio" && (r.Numerator == "" || r.Denominator == "") {
			return fmt.Errorf("ratio %s requires numerator and denominator", r.Name)
		}
		if r.Kind == "quantile" && (r.Quantile < 0 || r.Quantile > 1) {
			return fmt.Errorf("quantile %s must be between zero and one", r.Name)
		}
		if (r.Kind == "difference" || r.Kind == "percent-change" || r.Kind == "speedup") && len(r.Baseline) == 0 {
			return fmt.Errorf("comparison %s requires one baseline", r.Name)
		}
		if r.Scope != "" && r.ScopePrefix != "" {
			return fmt.Errorf("reducer %s cannot set both scope and scopePrefix", r.Name)
		}
		if r.WithinRun != "" && r.WithinRun != "mean" && r.WithinRun != "sum" && r.WithinRun != "min" && r.WithinRun != "max" {
			return fmt.Errorf("reducer %s has unsupported withinRun %q", r.Name, r.WithinRun)
		}
	}
	chartIDs := map[string]bool{}
	for _, c := range spec.Charts {
		if c.ID == "" || chartIDs[c.ID] || c.X == "" || c.Y == "" {
			return fmt.Errorf("chart IDs must be unique and axes required")
		}
		chartIDs[c.ID] = true
	}
	return nil
}
