package artifacts

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const ProgramManifestKind = "CodesignProgramManifest"

type ProgramManifest struct {
	SchemaVersion int              `json:"schemaVersion" yaml:"schemaVersion"`
	Kind          string           `json:"kind" yaml:"kind"`
	Entry         SourceRef        `json:"entry" yaml:"entry"`
	LocalSources  []SourceRef      `json:"localSources,omitempty" yaml:"localSources,omitempty"`
	Runtime       RuntimeRef       `json:"runtime" yaml:"runtime"`
	Callbacks     []CallbackSource `json:"callbacks,omitempty" yaml:"callbacks,omitempty"`
}

type SourceRef struct {
	Path string `json:"path" yaml:"path"`
	Hash string `json:"hash" yaml:"hash"`
}

type RuntimeRef struct {
	Command         string   `json:"command" yaml:"command"`
	SelectedModules []string `json:"selectedModules" yaml:"selectedModules"`
}

type CallbackSource struct {
	Kind   string `json:"kind" yaml:"kind"`
	ID     string `json:"id" yaml:"id"`
	Source string `json:"source" yaml:"source"`
}

func WriteProgramManifest(path string, manifest ProgramManifest) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	enc := yaml.NewEncoder(f)
	enc.SetIndent(2)
	if err := enc.Encode(manifest); err != nil {
		_ = enc.Close()
		return err
	}
	return enc.Close()
}

func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

func SourceRefForPath(path string) (SourceRef, error) {
	hash, err := FileSHA256(path)
	if err != nil {
		return SourceRef{}, fmt.Errorf("hash source %s: %w", path, err)
	}
	return SourceRef{Path: filepath.ToSlash(path), Hash: hash}, nil
}
