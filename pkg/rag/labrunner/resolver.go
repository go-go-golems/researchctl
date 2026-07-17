package labrunner

import (
	"context"
	"fmt"
	"os"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

type CatalogResolver interface {
	ResolveCatalog(context.Context, InputReference) (ResolvedInput, error)
}

type VerifiedInputResolver struct {
	ArtifactRoot string
	Catalog      CatalogResolver
}

func (r *VerifiedInputResolver) Resolve(ctx context.Context, references []InputReference) (ResolvedInputs, error) {
	if r == nil {
		return ResolvedInputs{}, fmt.Errorf("input resolver is required")
	}
	result := ResolvedInputs{ByRole: map[string]ResolvedInput{}}
	for _, reference := range references {
		if err := ctx.Err(); err != nil {
			return ResolvedInputs{}, err
		}
		if _, exists := result.ByRole[reference.Role]; exists {
			return ResolvedInputs{}, fmt.Errorf("duplicate input role %q", reference.Role)
		}
		if reference.URI != "" {
			resolved, err := r.resolveFile(reference)
			if err != nil {
				return ResolvedInputs{}, err
			}
			result.ByRole[reference.Role] = resolved
			continue
		}
		if reference.CatalogSource != "" {
			if r.Catalog == nil {
				return ResolvedInputs{}, fmt.Errorf("catalog resolver is required for role %q", reference.Role)
			}
			resolved, err := r.Catalog.ResolveCatalog(ctx, reference)
			if err != nil {
				return ResolvedInputs{}, err
			}
			if resolved.Role != reference.Role || resolved.Kind != reference.Kind {
				return ResolvedInputs{}, fmt.Errorf("catalog returned mismatched role or kind for %q", reference.Role)
			}
			result.ByRole[reference.Role] = resolved
			continue
		}
		// A digest-only logical input is valid for identity but cannot supply
		// executable bytes. Preserve it for executors that resolve content by
		// digest through another already-configured immutable service.
		if reference.Digest == "" {
			return ResolvedInputs{}, fmt.Errorf("input role %q has no URI, catalog, or digest", reference.Role)
		}
		result.ByRole[reference.Role] = ResolvedInput{Role: reference.Role, Kind: reference.Kind, ID: reference.ID, Metadata: reference.Metadata}
	}
	return result, nil
}

func (r *VerifiedInputResolver) resolveFile(reference InputReference) (ResolvedInput, error) {
	path, err := lab.ResolveArtifactPath(r.ArtifactRoot, reference.URI)
	if err != nil {
		return ResolvedInput{}, fmt.Errorf("resolve input %q: %w", reference.Role, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return ResolvedInput{}, fmt.Errorf("stat input %q: %w", reference.Role, err)
	}
	if !info.Mode().IsRegular() {
		return ResolvedInput{}, fmt.Errorf("input %q is not a regular file", reference.Role)
	}
	if reference.SizeBytes != nil && info.Size() != *reference.SizeBytes {
		return ResolvedInput{}, fmt.Errorf("input %q size mismatch: got %d want %d", reference.Role, info.Size(), *reference.SizeBytes)
	}
	digest, err := lab.DigestFile(path)
	if err != nil {
		return ResolvedInput{}, err
	}
	if reference.Digest != "" && digest != reference.Digest {
		return ResolvedInput{}, fmt.Errorf("input %q digest mismatch: got %s want %s", reference.Role, digest, reference.Digest)
	}
	manifest, err := os.ReadFile(path)
	if err != nil {
		return ResolvedInput{}, err
	}
	return ResolvedInput{Role: reference.Role, Kind: reference.Kind, ID: reference.ID, Manifest: manifest, Path: path, Metadata: reference.Metadata}, nil
}
