---
Title: Intern guide - CodeQL path-injection models and local-file boundaries
Ticket: RESEARCHCTL-011
Status: active
Topics:
    - researchctl
    - codeql
    - security
    - architecture
    - implementation-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: .github/workflows/codeql-analysis.yml
      Note: |-
        Current CodeQL Action integration to extend with a model pack.
        Current CodeQL Action integration point
    - Path: pkg/research/projectio/load.go
      Note: |-
        Local project loader used by CLI and workbench paths.
        General local project-loading API deliberately distinct from HTTP boundary
    - Path: pkg/research/spec/types.go
      Note: |-
        YAML/JSON file reader and os.Open sink.
        Underlying YAML JSON os.Open local-file reader
    - Path: pkg/workbench/server/paths.go
      Note: |-
        Runtime workspace containment boundary that CodeQL does not currently recognize.
        Canonical workspace containment boundary and proposed barrier target
    - Path: pkg/workbench/server/server_test.go
      Note: |-
        Existing traversal, symlink, and inline source-kind regressions.
        Traversal symlink and inline source regression coverage
    - Path: pkg/workbench/server/workbench.go
      Note: |-
        HTTP handlers and inline-project path construction that consume untrusted request values.
        HTTP request path consumers and inline source allowlist
ExternalSources:
    - https://codeql.github.com/codeql-query-help/go/go-path-injection/
    - https://codeql.github.com/docs/codeql-language-guides/customizing-library-models-for-go/
    - https://docs.github.com/en/code-security/tutorials/customize-code-scanning/create-and-work-with-codeql-packs
    - https://github.blog/changelog/2026-04-21-codeql-now-supports-sanitizers-and-validators-in-models-as-data/
Summary: Intern-facing analysis and implementation plan for preserving path-injection coverage while teaching CodeQL about researchctl's verified workspace boundary.
LastUpdated: 2026-07-10T20:15:28.650506104-04:00
WhatFor: Eliminate CodeQL path-injection false positives without globally disabling CWE-022 detection.
WhenToUse: When adding filesystem-backed HTTP endpoints, changing project-loading APIs, or introducing CodeQL models.
---


# Intern guide — CodeQL path-injection models and local-file boundaries

## 1. Executive summary

`researchctl` has a useful security property that CodeQL currently cannot prove: every **HTTP-supplied workspace path** is normalized, checked for traversal, resolved through existing symlinks, and proven to remain below the configured workspace before it reaches a filesystem operation. The path-injection query (`go/path-injection`, CWE-022 family) correctly reports a path-flow problem when it sees request-derived text at a file sink, but it does not infer the meaning of this repository-specific proof.

The wrong response is to exclude `go/path-injection` from CodeQL. That hides future genuine mistakes in the workbench. The right response is to preserve the runtime boundary, make the boundary explicit in the Go API, and add a narrow CodeQL model-pack barrier only after proving that it applies to the wrapper function. Local CLI/library APIs remain intentionally capable of opening caller-selected files; they must be documented and kept distinct from the HTTP boundary rather than presented as sandboxed operations.

This guide explains the system, the threat model, the current evidence, a proposed API split, a model-pack design, verification steps, and a staged implementation plan suitable for a new intern.

## 2. Scope and non-goals

### In scope

- The four `go/path-injection` findings raised on PR #1.
- Workbench request paths, inline source kinds, symlink handling, and local project-file loading.
- A repeatable CodeQL model-pack experiment and CI integration.
- Runtime and static-analysis regression tests.

### Out of scope

- Making trusted local CLI use sandboxed. `researchctl validate /any/local/path.yaml` is intentionally a local-user operation.
- Solving arbitrary hostile-process time-of-check/time-of-use races with platform-specific `openat`/`O_NOFOLLOW` primitives. The current boundary protects normal workbench deployment and rejects pre-existing escaping symlinks; a hardened descriptor-relative filesystem API is a separate design.
- Suppressing the query globally, excluding security-relevant source files from scanning, or marking all path construction as safe.

## 3. Vocabulary and threat model

