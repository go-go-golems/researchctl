#!/usr/bin/env bash
set -euo pipefail

cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl

# Confirm current researchctl native module state and provider gap.
docmgr ticket list
find pkg -path '*xgoja*' -type f -print | sort || true
nl -ba pkg/gojamodules/researchctl/module.go | sed -n '1,90p'
nl -ba pkg/gojamodules/codesign/module.go | sed -n '1,90p'
nl -ba pkg/research/projectio/load.go | sed -n '1,160p'

# Review local xgoja docs and provider patterns.
xgoja help --all
xgoja help user-guide
xgoja help xgoja-v2-reference
xgoja help provider-runtime-config-and-host-services
nl -ba /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providerapi/module.go | sed -n '1,130p'
nl -ba /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providerapi/provider_registry.go | sed -n '1,130p'
nl -ba /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providerapi/help.go | sed -n '1,80p'
nl -ba /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providers/core/core.go | sed -n '1,110p'
nl -ba /home/manuel/code/wesen/go-go-golems/goja-text/pkg/xgoja/providers/text/text.go | sed -n '1,110p'
