package lab

import (
	"bytes"
	"encoding/json"
	"testing"
)

func FuzzCanonicalJSONIsIdempotent(f *testing.F) {
	for _, seed := range []string{
		`null`, `true`, `{"b":2,"a":1}`, `["é","é",9007199254740991]`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		decoder := json.NewDecoder(bytes.NewReader(input))
		decoder.UseNumber()
		var value any
		if err := decoder.Decode(&value); err != nil {
			return
		}
		if decoder.Decode(new(any)) == nil {
			return
		}
		first, err := CanonicalJSON(value)
		if err != nil {
			return
		}
		decoder = json.NewDecoder(bytes.NewReader(first))
		decoder.UseNumber()
		var normalized any
		if err := decoder.Decode(&normalized); err != nil {
			t.Fatalf("canonical output is not JSON: %v\n%s", err, first)
		}
		second, err := CanonicalJSON(normalized)
		if err != nil {
			t.Fatalf("canonical output cannot be canonicalized: %v", err)
		}
		if !bytes.Equal(first, second) {
			t.Fatalf("canonicalization is not idempotent:\n%s\n%s", first, second)
		}
	})
}

func FuzzDecodeRunExportNeverPanics(f *testing.F) {
	for _, seed := range []string{`{}`, `null`, `{"schemaVersion":"researchctl-run-export/v1"}`, `{"x":1,"x":2}`} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		_, _ = DecodeRunExport(bytes.NewReader(input))
	})
}