A **source** is data an attacker controls, such as JSON decoded from a workbench request. A **sink** is an operation with security impact, including `os.ReadFile`, `os.WriteFile`, `os.Open`, and directory creation. A **path-injection flow** is a source that reaches a sink without a recognized proof that it is constrained.

The workbench is a local HTTP server, but "local" is not a security exemption. A browser page, local malware, a forwarded port, or a future remote deployment can supply request bodies. Treat every `path`, `out`, and `manifestPath` request field as untrusted. The configured workspace is the capability boundary: the workbench may read or create only paths below it.

```text
                 untrusted JSON / query string
                              |
                              v
                POST /api/workbench/... handler
                              |
                              v
      resolveWorkspacePath(workspace, requested, mode)
       | reject absolute / .. / escaping symlink
       | canonicalize existing ancestor
       v
            verified workspace-relative path
                              |
                              v
 os.ReadFile / os.WriteFile / projectio.LoadProject / artifact reader
```

The CodeQL query documentation captured in `sources/01-go-path-injection-query.md` distinguishes a single filename allowlist from a multi-component path proof. `researchctl` needs multi-component paths, so the relevant rule is: resolve relative to a known root and prove the result is still under that root.

## 4. Current system, file by file

### 4.1 CodeQL workflow

`.github/workflows/codeql-analysis.yml:1-28` runs `github/codeql-action/init@v4` for Go and then `analyze@v4`. It has no configuration file, model pack, custom query, or build step. Therefore it uses CodeQL's standard models only. The Action's `Analyze` job can succeed while GitHub's separate CodeQL status remains failed because open high-severity findings exist.

### 4.2 Runtime workspace boundary

`pkg/workbench/server/paths.go:10-80` implements `resolveWorkspacePath`.

1. It rejects empty and absolute paths (`:11-16`).
2. It normalizes slash-separated input with `filepath.Clean` (`:17`).
3. It rejects `.` and parent traversal (`:18-23`).
4. It canonicalizes the configured workspace with `filepath.Abs` and `filepath.EvalSymlinks` (`:25-32`).
5. It finds and canonicalizes the target, or its nearest existing ancestor for an allowed missing leaf (`:34-42`).
6. It compares target and workspace with `filepath.Rel` through `isWithin` (`:43-58`, `:75-80`).

The important invariant is not merely that the lexical string starts with the workspace. The final existing target/ancestor must resolve to a canonical path inside the canonical workspace. This prevents `workspace/link -> /outside` from converting `link/secret.txt` into an out-of-workspace read.

### 4.3 HTTP consumers

`pkg/workbench/server/workbench.go:98-110` registers filesystem and project endpoints. The read handler resolves `req.Path` before `os.ReadFile` (`:113-130`); the write handler resolves with `allowMissingLeaf=true` before making parent directories or writing (`:133-153`). `loadProjectFromRequest` resolves request `Path` before passing it to the local project loader (`:403-415`).

Inline project loading is a different path-construction case. `inlineProjectExtension` allowlists `.js`, `.json`, and `.yaml` (`:442-452`), then `loadInlineProject` joins one of those fixed suffixes to a server-created temporary directory (`:418-439`). The source kind must never again become an arbitrary extension.

### 4.4 Local file APIs

`pkg/research/projectio/load.go:17-29` accepts a path from its direct caller and dispatches YAML/JSON to `spec.ReadProject` or JavaScript to `LoadProjectJS`. `pkg/research/spec/types.go:285-300` opens the YAML/JSON file. These functions are intentionally general local APIs: CLI commands use them with a path supplied by the person running the process.

This distinction matters. A general local API should not claim to enforce a workspace. The network-facing handler must establish the workspace guarantee *before* calling it. Static analysis needs this distinction represented by code structure and, when necessary, a precise model; comments alone are not a CodeQL sanitizer.

### 4.5 Existing safety tests

`pkg/workbench/server/server_test.go:95-190` already verifies normal workspace read/write, `../` rejection, a symlink that points outside the workspace, valid inline JavaScript, and rejection of traversal-like `sourceKind`. These are the runtime proof tests. They should remain independent of CodeQL configuration so a static-analysis change cannot mask a regression.

