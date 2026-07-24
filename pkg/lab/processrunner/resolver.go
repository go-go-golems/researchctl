package processrunner

import (
	"context"
	"fmt"
	"os"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

// VerifiedInputResolver resolves artifact-root-relative files and verifies their
// declared digest and size. Catalog aliases are intentionally unsupported here:
// domain adapters must resolve them to ordinary ArtifactRef values before a run
// reaches the generic laboratory.
type VerifiedInputResolver struct{}

func (VerifiedInputResolver) Resolve(ctx context.Context, artifactRoot string, references []lab.ArtifactRef) ([]ResolvedInput, error) {
	result := make([]ResolvedInput, 0, len(references))
	selectors := map[string]struct{}{}
	for index, reference := range references {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		selector := reference.Role + "\x00" + reference.Kind + "\x00" + reference.ID
		if _, exists := selectors[selector]; exists {
			return nil, fmt.Errorf("PROCESS_RUNNER_INPUT_DUPLICATE: inputs[%d] duplicates selector %q/%q/%q", index, reference.Role, reference.Kind, reference.ID)
		}
		selectors[selector] = struct{}{}
		if reference.Catalog != nil {
			return nil, fmt.Errorf("PROCESS_RUNNER_INPUT_CATALOG: role %q contains unresolved catalog alias %s/%s", reference.Role, reference.Catalog.Namespace, reference.Catalog.ID)
		}
		resolved := ResolvedInput{Reference: reference}
		if reference.URI == "" {
			if reference.Digest == "" && reference.ID == "" {
				return nil, fmt.Errorf("PROCESS_RUNNER_INPUT_UNRESOLVED: role %q has no URI, digest, or ID", reference.Role)
			}
			result = append(result, resolved)
			continue
		}
		path, err := lab.ResolveArtifactPath(artifactRoot, reference.URI)
		if err != nil {
			return nil, fmt.Errorf("PROCESS_RUNNER_INPUT_PATH: resolve role %q: %w", reference.Role, err)
		}
		info, err := os.Lstat(path)
		if err != nil {
			return nil, fmt.Errorf("PROCESS_RUNNER_INPUT_STAT: role %q: %w", reference.Role, err)
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("PROCESS_RUNNER_INPUT_TYPE: role %q is not a regular non-symlink file", reference.Role)
		}
		if reference.SizeBytes != nil && info.Size() != *reference.SizeBytes {
			return nil, fmt.Errorf("PROCESS_RUNNER_INPUT_SIZE: role %q size mismatch: got %d want %d", reference.Role, info.Size(), *reference.SizeBytes)
		}
		digest, err := lab.DigestFile(path)
		if err != nil {
			return nil, fmt.Errorf("PROCESS_RUNNER_INPUT_DIGEST: role %q: %w", reference.Role, err)
		}
		if reference.Digest != "" && digest != reference.Digest {
			return nil, fmt.Errorf("PROCESS_RUNNER_INPUT_DIGEST: role %q digest mismatch: got %s want %s", reference.Role, digest, reference.Digest)
		}
		resolved.Path = path
		result = append(result, resolved)
	}
	return result, nil
}
