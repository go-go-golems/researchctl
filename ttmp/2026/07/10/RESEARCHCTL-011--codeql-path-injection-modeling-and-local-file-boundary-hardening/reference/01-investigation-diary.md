---
Title: Investigation diary
Ticket: RESEARCHCTL-011
Status: active
Topics:
    - researchctl
    - codeql
    - security
    - architecture
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: .github/workflows/codeql-analysis.yml
      Note: Current CodeQL Action wiring and future model-pack integration point.
    - Path: pkg/workbench/server/paths.go
      Note: Existing workspace containment algorithm evaluated by this ticket.
    - Path: pkg/workbench/server/workbench.go
      Note: HTTP path and inline-source consumers of the workspace boundary.
    - Path: repo://ttmp/2026/07/10/RESEARCHCTL-011--codeql-path-injection-modeling-and-local-file-boundary-hardening/sources/05-repository-evidence.txt
      Note: Captured evidence used to support architecture claims
    - Path: ttmp/2026/07/10/RESEARCHCTL-011--codeql-path-injection-modeling-and-local-file-boundary-hardening/scripts/01-capture-codeql-sources.sh
      Note: |-
        Reproducibly captures the external CodeQL material with Defuddle.
        Defuddle capture process for external CodeQL references
    - Path: ttmp/2026/07/10/RESEARCHCTL-011--codeql-path-injection-modeling-and-local-file-boundary-hardening/scripts/02-capture-repository-evidence.sh
      Note: |-
        Reproducibly records line-numbered implementation evidence.
        Reproducible line-numbered repository evidence capture
ExternalSources: []
Summary: Chronological research record for the CodeQL path-injection model-pack design.
LastUpdated: 2026-07-10T20:15:29.2986397-04:00
WhatFor: Preserve meaningful CodeQL CWE-022 coverage while eliminating only verified false positives.
WhenToUse: Resume this ticket or review changes to filesystem-backed workbench endpoints.
---


# Diary

## Goal

This diary records the evidence gathering and design work for teaching CodeQL about researchctl's verified workspace path boundary without suppressing future path-injection findings.

## Step 1: Establish the CodeQL and runtime-boundary evidence

The initial PR review contained four `go/path-injection` findings. Two identify the intentionally general local project-loading API, and two identify workbench path construction whose containment proof CodeQL cannot infer. Before proposing a model, I separated these two trust domains and captured the exact code and external documentation that support the distinction.

The resulting guide is deliberately conservative: it treats an HTTP request as untrusted even though the current server is advertised as local, and it treats a custom CodeQL model as security-sensitive configuration rather than as a cosmetic way to make CI green. This step also captured the dependency-review remediation context: enabling Dependency Graph exposed vulnerable `golang.org/x/crypto` and `excelize` dependencies, which were upgraded in code commits `326bd5b` and `33d383d`.

### Prompt Context

**User prompt (verbatim):** "continue, defuddle files that are interesting, and then also write a guide for building custom codeql thingies.

Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable."

**Assistant interpretation:** Continue the CodeQL remediation investigation, use Defuddle to preserve relevant external sources, create a new ticket with an intern-oriented technical design and implementation guide for custom CodeQL models, and upload the completed documentation bundle to reMarkable.

**Inferred user intent:** Obtain a durable, implementation-ready explanation of the CodeQL path-injection findings and a safe approach to custom CodeQL configuration that future interns can execute and review.

**Commit (code):** `33d383d` — "Bump excelize security dependency" (pre-existing implementation work that informed the current security/CI state).

### What I did

- Created `RESEARCHCTL-011`, titled `CodeQL path-injection modeling and local-file boundary hardening`.
- Added the primary design document and this diary.
- Added the `codeql` and `security` docmgr vocabulary topics.
- Added four ticket tasks: map evidence, design a model pack, write the guide/diary, and validate/upload.
- Created and ran `scripts/01-capture-codeql-sources.sh`, which uses Defuddle to capture:
  - the `go/path-injection` query help;
  - the Go library-model customization guide;
  - CodeQL pack documentation;
  - the CodeQL models-as-data barrier announcement.
