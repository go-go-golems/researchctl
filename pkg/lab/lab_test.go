package lab

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const contractFixtureDir = "../../ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/fixtures/lab-contracts/v1"

func TestPhase0CanonicalizationVectors(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(contractFixtureDir, "canonicalization-vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Vectors []struct {
			Name      string          `json:"name"`
			Input     json.RawMessage `json:"input"`
			Canonical string          `json:"canonical"`
		} `json:"vectors"`
		Rejections []struct {
			Name          string `json:"name"`
			RawJSON       string `json:"rawJson"`
			ErrorContains string `json:"errorContains"`
		} `json:"rejectionVectors"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, vector := range fixture.Vectors {
		t.Run(vector.Name, func(t *testing.T) {
			canonical, err := CanonicalizeJSON(vector.Input)
			if err != nil {
				t.Fatal(err)
			}
			if string(canonical) != vector.Canonical {
				t.Fatalf("got %s, want %s", canonical, vector.Canonical)
			}
		})
	}
	for _, vector := range fixture.Rejections {
		t.Run(vector.Name, func(t *testing.T) {
			_, err := CanonicalizeJSON([]byte(vector.RawJSON))
			if err == nil || !strings.Contains(err.Error(), vector.ErrorContains) {
				t.Fatalf("got %v, want error containing %q", err, vector.ErrorContains)
			}
		})
	}
}

func TestPhase0IdentityAndExportDigests(t *testing.T) {
	identityData, err := os.ReadFile(filepath.Join(contractFixtureDir, "execution-spec.codesign.json"))
	if err != nil {
		t.Fatal(err)
	}
	identity, err := DecodeExecutionIdentity(bytes.NewReader(identityData))
	if err != nil {
		t.Fatal(err)
	}
	id, _, err := ExecutionID(*identity)
	if err != nil {
		t.Fatal(err)
	}
	if id != "sha256:d273fcce1dfa8e4481f83b021b2334b55803f797d57ede8e237c09ed86ccc653" {
		t.Fatalf("unexpected identity %s", id)
	}

	exportData, err := os.ReadFile(filepath.Join(contractFixtureDir, "run-export.codesign.json"))
	if err != nil {
		t.Fatal(err)
	}
	export, err := DecodeRunExport(bytes.NewReader(exportData))
	if err != nil {
		t.Fatal(err)
	}
	digest, _, err := RunExportDigest(*export)
	if err != nil {
		t.Fatal(err)
	}
	if digest != "sha256:ecfb46ed3fecbd0259d47b57a9959fbbcb6cc56d787aea933717ea63f816699b" {
		t.Fatalf("unexpected export digest %s", digest)
	}
	checks, err := VerifyRunExportArtifacts(contractFixtureDir, *export)
	if err != nil {
		t.Fatal(err)
	}
	if len(checks) != 2 {
		t.Fatalf("got %d artifact checks, want 2", len(checks))
	}
	treePath := filepath.Join(contractFixtureDir, "tree-manifest.example.json")
	treeDigest, treeSize, err := VerifyArtifactTreeAt(treePath, filepath.Join(contractFixtureDir, "artifacts", "report"))
	if err != nil {
		t.Fatal(err)
	}
	if treeDigest != "sha256:5a03bcfbd8f39987aefc5e9c64bb6e5f0e8fc9ab5752d71530dd34654d8567c0" || treeSize != 192 {
		t.Fatalf("unexpected tree identity digest=%s size=%d", treeDigest, treeSize)
	}
}

func TestStageImportedArtifactsSurvivesSourceRemoval(t *testing.T) {
	// Regression test for the RESEARCHCTL-018 review finding: importing a run
	// export must copy verified artifacts into the target laboratory's own
	// artifact root so the imported run remains resolvable after the source
	// bundle directory is deleted or moved.
	exportData, err := os.ReadFile(filepath.Join(contractFixtureDir, "run-export.codesign.json"))
	if err != nil {
		t.Fatal(err)
	}
	export, err := DecodeRunExport(bytes.NewReader(exportData))
	if err != nil {
		t.Fatal(err)
	}

	// Build a throwaway source bundle by copying the fixture artifacts so we
	// can safely delete it afterwards.
	sourceBundle := t.TempDir()
	if err := copyFixtureArtifacts(t, contractFixtureDir, sourceBundle); err != nil {
		t.Fatal(err)
	}

	targetRoot := filepath.Join(t.TempDir(), "artifacts")
	checks, err := StageImportedArtifacts(targetRoot, sourceBundle, *export)
	if err != nil {
		t.Fatalf("stage imported artifacts: %v", err)
	}
	if len(checks) == 0 {
		t.Fatalf("expected artifact checks")
	}

	// Remove the source bundle entirely; the staged artifacts must still resolve
	// and verify against the target root.
	if err := os.RemoveAll(sourceBundle); err != nil {
		t.Fatal(err)
	}
	stagedChecks, err := VerifyRunExportArtifacts(targetRoot, *export)
	if err != nil {
		t.Fatalf("staged artifacts did not verify after source removal: %v", err)
	}
	if len(stagedChecks) != len(checks) {
		t.Fatalf("staged check count %d != staged-again %d", len(checks), len(stagedChecks))
	}
}

func TestStageImportedArtifactsRejectsConflictingContent(t *testing.T) {
	// Regression test for the RESEARCHCTL-018 review finding: staging must not
	// overwrite an existing staged artifact with different content. After an
	// initial stage, corrupt the source file so its digest no longer matches the
	// export's recorded digest; re-staging must fail rather than silently
	// leaving a mismatched file.
	exportData, err := os.ReadFile(filepath.Join(contractFixtureDir, "run-export.codesign.json"))
	if err != nil {
		t.Fatal(err)
	}
	export, err := DecodeRunExport(bytes.NewReader(exportData))
	if err != nil {
		t.Fatal(err)
	}
	sourceBundle := t.TempDir()
	if err := copyFixtureArtifacts(t, contractFixtureDir, sourceBundle); err != nil {
		t.Fatal(err)
	}
	targetRoot := filepath.Join(t.TempDir(), "artifacts")
	if _, err := StageImportedArtifacts(targetRoot, sourceBundle, *export); err != nil {
		t.Fatalf("initial stage: %v", err)
	}
	// Corrupt the staged destination file so its content differs from the
	// source. Re-staging must detect the mismatch and reject.
	var artifactURI string
	for _, attempt := range export.Attempts {
		for _, artifact := range attempt.Artifacts {
			if artifact.URI != "" {
				artifactURI = artifact.URI
				break
			}
		}
		if artifactURI != "" {
			break
		}
	}
	if artifactURI == "" {
		t.Fatal("expected at least one artifact in the export")
	}
	stagedPath, err := ResolveArtifactPath(targetRoot, artifactURI)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stagedPath, []byte("corrupted content that changes the digest"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := StageImportedArtifacts(targetRoot, sourceBundle, *export); err == nil {
		t.Fatal("expected a content conflict on re-stage, but staging succeeded")
	}
}

func TestStageArtifactTreeRejectsConflictingManifest(t *testing.T) {
	// Regression test for the RESEARCHCTL-018 review finding: staging an artifact
	// tree must not overwrite an existing manifest with a different one, which
	// would point at stale members. Build a minimal tree, stage it, then attempt
	// to stage a different manifest at the same URI.
	sourceBundle := t.TempDir()
	treeDir := filepath.Join(sourceBundle, "tree")
	if err := os.MkdirAll(treeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	memberData := []byte("member content")
	if err := os.WriteFile(filepath.Join(treeDir, "member.txt"), memberData, 0o600); err != nil {
		t.Fatal(err)
	}
	manifest := ArtifactTree{SchemaVersion: ArtifactTreeSchemaVersion, Entries: []TreeEntry{{Path: "member.txt", Kind: "file", Digest: DigestBytes(memberData), SizeBytes: int64(len(memberData))}}}
	manifestJSON, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	manifestURI := "tree/manifest.json"
	manifestSrc := filepath.Join(sourceBundle, filepath.FromSlash(manifestURI))
	if err := os.WriteFile(manifestSrc, manifestJSON, 0o600); err != nil {
		t.Fatal(err)
	}
	targetRoot := filepath.Join(t.TempDir(), "artifacts")
	if err := stageArtifactTree(targetRoot, sourceBundle, manifestSrc, manifestURI); err != nil {
		t.Fatalf("initial tree stage: %v", err)
	}
	// Build a different manifest (different member digest) and stage again.
	different := ArtifactTree{SchemaVersion: ArtifactTreeSchemaVersion, Entries: []TreeEntry{{Path: "member.txt", Kind: "file", Digest: "sha256:0000000000000000000000000000000000000000000000000000000000000000", SizeBytes: int64(len(memberData))}}}
	differentJSON, err := json.Marshal(different)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestSrc, differentJSON, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := stageArtifactTree(targetRoot, sourceBundle, manifestSrc, manifestURI); err == nil {
		t.Fatal("expected a manifest conflict, but staging succeeded")
	}
}

func copyFixtureArtifacts(t *testing.T, source, target string) error {
	t.Helper()
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		destination := filepath.Join(target, relative)
		if entry.IsDir() {
			return os.MkdirAll(destination, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(destination, data, 0o600)
	})
}

func TestDecodeRunExportIsStrict(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(contractFixtureDir, "run-export.codesign.json"))
	if err != nil {
		t.Fatal(err)
	}
	unknown := bytes.Replace(data, []byte(`"schemaVersion":`), []byte(`"unknown":true,"schemaVersion":`), 1)
	if _, err := DecodeRunExport(bytes.NewReader(unknown)); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("expected unknown-field error, got %v", err)
	}
	duplicate := bytes.Replace(data, []byte(`"schemaVersion":`), []byte(`"schemaVersion":"duplicate","schemaVersion":`), 1)
	if _, err := DecodeRunExport(bytes.NewReader(duplicate)); err == nil || !strings.Contains(err.Error(), "duplicate object key") {
		t.Fatalf("expected duplicate-key error, got %v", err)
	}
	if _, err := DecodeRunExport(bytes.NewReader(append(data, []byte(` {}`)...))); err == nil || !strings.Contains(err.Error(), "trailing") {
		t.Fatalf("expected trailing-content error, got %v", err)
	}
}

func TestCanonicalNumberFormatting(t *testing.T) {
	canonical, err := CanonicalizeJSON([]byte(`{"small":0.000001,"scientific":0.0000001}`))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(canonical), `{"scientific":1e-7,"small":0.000001}`; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestPrepareArtifactPathRejectsSymlinkedWriteParents(t *testing.T) {
	root := t.TempDir()
	prepared, err := PrepareArtifactPath(root, "runs/run_1/attempt_1/output.json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(prepared, root+string(filepath.Separator)) {
		t.Fatalf("prepared path escaped root: %s", prepared)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareArtifactPath(root, "escape/output.json"); err == nil {
		t.Fatal("expected symlinked write parent rejection")
	}
	if _, err := PrepareArtifactPath(root, "../outside.json"); err == nil {
		t.Fatal("expected traversal rejection")
	}
}

func TestArtifactPathContainmentAndVerificationFailures(t *testing.T) {
	root := t.TempDir()
	content := []byte("ok")
	if err := os.WriteFile(filepath.Join(root, "ok.txt"), content, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveArtifactPath(root, "ok.txt"); err != nil {
		t.Fatal(err)
	}
	digest, err := DigestFile(filepath.Join(root, "ok.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verifyArtifact(root, "attempt_01K0A000000000000000000001", 1, "missing.txt", digest, int64(len(content)), ""); err == nil {
		t.Fatal("expected missing artifact rejection")
	}
	if _, err := verifyArtifact(root, "attempt_01K0A000000000000000000001", 1, "ok.txt", digest, int64(len(content)+1), ""); err == nil {
		t.Fatal("expected size mismatch rejection")
	}
	if _, err := verifyArtifact(root, "attempt_01K0A000000000000000000001", 1, "ok.txt", "sha256:"+strings.Repeat("0", 64), int64(len(content)), ""); err == nil {
		t.Fatal("expected digest mismatch rejection")
	}
	if _, err := ResolveArtifactPath(root, "../escape"); err == nil {
		t.Fatal("expected traversal rejection")
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "secret"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveArtifactPath(root, "link"); err == nil {
		t.Fatal("expected symlink escape rejection")
	}
}
