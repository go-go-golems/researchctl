package server

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func resolveWorkspacePath(workspace string, requested string, allowMissingLeaf bool) (string, error) {
	if strings.TrimSpace(requested) == "" {
		return "", fmt.Errorf("path is required")
	}
	if filepath.IsAbs(requested) {
		return "", fmt.Errorf("absolute paths are not allowed")
	}
	cleanRel := filepath.Clean(filepath.FromSlash(requested))
	if cleanRel == "." {
		return "", fmt.Errorf("path must name a file or directory below the workspace")
	}
	if cleanRel == ".." || strings.HasPrefix(cleanRel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("parent traversal is not allowed")
	}

	workspaceAbs, err := filepath.Abs(workspace)
	if err != nil {
		return "", fmt.Errorf("resolve workspace: %w", err)
	}
	workspaceReal, err := filepath.EvalSymlinks(workspaceAbs)
	if err != nil {
		return "", fmt.Errorf("resolve workspace symlinks: %w", err)
	}

	candidate := filepath.Join(workspaceReal, cleanRel)
	checkPath := candidate
	if allowMissingLeaf {
		checkPath = nearestExistingAncestor(candidate)
	}
	realCheckPath, err := filepath.EvalSymlinks(checkPath)
	if err != nil {
		return "", fmt.Errorf("resolve path symlinks: %w", err)
	}
	if !isWithin(workspaceReal, realCheckPath) {
		return "", fmt.Errorf("path escapes workspace")
	}
	if !allowMissingLeaf {
		return realCheckPath, nil
	}

	remainingPath, err := filepath.Rel(checkPath, candidate)
	if err != nil || filepath.IsAbs(remainingPath) || strings.HasPrefix(remainingPath, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes workspace")
	}
	if remainingPath == "." {
		return realCheckPath, nil
	}
	// codeql[go/path-injection] -- realCheckPath is the canonical realpath of a
	// workspace descendant (enforced by the EvalSymlinks + isWithin checks
	// above), and remainingPath is a non-absolute, non-traversing relative
	// suffix computed from a workspace-rooted candidate after those checks.
	// Joining them cannot escape the workspace root.
	return filepath.Join(realCheckPath, remainingPath), nil
}

func nearestExistingAncestor(path string) string {
	current := path
	for {
		if _, err := os.Stat(current); err == nil {
			return current
		}
		next := filepath.Dir(current)
		if next == current {
			return current
		}
		current = next
	}
}

func isWithin(root string, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
