//go:build ignore

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-go-golems/researchctl/internal/labsqlite"
	"github.com/go-go-golems/researchctl/pkg/lab"
)

func main() {
	resultPath := flag.String("result", "", "Execution result JSON")
	artifactRoot := flag.String("artifact-root", "", "Source project artifact root")
	out := flag.String("out", "", "Round-trip report JSON")
	flag.Parse()
	data, err := os.ReadFile(*resultPath)
	must(err)
	var result lab.ExecutionResult
	must(json.Unmarshal(data, &result))
	if result.Export == nil {
		panic("result has no export")
	}
	checks, err := lab.VerifyRunExportArtifacts(*artifactRoot, *result.Export)
	must(err)
	digest, original, err := lab.RunExportDigest(*result.Export)
	must(err)
	temporary, err := os.MkdirTemp("", "researchctl-rag-roundtrip-")
	must(err)
	defer os.RemoveAll(temporary)
	database := filepath.Join(temporary, "lab.sqlite")
	ctx := context.Background()
	_, err = labsqlite.Migrate(ctx, database, "PRJ-RAG-NATIVE", false)
	must(err)
	store, err := labsqlite.Open(ctx, database, labsqlite.ModeReadWrite)
	must(err)
	defer store.Close()
	plan, err := store.Import(ctx, "PRJ-RAG-NATIVE", "EXP-001", *result.Export, digest, checks)
	must(err)
	rebuilt, err := store.GetRunExport(ctx, plan.RunID)
	must(err)
	_, reconstructed, err := lab.RunExportDigest(*rebuilt)
	must(err)
	if !bytes.Equal(original, reconstructed) {
		panic("reconstructed run export differs from native export")
	}
	report := map[string]any{"schemaVersion": "researchctl-rag-roundtrip/v1", "runId": plan.RunID, "exportDigest": digest, "artifactCount": len(checks), "byteIdentical": true, "rowCounts": plan.RowCounts}
	encoded, _ := json.MarshalIndent(report, "", "  ")
	encoded = append(encoded, '\n')
	if *out != "" {
		must(os.WriteFile(*out, encoded, 0o644))
	} else {
		_, _ = os.Stdout.Write(encoded)
	}
}
func must(err error) {
	if err != nil {
		panic(fmt.Sprintf("roundtrip: %v", err))
	}
}
