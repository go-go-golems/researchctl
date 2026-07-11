#!/usr/bin/env bash
set -euo pipefail

# Capture stable, line-numbered local evidence for the CodeQL guide.
repo_root="$(git rev-parse --show-toplevel)"
out="$repo_root/ttmp/2026/07/10/RESEARCHCTL-011--codeql-path-injection-modeling-and-local-file-boundary-hardening/sources/05-repository-evidence.txt"

{
  cd "$repo_root"
  printf '# CodeQL workflow\n'
  nl -ba .github/workflows/codeql-analysis.yml
  printf '\n# Workspace path resolution\n'
  nl -ba pkg/workbench/server/paths.go
  printf '\n# HTTP route registration and file handlers\n'
  nl -ba pkg/workbench/server/workbench.go | sed -n '95,190p;400,455p'
  printf '\n# Local project loader\n'
  nl -ba pkg/research/projectio/load.go | sed -n '1,90p'
  printf '\n# YAML/JSON local file reader\n'
  nl -ba pkg/research/spec/types.go | sed -n '280,305p'
  printf '\n# Boundary regression tests\n'
  nl -ba pkg/workbench/server/server_test.go | sed -n '95,190p'
  printf '\n# CI security workflow\n'
  nl -ba .github/workflows/dependency-scanning.yml
} | sed 's/[[:space:]]\+$//' > "$out"
