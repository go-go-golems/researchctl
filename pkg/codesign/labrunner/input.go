package labrunner

import (
	"bytes"
	"fmt"
	"os"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

func StageProgramInput(artifactRoot, sourcePath string) (lab.ArtifactRef, error) {
	data, err := os.ReadFile(sourcePath)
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
	} else if err := os.WriteFile(destination, data, 0o644); err != nil {
		return lab.ArtifactRef{}, err
	}
	size := int64(len(data))
	return lab.ArtifactRef{Role: "program", Kind: "javascript-source", Digest: digest, SizeBytes: &size, SchemaVersion: "codesign-program/v1", URI: uri, MediaType: "application/javascript"}, nil
}