## 5. Findings and gap analysis

| Finding location | Runtime assessment | Static-analysis gap | Required action |
| --- | --- | --- | --- |
| `projectio/load.go` local loader dispatch | Expected for a caller-selected local path | Query treats public/local parameter as attacker-controlled | Keep clearly local; do not model it safe for HTTP callers |
| `spec/types.go` `os.Open` | Expected local file read | Same local API flow | Keep generic reader separate from workspace wrapper |
| `server/paths.go` return path | Canonical workspace containment is checked | CodeQL cannot infer repository-specific `EvalSymlinks` + `Rel` proof | Extract named verifier and model only its successful output |
| `server/workbench.go` inline temp path | Suffix is a fixed allowlist value and directory is server-created | Query does not reason from a switch allowlist through concatenation | Extract fixed-name helper or add narrow modeled barrier after test |

The previous source comments using `codeql[go/path-injection]` are explanatory only. The current GitHub code-scanning run still reports the flows. Do not treat comments as a durable suppression mechanism.

## 6. Proposed architecture

### 6.1 Make the security boundary a first-class type

Replace a bare `(string, error)` resolver return with an unexported `workspacePath`. The type should only be constructible inside the resolver package. This improves human review: a filesystem endpoint must visibly consume a verified value, while a CLI path remains an ordinary `string`.

```go
// pkg/workbench/server/workspacepath.go
package server

type workspacePath struct { absolute string }

func (p workspacePath) String() string { return p.absolute }

func resolveWorkspacePath(workspace, requested string, mode pathMode) (workspacePath, error) {
    // Preserve the existing absolute/traversal/symlink/containment checks.
    // Return workspacePath{absolute: verifiedCanonicalPath} only on success.
}
```

`workspacePath` is an API aid, not a security primitive by itself. The constructor is the security primitive. Keep it package-private so arbitrary strings cannot be wrapped elsewhere.

### 6.2 Keep two explicit load paths

```text
CLI command ---------------------------------> projectio.LoadProject(ctx, localPath string)
                                                  ^ trusted local operator chooses any readable file

HTTP request -> resolveWorkspacePath ----------> loadWorkspaceProject(ctx, workspacePath)
                                                  -> projectio.LoadProject(ctx, path.String())
```

Add a small workbench-owned adapter rather than adding workspace semantics to `projectio.LoadProject`:

```go
func loadWorkspaceProject(ctx context.Context, path workspacePath) (*spec.ResearchProjectSpec, error) {
    return projectio.LoadProject(ctx, path.String())
}
```

This makes review and testing boundaries obvious. It also provides one function for CodeQL modeling rather than asking the model to understand every downstream filesystem API.

### 6.3 Use a narrow model pack, not a query exclusion

CodeQL 2.25.2 and later supports models-as-data barriers. A barrier marks a function output sanitized for a particular query kind. The Go customization guide defines the row shape as:

```yaml
# package, receiver type, include subtypes, function, signature, extension,
# output access path, query kind, provenance
["package/path", "", false, "Function", "", "", "ReturnValue", "path-injection", "manual"]
```

The intern should create an experiment pack under `.github/codeql/researchctl-models/`:

```text
.github/codeql/researchctl-models/
├── qlpack.yml
└── workspace-path.model.yml
```

Illustrative contents:

```yaml
# qlpack.yml — verify exact metadata against the CodeQL version installed by v4.
name: researchctl/codeql-models
version: 0.0.1
library: true
extensionTargets:
  codeql/go-all: "*"
dataExtensions:
  - workspace-path.model.yml
```

```yaml
# workspace-path.model.yml — do not merge before the negative test passes.
extensions:
  - addsTo:
      pack: codeql/go-all
      extensible: barrierModel
    data:
      - [
          "github.com/go-go-golems/researchctl/pkg/workbench/server",
          "", false, "resolveWorkspacePath", "", "", "ReturnValue[0]",
          "path-injection", "manual"
        ]
```

The exact package name, return-value index convention, and support for modeling source-package functions must be validated against the CodeQL bundle used by `github/codeql-action@v4`. Do not assume a model pack can safely model internal code until the experiment proves both expected behavior and retained detection.

