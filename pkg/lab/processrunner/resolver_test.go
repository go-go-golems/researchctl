package processrunner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

func TestVerifiedInputResolverVerifiesFileAndPreservesLogicalInput(t *testing.T) {
	root := t.TempDir()
	path, err := lab.PrepareArtifactPath(root, "inputs/value.json")
	if err != nil {
		t.Fatal(err)
	}
	data := []byte("{}\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	size := int64(len(data))
	resolved, err := (VerifiedInputResolver{}).Resolve(context.Background(), root, []lab.ArtifactRef{
		{Role: "input", Kind: "json", URI: "inputs/value.json", Digest: lab.DigestBytes(data), SizeBytes: &size},
		{Role: "input", Kind: "model", ID: "model-v1", Digest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved) != 2 || resolved[0].Path != path || resolved[1].Path != "" {
		t.Fatalf("resolved = %#v", resolved)
	}
}

func TestVerifiedInputResolverRejectsCorruptionTraversalSymlinkCatalogAndDuplicates(t *testing.T) {
	root := t.TempDir()
	path, err := lab.PrepareArtifactPath(root, "inputs/value.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("outside"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		refs []lab.ArtifactRef
		want string
	}{
		{"digest", []lab.ArtifactRef{{Role: "x", Kind: "json", URI: "inputs/value.json", Digest: lab.DigestBytes([]byte("original"))}}, "digest mismatch"},
		{"traversal", []lab.ArtifactRef{{Role: "x", Kind: "json", URI: "../outside", Digest: lab.DigestBytes(nil)}}, "escapes"},
		{"symlink", []lab.ArtifactRef{{Role: "x", Kind: "json", URI: "link", Digest: lab.DigestBytes([]byte("outside"))}}, "escapes"},
		{"catalog", []lab.ArtifactRef{{Role: "x", Kind: "json", Catalog: &lab.CatalogRef{Namespace: "domain", ID: "x"}}}, "unresolved catalog"},
		{"duplicate", []lab.ArtifactRef{{Role: "x", Kind: "a", ID: "1"}, {Role: "x", Kind: "a", ID: "1"}}, "duplicates selector"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := (VerifiedInputResolver{}).Resolve(context.Background(), root, tt.refs)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want %q", err, tt.want)
			}
		})
	}
}
