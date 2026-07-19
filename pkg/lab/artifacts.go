package lab

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

func ValidateArtifactChecks(export RunExport, checks []ArtifactCheck) error {
	type expectedCheck struct {
		URI       string
		Digest    string
		SizeBytes int64
	}
	expected := map[string]expectedCheck{}
	for index, input := range export.Specification.CanonicalIdentity.Inputs {
		if input.URI == "" || input.Digest == "" {
			continue
		}
		if input.SizeBytes == nil {
			return fmt.Errorf("specification input %q has no sizeBytes", input.Role)
		}
		expected[fmt.Sprintf("specification/%d", index+1)] = expectedCheck{URI: input.URI, Digest: input.Digest, SizeBytes: *input.SizeBytes}
	}
	for _, attempt := range export.Attempts {
		for _, artifact := range attempt.Artifacts {
			expected[fmt.Sprintf("%s/%d", attempt.ID, artifact.Ordinal)] = expectedCheck{URI: artifact.URI, Digest: artifact.Digest, SizeBytes: artifact.SizeBytes}
		}
	}
	if len(checks) != len(expected) {
		return fmt.Errorf("artifact checks: got %d, expected %d", len(checks), len(expected))
	}
	seen := map[string]bool{}
	for _, check := range checks {
		key := fmt.Sprintf("%s/%d", check.AttemptID, check.Ordinal)
		want, ok := expected[key]
		if !ok || seen[key] {
			return fmt.Errorf("artifact checks: unexpected or duplicate check %q", key)
		}
		seen[key] = true
		if !check.OK || check.URI != want.URI || check.Digest != want.Digest || check.SizeBytes != want.SizeBytes {
			return fmt.Errorf("artifact checks: failed or mismatched check %q", key)
		}
	}
	return nil
}

func VerifyRunExportArtifacts(baseDir string, export RunExport) ([]ArtifactCheck, error) {
	var checks []ArtifactCheck
	for index, input := range export.Specification.CanonicalIdentity.Inputs {
		if input.URI == "" || input.Digest == "" {
			continue
		}
		if input.SizeBytes == nil {
			return nil, fmt.Errorf("specification input %q has local uri and digest but no sizeBytes", input.Role)
		}
		check, err := verifyArtifact(baseDir, "specification", int64(index+1), input.URI, input.Digest, *input.SizeBytes, input.SchemaVersion)
		if err != nil {
			return nil, err
		}
		checks = append(checks, check)
	}
	for _, attempt := range export.Attempts {
		for _, artifact := range attempt.Artifacts {
			check, err := verifyArtifact(baseDir, attempt.ID, artifact.Ordinal, artifact.URI, artifact.Digest, artifact.SizeBytes, artifact.SchemaVersion)
			if err != nil {
				return nil, err
			}
			checks = append(checks, check)
		}
	}
	if err := ValidateArtifactChecks(export, checks); err != nil {
		return nil, err
	}
	return checks, nil
}

func verifyArtifact(baseDir, attemptID string, ordinal int64, uri, expectedDigest string, expectedSize int64, schemaVersion string) (ArtifactCheck, error) {
	check := ArtifactCheck{AttemptID: attemptID, Ordinal: ordinal, URI: uri, Digest: expectedDigest, SizeBytes: expectedSize}
	resolved, err := ResolveArtifactPath(baseDir, uri)
	if err != nil {
		return check, fmt.Errorf("artifact %s/%d: %w", attemptID, ordinal, err)
	}
	if schemaVersion == ArtifactTreeSchemaVersion {
		digest, size, err := VerifyArtifactTree(resolved)
		if err != nil {
			return check, fmt.Errorf("artifact %s/%d: %w", attemptID, ordinal, err)
		}
		if digest != expectedDigest || size != expectedSize {
			return check, fmt.Errorf("artifact %s/%d: tree identity mismatch: got digest=%s size=%d, expected digest=%s size=%d", attemptID, ordinal, digest, size, expectedDigest, expectedSize)
		}
		check.OK = true
		return check, nil
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return check, fmt.Errorf("stat %q: %w", uri, err)
	}
	if !info.Mode().IsRegular() {
		return check, fmt.Errorf("%q is not a regular file", uri)
	}
	if info.Size() != expectedSize {
		return check, fmt.Errorf("%q size mismatch: got %d, expected %d", uri, info.Size(), expectedSize)
	}
	digest, err := DigestFile(resolved)
	if err != nil {
		return check, err
	}
	if digest != expectedDigest {
		return check, fmt.Errorf("%q digest mismatch: got %s, expected %s", uri, digest, expectedDigest)
	}
	check.OK = true
	return check, nil
}

