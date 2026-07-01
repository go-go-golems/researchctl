// Package codesign exposes the researchctl CPU/GPU codesign runtime as a
// go-go-goja native module available through require("codesign").
//
// The module is intended for trusted local scripts, notebooks, jsverbs, and
// future workbench runtimes. It can execute simulations and write artifacts, so
// project loaders should not enable it implicitly.
package codesign
