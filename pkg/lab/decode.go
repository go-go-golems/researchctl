package lab

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

func ReadExecutionIdentity(path string) (*ExecutionIdentity, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	return DecodeExecutionIdentity(file)
}

func DecodeExecutionIdentity(reader io.Reader) (*ExecutionIdentity, error) {
	var identity ExecutionIdentity
	if err := decodeStrict(reader, &identity); err != nil {
		return nil, err
	}
	if err := ValidateExecutionIdentity(identity); err != nil {
		return nil, err
	}
	return &identity, nil
}

func ReadSpecificationRecord(path string) (*SpecificationRecord, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	return DecodeSpecificationRecord(file)
}

func DecodeSpecificationRecord(reader io.Reader) (*SpecificationRecord, error) {
	var record SpecificationRecord
	if err := decodeStrict(reader, &record); err != nil {
		return nil, err
	}
	if err := ValidateExecutionIdentity(record.CanonicalIdentity); err != nil {
		return nil, err
	}
	id, _, err := ExecutionID(record.CanonicalIdentity)
	if err != nil {
		return nil, err
	}
	if record.ID != "" && record.ID != id {
		return nil, fmt.Errorf("specification id %q does not match canonical identity %q", record.ID, id)
	}
	if record.IdentityScheme != "" && record.IdentityScheme != ExecutionIdentityScheme {
		return nil, fmt.Errorf("unsupported identity scheme %q", record.IdentityScheme)
	}
	if record.ID == "" {
		record.ID = id
	}
	if record.IdentityScheme == "" {
		record.IdentityScheme = ExecutionIdentityScheme
	}
	return &record, nil
}

func ReadRunExport(path string) (*RunExport, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	return DecodeRunExport(file)
}

func DecodeRunExport(reader io.Reader) (*RunExport, error) {
	var export RunExport
	if err := decodeStrict(reader, &export); err != nil {
		return nil, err
	}
	if err := ValidateRunExport(export); err != nil {
		return nil, err
	}
	return &export, nil
}

func decodeStrict(reader io.Reader, target any) error {
	raw, err := io.ReadAll(reader)
	if err != nil {
		return fmt.Errorf("read JSON: %w", err)
	}
	if _, err := CanonicalizeJSON(raw); err != nil {
		return fmt.Errorf("decode JSON: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("decode JSON: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return fmt.Errorf("decode JSON: trailing value")
		}
		return fmt.Errorf("decode JSON trailing content: %w", err)
	}
	return nil
}
