#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ticket_dir="$(cd "$script_dir/.." && pwd)"
fixture_dir="$ticket_dir/fixtures/lab-contracts/v1"
repo_root="$(cd "$ticket_dir/../../../../.." && pwd)"

(
  cd "$fixture_dir"
  sha256sum --check checksums.sha256
)

"$script_dir/02-validate-phase0-contracts.py"

while IFS= read -r -d '' file; do
  jq empty "$file"
done < <(find "$fixture_dir" -type f -name '*.json' -print0 | sort -z)

while IFS= read -r frame; do
  jq -e . >/dev/null <<<"$frame"
done < "$fixture_dir/protocol-frames.ndjson"

phase_zero="$(awk '/^## Phase 0 /{capture=1} /^## Phase 1 /{capture=0} capture' "$ticket_dir/tasks.md")"
if grep -q -- '- \[ \]' <<<"$phase_zero"; then
  printf 'FAIL: Phase 0 still has unchecked tasks\n' >&2
  grep -- '- \[ \]' <<<"$phase_zero" >&2
  exit 1
fi

decisions="$(awk '/^## Decision records/{capture=1} /^## Implementation plan/{capture=0} capture' "$ticket_dir/design-doc/01-cross-purpose-research-laboratory-architecture-and-implementation-guide.md")"
if grep -q -- '\*\*Status:\*\* proposed' <<<"$decisions"; then
  printf 'FAIL: Phase 0 still has proposed decision records\n' >&2
  exit 1
fi

(
  cd "$repo_root"
  docmgr validate frontmatter --doc "$ticket_dir/reference/02-phase-0-contract-freeze.md" --suggest-fixes >/dev/null
)

printf 'OK: Phase 0 acceptance passed\n'
