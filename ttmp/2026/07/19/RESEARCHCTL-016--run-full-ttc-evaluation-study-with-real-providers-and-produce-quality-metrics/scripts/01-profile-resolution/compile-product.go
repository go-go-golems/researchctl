package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/require"
	ragmodule "github.com/go-go-golems/rag-evaluation-system/pkg/gojamodules/rag"
	"github.com/go-go-golems/rag-evaluation-system/pkg/ragcontract"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: compile-product <product.js> <out.json>")
		os.Exit(2)
	}
	absolute, err := filepath.Abs(os.Args[1])
	if err != nil {
		panic(err)
	}
	vm := goja.New()
	registry := require.NewRegistry()
	registry.RegisterNativeModule(ragmodule.ModuleName, ragmodule.NewLoader())
	registry.Enable(vm)
	encoded, _ := json.Marshal(filepath.ToSlash(absolute))
	value, err := vm.RunString("require(" + string(encoded) + ")")
	if err != nil {
		panic(fmt.Errorf("RAG_PRODUCT_LOAD: %w", err))
	}
	raw, err := json.Marshal(value.Export())
	if err != nil {
		panic(err)
	}
	plan, err := ragcontract.DecodeProduct(bytes.NewReader(raw))
	if err != nil {
		panic(err)
	}
	canonical, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(os.Args[2], canonical, 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote", os.Args[2], "schema", plan.SchemaVersion)
}
