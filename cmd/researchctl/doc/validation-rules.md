---
Title: "Validation and completion rules"
Slug: "researchctl-validation-rules"
Short: "Understand structural validation and check-done completion gates."
Topics:
- researchctl
- validation
- review-rules
Commands:
- validate
- check-done
Flags:
- project
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

`researchctl validate` checks the graph structure. It ensures the project has the right root fields, required entity fields, valid enum values, unique IDs, valid references, and acyclic work-package dependencies. Unknown review rule types are warnings rather than hard errors so future plugins can declare rule types before the executable plugin runtime exists.

`researchctl check-done <entity-id> --project <file>` runs review rules for one entity after structural validation succeeds. Built-in rules currently cover done experiments, accepted decisions, and resolved hypotheses.

- `done-experiment` requires a done experiment, linked hypotheses, and success criteria.
- `accepted-decision` requires an accepted decision with a conclusion and evidence.
- `resolved-hypothesis` requires a supported or rejected hypothesis with evidence and non-unknown confidence.

Completion failures are actionable rows in JSON/YAML output and cause a non-zero exit status.

## Troubleshooting

| Problem | Cause | Solution |
| --- | --- | --- |
| `check-done` fails before rule output | Structural validation failed first. | Run `researchctl validate` and fix schema/reference issues. |
| Unknown rule types only warn in validation | Plugin runtime is deferred. | Register in-process rules in tests/examples now; executable plugins arrive later. |
| A completed entity fails a built-in rule | The graph lacks the evidence needed to audit completion. | Add linked hypotheses, evidence, conclusions, or confidence as requested by the hint. |

## See Also

- `researchctl-getting-started`
- `researchctl-javascript-grammar`