Wire the model only if the experiment is sound:

```yaml
# .github/workflows/codeql-analysis.yml
- uses: github/codeql-action/init@v4
  with:
    languages: go
    model-packs: ./.github/codeql/researchctl-models
```

If the Action does not accept a local model pack, use a repository-local CodeQL query pack that imports the Go security library and adds the barrier. Keep it in source control, pin the CodeQL pack version, and document the action input that loads it. Do not replace the standard security suite.

## 7. Decision records

### Decision: Preserve `go/path-injection` coverage

- **Context:** Four findings include real HTTP filesystem paths and intentional local file APIs.
- **Options considered:** Exclude the query globally; ignore the findings; model the verified workspace output; redesign every loader as a workspace-only API.
- **Decision:** Keep the query enabled and model only a tested successful workspace resolver/adaptor.
- **Rationale:** A global exclusion hides future CWE-022 regressions. A narrow model gives CodeQL a fact already enforced at runtime.
- **Consequences:** The model becomes security-sensitive code and needs negative tests plus CodeQL-version maintenance.
- **Status:** proposed.

### Decision: Separate local and HTTP loading APIs

- **Context:** A CLI is allowed to open a local caller-selected project, while a workbench request is not.
- **Options considered:** Add workspace state to all project I/O; keep implicit call-site discipline; create a workbench adapter over the generic loader.
- **Decision:** Use a `workspacePath` value and `loadWorkspaceProject` adapter in the server package.
- **Rationale:** It makes the capability boundary visible without breaking the useful CLI/library API.
- **Consequences:** Server code changes slightly; code review gains an easily searchable boundary type.
- **Status:** proposed.

### Decision: Treat inline source kind as an allowlist

- **Context:** Concatenating an untrusted extension with a temporary path is unsafe by default.
- **Options considered:** Sanitize arbitrary extensions; permit a fixed format set; generate extension-free temporary files.
- **Decision:** Retain the existing fixed JS/JSON/YAML allowlist.
- **Rationale:** The API supports exactly three loader formats; arbitrary extensions add no capability.
- **Consequences:** Unknown `sourceKind` returns HTTP 400 and requires explicit implementation for new formats.
- **Status:** accepted.

## 8. Implementation plan

### Phase 0 — Baseline and fixtures

1. Record current CodeQL findings and their dataflow locations.
2. Add a deliberately unsafe test fixture *outside production code* for local CodeQL experimentation: an HTTP path passed directly to `os.ReadFile`.
3. Confirm the baseline reports that fixture. This is the negative-control test.

### Phase 1 — Refactor the runtime boundary

1. Introduce `workspacePath` and `pathMode` in `pkg/workbench/server`.
2. Move the current checks from `resolveWorkspacePath` without changing their order.
3. Add `loadWorkspaceProject` and use it from every workbench project endpoint.
4. Remove explanatory inline pseudo-suppression comments after the model experiment replaces them.

Pseudocode:

```text
resolve(workspace, input, mode):
  reject blank, absolute, '.', '..', '../...'
  root = canonical(workspace)
  candidate = join(root, clean(input))
  check = candidate or nearest-existing-ancestor(candidate)
  real = canonical(check)
  reject unless real is within root
  if missing-leaf mode:
      suffix = relative(check, candidate)
      reject absolute or parent suffix
      return WorkspacePath(join(real, suffix))
  return WorkspacePath(real)
```

### Phase 2 — Build the model-pack spike

1. Create the model-pack directory and minimal `qlpack.yml`.
2. Add one `barrierModel` row for the new resolver/adaptor output and `path-injection` kind.
3. Configure a branch-only workflow run to load the pack.
4. Inspect CodeQL logs for model-pack parsing and pack-resolution errors.

**Acceptance criteria:** existing workbench alerts clear only where the resolver succeeds; the intentionally unsafe negative fixture remains reported.

### Phase 3 — Correct local API findings deliberately

