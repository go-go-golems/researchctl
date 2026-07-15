---
Title: "Research project YAML reference"
Slug: "researchctl-project-yaml"
Short: "Reference for the YAML graph schema used by researchctl."
Topics:
- researchctl
- yaml
- schema
Commands:
- validate
- apply
Flags: []
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

A YAML project file is the canonical serialized form of the research graph. Every project starts with `schemaVersion: 2`, `kind: ResearchProject`, a stable authored `id` matching `PRJ-...`, and a non-empty `name`. Entity arrays then describe graph nodes and references by stable IDs.

The core arrays are `goals`, `questions`, `hypotheses`, `workPackages`, `experiments`, `sources`, `evidence`, `decisions`, `reports`, `reviewRules`, and `views`. IDs are globally unique across all arrays, so a report can include any entity by ID and validation can catch ambiguous references.

```yaml
schemaVersion: 2
kind: ResearchProject
id: PRJ-EXAMPLE-SPRINT
name: Example research sprint
hypotheses:
  - id: H-001
    claim: Simulation is enough to rank the first backend choices.
    status: open
    priority: P1
    confidence: unknown
experiments:
  - id: EXP-001
    title: Run the first simulation
    status: planned
    priority: P1
    hypotheses: [H-001]
    successCriteria:
      - The output identifies one next decision.
```

Use `researchctl validate` before applying or rendering. Validation rejects missing references, duplicate IDs, invalid enum values, and cyclic work-package dependencies.

## Troubleshooting

| Problem | Cause | Solution |
| --- | --- | --- |
| `unsupported_schema_version` | The file does not use the current schema version. | Set `schemaVersion: 2` and add a stable project `id` for this implementation. |
| `missing_reference` | An ID is referenced but no entity defines it. | Add the missing entity or correct the reference. |
| `duplicate_id` | Two entities share one ID. | Rename one entity and update references. |

## See Also

- `researchctl-getting-started`
- `researchctl-validation-rules`