- Created and ran `scripts/02-capture-repository-evidence.sh`, which produced line-numbered evidence for the workflow, resolver, HTTP endpoints, loaders, tests, and dependency workflow.
- Wrote the intern guide with architecture diagrams, pseudocode, API sketches, decision records, a model-pack spike plan, and positive/negative validation criteria.

### Why

The visible CodeQL check remained failed after runtime hardening because the static analyzer does not automatically understand `filepath.EvalSymlinks`, `filepath.Rel`, and the repository's `isWithin` contract. Disabling the query would hide real future errors, whereas a narrow barrier model can preserve the query's value if it is proven against a deliberately unsafe negative-control fixture.

### What worked

- `defuddle parse` produced clean Markdown source captures under the ticket's `sources/` directory.
- Repository evidence demonstrated that all workbench file reads/writes resolve request paths through `resolveWorkspacePath` before filesystem operations.
- Existing tests already verify parent traversal, escaping symlink rejection, and the inline-source-kind allowlist.
- After Dependency Graph was enabled, Dependency Review became actionable and passed after the two dependency upgrades.

### What didn't work

- The initial `go generate ./...` command failed because the enclosing `go.work` declares Go 1.25 while this module and sibling modules require newer Go versions:

  ```text
  go: module ../go-go-goja listed in go.work file requires go >= 1.26.1, but go.work lists go 1.25; to update it:
  go work use
  ```

  Running the repository-standard command with `GOWORK=off` succeeded:

  ```bash
  GOWORK=off GOTOOLCHAIN=auto go generate ./...
  ```

- Explanatory `codeql[go/path-injection]` comments did not clear GitHub CodeQL findings. They document intent but are not a substitute for a model or alert triage.

### What I learned

- `go/path-injection` is a high-precision CWE-022-family query, so it should remain enabled.
- CodeQL 2.25.2+ supports declarative `barrierModel` and `barrierGuardModel` entries through models-as-data, but the feature is beta and must be validated against the exact Action bundle.
- A path resolver's *successful result* is the appropriate candidate for a barrier; generic local-file loaders are not, because modeling them safe would conceal a new HTTP-to-loader vulnerability.
- Dependency Review inspects newly introduced dependency graph entries, not just reachable vulnerabilities. This exposed both `golang.org/x/crypto@0.51.0` and `github.com/xuri/excelize/v2@2.10.0` after the graph was enabled.

### What was tricky to build

The central difficulty is distinguishing a true security proof from an assertion CodeQL is asked to trust. The resolver has several interdependent invariants: reject absolute and parent paths before joining; canonicalize the workspace; canonicalize an existing target or ancestor; ensure it remains within the workspace; then preserve only a verified relative suffix for a missing leaf. A barrier at the wrong layer—such as `ReadProject`—would erase the very findings the query is meant to catch.

I addressed this by proposing a narrow `workspacePath` constructor and `loadWorkspaceProject` adapter, then requiring a negative-control CodeQL fixture. The model is acceptable only if it removes the verified-resolver flow while still reporting a direct HTTP `os.ReadFile` fixture.

### What warrants a second pair of eyes

- Verify CodeQL model-pack support and tuple syntax using the exact CodeQL bundle installed by `github/codeql-action@v4`; the models-as-data API is beta.
- Review whether the resolver's `allowMissingLeaf` workflow leaves a relevant time-of-check/time-of-use race for a hostile local filesystem writer.
- Review every HTTP path-like input (`path`, `out`, `manifestPath`) to ensure it reaches the resolver before a filesystem consumer.
- Do not accept a model that marks `projectio.LoadProject` or `spec.ReadProject` as globally safe.

### What should be done in the future

- Implement and test the `workspacePath`/`loadWorkspaceProject` refactor and the narrow model-pack spike described in the design guide.
- Record the exact CodeQL version, model-pack load command, and negative-control result when the spike is run.
- If the workbench is ever exposed beyond loopback, revisit authentication and descriptor-relative filesystem operations.

### Code review instructions

