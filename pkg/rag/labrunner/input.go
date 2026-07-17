package labrunner

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

// StageInput copies one immutable file manifest/artifact into project custody
// under a content-addressed URI and returns the core input reference.
func StageInput(artifactRoot, sourcePath, role, kind, schemaVersion, mediaType string) (lab.ArtifactRef, error) {
	if !artifactLeafPattern.MatchString(role) || !artifactLeafPattern.MatchString(kind) {
		return lab.ArtifactRef{}, fmt.Errorf("invalid RAG input role or kind")
	}
	data, err := os.ReadFile(sourcePath)
	if err != nil {
		return lab.ArtifactRef{}, err
	}
	digest := lab.DigestBytes(data)
	extension := strings.ToLower(filepath.Ext(sourcePath))
	if len(extension) > 12 || strings.ContainsAny(extension, `/\\`) {
		extension = ""
	}
	uri := filepath.ToSlash(filepath.Join("inputs", role, strings.TrimPrefix(digest, "sha256:")+extension))
	destination, err := lab.PrepareArtifactPath(artifactRoot, uri)
	if err != nil {
		return lab.ArtifactRef{}, err
	}
	if existing, readErr := os.ReadFile(destination); readErr == nil {
		if !bytes.Equal(existing, data) {
			return lab.ArtifactRef{}, fmt.Errorf("content-addressed RAG input conflict at %s", uri)
		}
	} else if !os.IsNotExist(readErr) {
		return lab.ArtifactRef{}, readErr
	} else if err := os.WriteFile(destination, data, 0o644); err != nil {
		return lab.ArtifactRef{}, err
	}
	size := int64(len(data))
	return lab.ArtifactRef{Role: role, Kind: kind, Digest: digest, SizeBytes: &size, URI: uri, SchemaVersion: schemaVersion, MediaType: mediaType}, nil
}
