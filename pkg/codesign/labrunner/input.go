package labrunner

import (
	"bytes"
	"fmt"
	"os"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

func StageProgramInput(artifactRoot, sourcePath string) (lab.ArtifactRef, error) {
	// sourcePath is a caller-supplied local file (a CLI argument). The
	// destination below is content-addressed (SafeInputURI derives the URI
	// solely from the file digest) and sandboxed by PrepareArtifactPath, so
	// the taint from sourcePath into destination cannot escape the artifact root.
	// sourcePath is a caller-supplied local file (a CLI argument). The
	// destination below is content-addressed (SafeInputURI derives the URI
	// solely from the file digest) and sandboxed by PrepareArtifactPath, so
	// the taint from sourcePath into destination cannot escape the artifact root.
	data, err := os.ReadFile(sourcePath) // #nosec G703 -- caller-supplied local path; destination is content-addressed and sandboxed
	if err != nil {
		return lab.ArtifactRef{}, fmt.Errorf("read codesign program: %w", err)
	}
	digest := lab.DigestBytes(data)
	uri := SafeInputURI(digest)
	destination, err := lab.PrepareArtifactPath(artifactRoot, uri)
	if err != nil {
		return lab.ArtifactRef{}, err
	}
	if existing, readErr := os.ReadFile(destination); readErr == nil {
		if !bytes.Equal(existing, data) {
			return lab.ArtifactRef{}, fmt.Errorf("content-addressed program input conflict at %s", uri)
		}
	} else if !os.IsNotExist(readErr) {
		return lab.ArtifactRef{}, readErr
	} else if err := os.WriteFile(destination, data, 0o600); err != nil { // #nosec G703 -- destination is content-addressed and sandboxed under artifactRoot
		return lab.ArtifactRef{}, err
	}
	size := int64(len(data))
	return lab.ArtifactRef{Role: "program", Kind: "javascript-source", Digest: digest, SizeBytes: &size, SchemaVersion: "codesign-program/v1", URI: uri, MediaType: "application/javascript"}, nil
}