1. Determine whether CodeQL reports `projectio.LoadProject` solely because it is public/local.
2. If it does, do not model every `ReadProject` call as a barrier; that would make an HTTP caller unsafe.
3. Either keep the finding documented and triage it as a local API, or create a narrowly scoped custom query configuration that recognizes only `loadWorkspaceProject` as the approved network-to-loader transition.

### Phase 4 — Lock behavior with tests and documentation

- Run Go unit tests, gosec, govulncheck, and the exact pinned golangci-lint version.
- Verify CodeQL with and without the model pack during the spike.
- Document the model's query kind, package/function target, CodeQL version, and negative-control result in this ticket.

## 9. Test and validation strategy

### Runtime tests

| Case | Expected result |
| --- | --- |
| `notes/example.txt` | Read/write succeeds below workspace |
| `../outside.txt` | HTTP 400 before file access |
| absolute path | HTTP 400 before file access |
| `outside/secret.txt` where `outside` symlinks out | HTTP 400 |
| internal workspace symlink | succeeds only if canonical target remains inside |
| unknown `sourceKind` | HTTP 400; no temporary file write |
| write into missing nested directory | succeeds only under canonical existing ancestor |

### Static-analysis tests

```text
baseline standard suite
  -> unsafe negative fixture: reported
  -> existing verified resolver: currently reported

suite + candidate model pack
  -> unsafe negative fixture: still reported
  -> verified resolver result: not reported
  -> direct HTTP os.ReadFile: still reported
  -> unknown sourceKind path: still reported if allowlist is removed in test branch
```

A model pack that clears all of these is unsafe. A model pack that fails to clear the verified resolver has not solved the false positive. Both outcomes are valuable evidence; do not merge either blindly.

## 10. Risks, alternatives, and open questions

### Risks

- **Over-broad barrier:** Modeling `projectio.LoadProject` or `spec.ReadProject` as safe would hide a future handler that sends request data straight to it.
- **Version drift:** models-as-data is documented as beta. `github/codeql-action@v4` can update its bundled CodeQL version.
- **TOCTOU:** Canonicalization protects against existing escaping symlinks, but an attacker with filesystem write access could alter a path after validation. Descriptor-relative operations would be required for stronger hostile-local-process guarantees.
- **Model-pack loading:** GitHub Actions may require a published or differently addressed pack. Validate in a disposable branch before changing required checks.

### Alternatives considered

1. **Exclude `go/path-injection`: rejected.** It hides all future Go path-injection findings.
2. **Ignore `pkg/workbench/server`: rejected.** The workbench is precisely where request-to-filesystem flows need coverage.
3. **Use only comments to suppress alerts: rejected.** Current runs still produce the findings; comments are documentation, not proof.
4. **Convert all project I/O to an `fs.FS`: deferred.** It can strengthen API design but does not automatically solve symlink races or CodeQL modeling and is larger than this remediation.

### Open questions

1. Does CodeQL v4's installed bundle accept a repository-local model pack through `model-packs`?
2. Can a models-as-data barrier target a function in the repository's own Go module, or is a custom query pack required?
3. What exact `ReturnValue` access path is required for `(string, error)` on this CodeQL release?
4. Is the workbench ever bound beyond loopback? If yes, define authentication and a stronger filesystem race model before calling it multi-user.

## 11. References

### Repository evidence

- `.github/workflows/codeql-analysis.yml:1-28`
- `pkg/workbench/server/paths.go:10-80`
- `pkg/workbench/server/workbench.go:98-153, 403-452`
- `pkg/research/projectio/load.go:17-80`
- `pkg/research/spec/types.go:285-300`
- `pkg/workbench/server/server_test.go:95-190`
- Captured evidence: `sources/05-repository-evidence.txt`

### External references, captured with Defuddle

- `sources/01-go-path-injection-query.md` — CodeQL query ID, CWE tags, and multi-component containment guidance.
- `sources/02-customizing-go-library-models.md` — Go data-extension syntax and `barrierModel`/`barrierGuardModel` API.
- `sources/03-codeql-packs.md` — query/model pack lifecycle and integration context.
- `sources/04-models-as-data-barriers.md` — April 2026 announcement for declarative barriers, available from CodeQL 2.25.2.
