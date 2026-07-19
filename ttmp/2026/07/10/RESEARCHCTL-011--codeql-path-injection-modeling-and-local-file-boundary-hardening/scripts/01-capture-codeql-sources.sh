#!/usr/bin/env bash
set -euo pipefail

# Capture the external CodeQL references used by the intern guide as clean Markdown.
# Run from any directory; output remains in this ticket's sources/ directory.
script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
sources_dir="$script_dir/../sources"
mkdir -p "$sources_dir"

capture() {
  local url="$1"
  local out="$2"
  defuddle parse "$url" --md | fold -w 120 -s | sed 's/[[:space:]]\+$//' > "$sources_dir/$out"
}

capture 'https://codeql.github.com/codeql-query-help/go/go-path-injection/' \
  '01-go-path-injection-query.md'
capture 'https://codeql.github.com/docs/codeql-language-guides/customizing-library-models-for-go/' \
  '02-customizing-go-library-models.md'
capture 'https://docs.github.com/en/code-security/tutorials/customize-code-scanning/create-and-work-with-codeql-packs' \
  '03-codeql-packs.md'
capture 'https://github.blog/changelog/2026-04-21-codeql-now-supports-sanitizers-and-validators-in-models-as-data/' \
  '04-models-as-data-barriers.md'