func PrepareArtifactPath(baseDir, artifactURI string) (string, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return "", err
	}
	rootInfo, err := os.Lstat(baseDir)
	if err != nil {
		return "", err
	}
	if rootInfo.Mode()&os.ModeSymlink != 0 || !rootInfo.IsDir() {
		return "", fmt.Errorf("artifact root must be a real directory")
	}
	parsed, err := url.Parse(artifactURI)
	if err != nil {
		return "", err
	}
	if parsed.Scheme != "" || parsed.Host != "" || parsed.RawQuery != "" || parsed.Fragment != "" || strings.ContainsRune(parsed.Path, '\x00') || strings.Contains(parsed.Path, "\\") {
		return "", fmt.Errorf("artifact URI must be a relative POSIX path")
	}
	clean := path.Clean(parsed.Path)
	if clean == "." || clean == ".." || clean != parsed.Path || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return "", fmt.Errorf("artifact URI escapes the artifact root or is not normalized")
	}
	root, err := filepath.Abs(baseDir)
	if err != nil {
		return "", err
	}
	current := root
	components := strings.Split(clean, "/")
	for _, component := range components[:len(components)-1] {
		current = filepath.Join(current, filepath.FromSlash(component))
		info, statErr := os.Lstat(current)
		if os.IsNotExist(statErr) {
			if mkdirErr := os.Mkdir(current, 0o755); mkdirErr != nil {
				return "", mkdirErr
			}
			continue
		}
		if statErr != nil {
			return "", statErr
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return "", fmt.Errorf("artifact path component %q is not a real directory", component)
		}
	}
	destination := filepath.Join(current, filepath.FromSlash(components[len(components)-1]))
	if info, statErr := os.Lstat(destination); statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return "", fmt.Errorf("artifact destination is not a regular file")
		}
		if count, ok := fileLinkCount(info); ok && count > 1 {
			return "", fmt.Errorf("artifact destination is a hard-linked file")
		}
	} else if !os.IsNotExist(statErr) {
		return "", statErr
	}
	if !withinRoot(root, destination) {
		return "", fmt.Errorf("artifact destination escapes the artifact root")
	}
	return destination, nil
}

func ResolveArtifactPath(baseDir, artifactURI string) (string, error) {
	parsed, err := url.Parse(artifactURI)
	if err != nil {
		return "", fmt.Errorf("parse artifact URI: %w", err)
	}
	if parsed.Scheme != "" || parsed.Host != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("artifact URI must be a relative path")
	}
	if strings.ContainsRune(parsed.Path, '\x00') || strings.Contains(parsed.Path, "\\") {
		return "", fmt.Errorf("artifact URI contains an invalid path character")
	}
	clean := path.Clean(parsed.Path)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return "", fmt.Errorf("artifact URI escapes the artifact root")
	}
	root, err := filepath.Abs(baseDir)
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("resolve artifact root: %w", err)
	}
	candidate := filepath.Join(root, filepath.FromSlash(clean))
	resolved, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", fmt.Errorf("resolve artifact path %q: %w", artifactURI, err)
	}
	if !withinRoot(root, resolved) {
		return "", fmt.Errorf("artifact URI escapes the artifact root through a symlink")
	}
	return resolved, nil
}

func VerifyArtifactTree(manifestPath string) (string, int64, error) {
	return VerifyArtifactTreeAt(manifestPath, filepath.Dir(manifestPath))
}

