---
Title: "Codesign experiments under authoritative custody"
Slug: "codesign-experiments"
Short: "Compile codesign descriptors into Researchctl runs and plans without direct JavaScript execution."
Topics:
- researchctl
- codesign
- experiments
Commands:
- experiment run
- experiment run-plan
- analysis run
IsTopLevel: true
IsTemplate: false
ShowPerDefault: true
SectionType: Application
---

Codesign is a supported Researchctl domain, not a competing experiment lifecycle. JavaScript authors descriptors; Researchctl owns cases, replicates, attempts, resume, artifacts, and analysis.

## One run

```bash
researchctl experiment run descriptor.js --project project.js --database .researchctl/lab.sqlite
```

This convenience command loads one pure codesign specification and executes it through the same immutable laboratory interfaces used by other domains. It does not expose direct simulation results inside JavaScript.

## A matrix

Use a pure Researchctl experiment plan containing canonical codesign specifications and factor assignments. Execute through `experiment run-plan`; rerunning resumes terminal replicates.

## Analysis

Use `researchctl analysis run` for completeness, unit-aware statistics, comparisons, SVG charts, and Markdown publication. The deleted `codesign.compareMetric`, script loops, and YAML result helpers must not return.

## Troubleshooting

| Problem | Cause | Solution |
|---|---|---|
| old chapter script no longer exists | Direct-lifecycle experiment examples were removed | Re-author the scientific question as descriptor cases and a checked-in analysis. |
| `.run()` is undefined | Authoring is intentionally side-effect-free | Run via the CLI laboratory. |
| resumed run count is wrong | Script changed specification/factor identity | Explain the canonical plan and compare digests. |

## See Also

- `researchctl help codesign-js-user-guide`
- `researchctl help researchctl-experiment-plans`
- `researchctl help researchctl-experiment-analysis`
