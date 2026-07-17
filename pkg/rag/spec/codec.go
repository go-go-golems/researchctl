package spec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

func DecodeJSON(reader io.Reader) (*Specification, error) {
	raw, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read RAG specification: %w", err)
	}
	canonical, err := lab.CanonicalizeJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("canonicalize RAG specification: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(canonical))
	decoder.DisallowUnknownFields()
	var specification Specification
	if err := decoder.Decode(&specification); err != nil {
		return nil, fmt.Errorf("decode RAG specification: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("decode RAG specification: trailing JSON value")
		}
		return nil, fmt.Errorf("decode RAG specification trailing content: %w", err)
	}
	return &specification, nil
}
