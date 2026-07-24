---
Title: Run Scraper Workflow V3 experiments
Slug: researchctl-scraper-workflow-runner
Short: Execute durable Scraper workflows as generic Researchctl experiment cases and replicates.
Topics:
- researchctl
- experiments
- laboratory
- workflows
Commands:
- experiment run-plan
- experiment plan-status
- experiment execute-spec
IsTopLevel: true
IsTemplate: false
ShowPerDefault: true
SectionType: Tutorial
---

Researchctl can execute a compiled Scraper Workflow V3 plan without importing
Scraper packages or databases. The external `scraper-workflow-runner` implements
`researchctl-runner-stdio/v1` and advertises the domain
`scraper-workflow` / `scraper-workflow-execution/v2`. Version 2 requires Scraper's canonical observation projection; regenerate older domain configs rather than adapting version 1.

Researchctl owns cases, factors, replicates, experiment ordering, attempt
retries, immutable observation custody, and final artifact verification.
Scraper owns workflow nodes, leases, task attempts, retries, external effects,
and its execution artifact store. One Researchctl attempt creates one Scraper
Workflow run and emits an immediate lineage event linking both IDs.

## Build and initialize

```bash
cd /path/to/scraper
make build-go

cd /path/to/researchctl
make build
root=$(mktemp -d)
cp examples/lab/scraper-workflow-project.js "$root/project.js"
cp examples/lab/scraper-workflow-plan.js "$root/plan.js"
./researchctl lab init --project "$root/project.js" --database "$root/lab.db"
mkdir -p "$root/artifacts/inputs"
cp /path/to/scraper/examples/research-runner/input-a.json \
  "$root/artifacts/inputs/scraper-runner-a.json"
cp /path/to/scraper/examples/research-runner/input-b.json \
  "$root/artifacts/inputs/scraper-runner-b.json"
```

A laboratory database stores artifacts beneath an `artifacts/` sibling
directory. Input URIs in the canonical specification are relative to that root.
The generic process resolver verifies each declared SHA-256 digest and size
before launching the runner. The Scraper runner verifies them again before
staging them into its own content-addressed store.

## Validate and execute

```bash
./researchctl experiment validate-plan "$root/plan.js" --output json
./researchctl experiment explain-plan "$root/plan.js" --output json

./researchctl experiment run-plan "$root/plan.js" \
  --project "$root/project.js" \
  --database "$root/lab.db" \
  --runner-command /path/to/scraper/dist/scraper-workflow-runner \
  --runner-name scraper-workflow-runner \
  --runner-version v1 \
  --runner-arg=--state-root \
  --runner-arg="$root/scraper-state" \
  --runner-arg=--artifact-root \
  --runner-arg="$root/scraper-artifacts" \
  --max-attempts 2 \
  --timeout 30s \
  --runner-cancel-grace 7s \
  --output json
```

The example schedules two cases with two replicates each. Every successful
Scraper Workflow internally performs one retry and records one failed plus one
successful external operation. Those remain one Researchctl attempt unless the
runner process itself fails.

Run the identical command again. Researchctl resumes all four immutable
`(specification ID, replicate index)` identities and starts no runner process.
Use `experiment plan-status` for a read-only desired-versus-existing view.

## Failure semantics

- A retryable Workflow task remains inside one Scraper run and one Researchctl attempt.
- A terminal failed Workflow emits a `complete` frame with status `failed`; Researchctl may create another attempt according to `--max-attempts`.
- A runner crash leaves its Scraper Workflow database as evidence and causes the next Researchctl attempt to create a new Workflow run.
- A Researchctl timeout interrupts the runner, which durably cancels its subordinate Workflow before the process grace period expires.
- Output digest, package identity, input digest, protocol, or schema mismatches fail with closed codes and no arbitrary task text.

`--runner-cancel-grace` should exceed the runner's
`--cancellation-timeout`. If the runner ignores the interrupt, Researchctl
forcibly terminates it after the grace period and records the timeout or
cancellation honestly.

## Evidence to review

Inspect a run export and verify:

- one `workflow.submitted` lineage event;
- one terminal event;
- `workflow.retries = 1`;
- all canonical retry-aware timing, coverage, throughput, failure, and operation metrics;
- artifact-lineage, dependency-weighted critical-path, and closed-failure traces;
- a verified `scraper-workflow-observations/v1` artifact;
- a verified workflow output artifact;
- verified external-operation JSONL and manifest artifacts;
- a terminal payload containing the opaque Workflow run ID and plan digest.

The cross-repository smoke script exercises success, internal retry, failed
external operation, process crash after submission, Researchctl retry,
concurrent cases, multiple replicates, resume, contract drift detection, timeout,
and subordinate cancellation:

```bash
ttmp/2026/07/22/EXPERIMENT-PLATFORM-SCRAPER-RUNNER--*/scripts/01-smoke-scraper-workflow-runner.sh
```
