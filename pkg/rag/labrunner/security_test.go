package labrunner_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/lab"
	"github.com/go-go-golems/researchctl/pkg/rag/labrunner"
)

func TestVerifiedResolverRejectsCorruptionAndTraversal(t *testing.T) {
	root := t.TempDir()
	path, err := lab.PrepareArtifactPath(root, "inputs/value.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	resolver := &labrunner.VerifiedInputResolver{ArtifactRoot: root}
	_, err = resolver.Resolve(context.Background(), []labrunner.InputReference{{Role: "corpus-snapshot", Kind: "rag-corpus-snapshot", URI: "inputs/value.json", Digest: lab.DigestBytes([]byte("original"))}})
	if err == nil || !strings.Contains(err.Error(), "digest mismatch") {
		t.Fatalf("expected digest mismatch, got %v", err)
	}
	_, err = resolver.Resolve(context.Background(), []labrunner.InputReference{{Role: "corpus-snapshot", Kind: "rag-corpus-snapshot", URI: "../escape", Digest: lab.DigestBytes(nil)}})
	if err == nil {
		t.Fatal("expected traversal rejection")
	}
}

func TestVerifiedResolverRejectsSymlinkInput(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("value"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	resolver := &labrunner.VerifiedInputResolver{ArtifactRoot: root}
	_, err := resolver.Resolve(context.Background(), []labrunner.InputReference{{Role: "corpus-snapshot", Kind: "rag-corpus-snapshot", URI: "link", Digest: lab.DigestBytes([]byte("value"))}})
	if err == nil {
		t.Fatal("expected symlink rejection")
	}
}
