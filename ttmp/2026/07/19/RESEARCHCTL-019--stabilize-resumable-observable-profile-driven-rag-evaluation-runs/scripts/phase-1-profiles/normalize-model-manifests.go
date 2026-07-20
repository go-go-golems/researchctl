package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-go-golems/rag-evaluation-system/pkg/ragcontract"
)

func main() {
	if len(os.Args) != 2 {
		panic("usage: normalize-model-manifests <directory>")
	}
	entries, err := os.ReadDir(os.Args[1])
	if err != nil { panic(err) }
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") { continue }
		path := filepath.Join(os.Args[1], entry.Name())
		data, err := os.ReadFile(path)
		if err != nil { panic(err) }
		var manifest ragcontract.ModelManifest
		if err := json.Unmarshal(data, &manifest); err != nil { panic(err) }
		if !validSHA256(manifest.ModelDigest) {
			manifest.ModelDigest, err = ragcontract.Digest(struct {
				Adapter string
				Model string
				Implementation string
			}{manifest.ProviderAdapterVersion, manifest.ModelID, manifest.ImplementationVersion})
			if err != nil { panic(err) }
		}
		manifest.Digest = ""
		manifest.Digest, err = ragcontract.Digest(manifest)
		if err != nil { panic(err) }
		out, err := json.MarshalIndent(manifest, "", "\t")
		if err != nil { panic(err) }
		if err := os.WriteFile(path, append(out, '\n'), 0o644); err != nil { panic(err) }
		fmt.Println(path, manifest.Digest, manifest.ModelDigest)
	}
}

func validSHA256(value string) bool {
	if !strings.HasPrefix(value, "sha256:") || len(value) != 71 { return false }
	for _, r := range value[7:] {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') { return false }
	}
	return true
}
