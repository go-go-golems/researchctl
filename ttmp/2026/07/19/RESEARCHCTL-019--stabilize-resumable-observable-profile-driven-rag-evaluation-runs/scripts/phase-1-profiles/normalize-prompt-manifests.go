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
	if len(os.Args) != 2 { panic("usage: normalize-prompt-manifests <directory>") }
	dir := os.Args[1]
	entries, err := os.ReadDir(dir)
	if err != nil { panic(err) }
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") { continue }
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil { panic(err) }
		var manifest ragcontract.PromptManifest
		if err := json.Unmarshal(data, &manifest); err != nil { panic(err) }
		textPath := filepath.Join(dir, strings.TrimSuffix(entry.Name(), ".json")+".txt")
		text, err := os.ReadFile(textPath)
		if err != nil { panic(err) }
		manifest.TemplateDigest, err = ragcontract.Digest(string(text))
		if err != nil { panic(err) }
		manifest.Digest = ""
		manifest.Digest, err = ragcontract.Digest(manifest)
		if err != nil { panic(err) }
		out, err := json.MarshalIndent(manifest, "", "\t")
		if err != nil { panic(err) }
		if err := os.WriteFile(path, append(out, '\n'), 0o644); err != nil { panic(err) }
		fmt.Println(path, manifest.Digest, manifest.TemplateDigest)
	}
}