func VerifyArtifactTreeAt(manifestPath, root string) (string, int64, error) {
	file, err := os.Open(manifestPath)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = file.Close() }()
	var manifest ArtifactTree
	if err := decodeStrict(file, &manifest); err != nil {
		return "", 0, err
	}
	if manifest.SchemaVersion != ArtifactTreeSchemaVersion {
		return "", 0, fmt.Errorf("unsupported artifact tree schema %q", manifest.SchemaVersion)
	}
	paths := make([]string, len(manifest.Entries))
	for index, entry := range manifest.Entries {
		paths[index] = entry.Path
		if entry.Kind != "file" || !digestPattern.MatchString(entry.Digest) || entry.SizeBytes < 0 {
			return "", 0, fmt.Errorf("entries[%d]: regular file, SHA-256 digest, and non-negative size are required", index)
		}
	}
	if !sort.StringsAreSorted(paths) {
		return "", 0, fmt.Errorf("artifact tree entries must be sorted by path")
	}
	for index := 1; index < len(paths); index++ {
		if paths[index] == paths[index-1] {
			return "", 0, fmt.Errorf("duplicate artifact tree path %q", paths[index])
		}
	}
	var total int64
	for index, entry := range manifest.Entries {
		clean := path.Clean(entry.Path)
		if clean != entry.Path || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") || strings.Contains(entry.Path, "\\") {
			return "", 0, fmt.Errorf("entries[%d]: path is not a normalized relative POSIX path", index)
		}
		original := filepath.Join(root, filepath.FromSlash(clean))
		if err := rejectSymlinkComponents(root, clean); err != nil {
			return "", 0, fmt.Errorf("entries[%d]: %w", index, err)
		}
		originalInfo, err := os.Lstat(original)
		if err != nil {
			return "", 0, err
		}
		if count, ok := fileLinkCount(originalInfo); ok && count > 1 {
			return "", 0, fmt.Errorf("entries[%d]: hard-linked files are ambiguous", index)
		}
		resolved, err := ResolveArtifactPath(root, entry.Path)
		if err != nil {
			return "", 0, fmt.Errorf("entries[%d]: %w", index, err)
		}
		info, err := os.Stat(resolved)
		if err != nil {
			return "", 0, err
		}
		if !info.Mode().IsRegular() {
			return "", 0, fmt.Errorf("entries[%d]: path is not a regular non-symlink file", index)
		}
		if info.Size() != entry.SizeBytes {
			return "", 0, fmt.Errorf("entries[%d]: size mismatch", index)
		}
		digest, err := DigestFile(resolved)
		if err != nil {
			return "", 0, err
		}
		if digest != entry.Digest {
			return "", 0, fmt.Errorf("entries[%d]: digest mismatch", index)
		}
		total += info.Size()
	}
	digest, _, err := ContentDigestJSON(manifest)
	return digest, total, err
}

func rejectSymlinkComponents(root, relative string) error {
	current := root
	for _, component := range strings.Split(relative, "/") {
		current = filepath.Join(current, filepath.FromSlash(component))
		info, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlinks are not valid artifact-tree paths")
		}
	}
	return nil
}

func fileLinkCount(info os.FileInfo) (uint64, bool) {
	value := reflect.ValueOf(info.Sys())
	if !value.IsValid() {
		return 0, false
	}
	if value.Kind() == reflect.Pointer {
		value = value.Elem()
	}
	if !value.IsValid() || value.Kind() != reflect.Struct {
		return 0, false
	}
	field := value.FieldByName("Nlink")
	if !field.IsValid() {
		return 0, false
	}
	switch field.Kind() {
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return field.Uint(), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		count := field.Int()
		// count is guaranteed non-negative by the guard below, so the widening
		// conversion cannot overflow.
		return uint64(count), count >= 0 // #nosec G115 -- guarded by count >= 0
	case reflect.Invalid, reflect.Bool, reflect.Uintptr, reflect.Float32, reflect.Float64,
		reflect.Complex64, reflect.Complex128, reflect.Array, reflect.Chan, reflect.Func,
		reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice, reflect.String,
		reflect.Struct, reflect.UnsafePointer:
		return 0, false
	}
	return 0, false
}

func DigestBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func DigestFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return "", err
	}
	return "sha256:" + hex.EncodeToString(digest.Sum(nil)), nil
}

func RunExportDigest(export RunExport) (string, []byte, error) {
	return ContentDigestJSON(export)
}

func ReadArtifactTree(path string) (*ArtifactTree, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	var tree ArtifactTree
	if err := decodeStrict(file, &tree); err != nil {
		return nil, err
	}
	return &tree, nil
}

func withinRoot(root, candidate string) bool {
	relative, err := filepath.Rel(root, candidate)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && !filepath.IsAbs(relative)
}