- Start with `design-doc/01-intern-guide-codeql-path-injection-models-and-local-file-boundaries.md`, especially sections 4, 6, 7, and 9.
- Review the actual runtime boundary in `pkg/workbench/server/paths.go` and its consumers in `pkg/workbench/server/workbench.go`.
- Verify with:

  ```bash
  GOWORK=off GOTOOLCHAIN=auto go test ./pkg/workbench/server -count=1
  GOWORK=off GOTOOLCHAIN=auto /home/manuel/go/bin/gosec -exclude=G101,G304,G301,G306,G204 -exclude-dir=.history ./...
  GOWORK=off GOTOOLCHAIN=auto /home/manuel/go/bin/govulncheck ./...
  ```

- Run the two ticket scripts to reproduce external and repository evidence.

### Technical details

```text
Query: go/path-injection
Kind: path-problem
Security severity: 7.5
Relevant model predicate: barrierModel
Required barrier kind: path-injection
Candidate modeled output: resolveWorkspacePath(...).ReturnValue[0]
```

The raw external and local evidence is stored in `sources/01-...` through `sources/05-...`, so the guide can be independently reviewed without redoing web research.

## Step 2: Validate and deliver the guide bundle

I validated the ticket frontmatter and ran `docmgr doctor` after relating the implementation and evidence files to their focused documents. The clean validation result confirms that the ticket is internally navigable and vocabulary-complete before delivery.

I then performed the required reMarkable dry run and uploaded one PDF bundle containing the primary guide and diary. The upload command reported the exact destination, so the reader has a portable document with a depth-two table of contents rather than separate unstructured files.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Complete ticket validation and deliver the detailed CodeQL guide to reMarkable.

**Inferred user intent:** Make the researched implementation plan available as a durable, readable handoff for a new intern.

**Commit (code):** N/A — documentation delivery only.

### What I did

- Ran `docmgr validate frontmatter` for the guide and diary; both reported `Frontmatter OK`.
- Ran `docmgr doctor --ticket RESEARCHCTL-011 --stale-after 30`; it reported `All checks passed`.
- Ran the required dry run:

  ```bash
  remarquee upload bundle --dry-run ... --remote-dir /ai/2026/07/10/RESEARCHCTL-011 --toc-depth 2 --non-interactive
  ```

- Uploaded the guide and diary bundle successfully:

  ```text
  OK: uploaded RESEARCHCTL-011 CodeQL Path Boundary Guide.pdf -> /ai/2026/07/10/RESEARCHCTL-011
  ```

### Why

The ticket workflow requires validation before upload so that a reader does not receive a bundle with broken metadata, missing evidence, or undocumented local assumptions. A bundle upload keeps the technical guide and the chronology together.

### What worked

- The dry run identified both Markdown documents and the intended remote directory.
- The real upload completed without reauthentication or overwrite handling.
- The exact server response provides upload verification, so no redundant cloud listing was needed.

### What didn't work

- N/A.

### What I learned

- The current `remarquee upload bundle` workflow accepts the generated Markdown and produces a single ticket-scoped PDF successfully.
- The ticket's evidence-capture scripts and absolute relations make the guide self-contained enough for review and delivery.

### What was tricky to build

The main delivery constraint was preserving the difference between a design proposal and a completed CodeQL implementation. The uploaded guide clearly labels the model-pack work as a proposed, experimentally validated next phase; it does not imply that a barrier has already cleared the CodeQL findings.

### What warrants a second pair of eyes

- Confirm that the model-pack spike uses the negative-control test before it is merged.
- Confirm that the uploaded guide's proposed `workspacePath` API remains aligned with any subsequent implementation changes.

### What should be done in the future

- Run the proposed CodeQL model-pack spike and append its exact results, CodeQL version, and residual findings to this ticket.

### Code review instructions

- Read the guide's sections 6, 8, and 9 before implementing any CodeQL model.
- Re-run `docmgr doctor --ticket RESEARCHCTL-011 --stale-after 30` if ticket metadata changes.
- Use the bundle at `/ai/2026/07/10/RESEARCHCTL-011` for offline review.

### Technical details

```text
Bundle: RESEARCHCTL-011 CodeQL Path Boundary Guide.pdf
Remote directory: /ai/2026/07/10/RESEARCHCTL-011
Contents: primary intern guide + investigation diary
ToC depth: 2
```
