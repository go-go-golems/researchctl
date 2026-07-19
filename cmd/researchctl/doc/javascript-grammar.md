---
Title: "JavaScript grammar API"
Slug: "researchctl-javascript-grammar"
Short: "Use require(\"researchctl\") to build trusted project graphs."
Topics:
- researchctl
- javascript
- go-go-goja
Commands:
- validate
- apply
Flags: []
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

JavaScript project files are trusted local programs executed by go-go-goja. They can `require("researchctl")`, call the fluent builder API, and export either a project builder or a plain project spec. The loader intentionally exposes only the `researchctl` native module to project files.

```javascript
const { project } = require("researchctl");

module.exports = project("PRJ-EXAMPLE-JS", "Example JS project")
  .goal("Choose a backend", g => g.id("GOAL-001").status("active").priority("P1"))
  .hypothesis("Simulation gives enough signal", h => h.id("H-001").status("open").priority("P1").confidence("unknown"))
  .experiment("Run simulation", e => e.id("EXP-001").status("planned").priority("P1").tests("H-001"));
```

Use JavaScript when a project needs reusable templates or generated entities. Use YAML when the graph should remain a hand-edited data file.

## Trusted input boundary

JavaScript project files are code. Do not run untrusted project files. `researchctl` restricts native module exposure for these project files, but the correct security model is still: only execute scripts from repositories and collaborators you trust.

## Troubleshooting

| Problem | Cause | Solution |
| --- | --- | --- |
| `.ts` is rejected | TypeScript transpilation is not implemented in this phase. | Use `.js` or `.cjs`, or transpile before calling researchctl. |
| The exported object is not accepted | The file did not export a spec or builder with `toSpec()`. | Export `project(...)` or `project(...).toSpec()`. |

## See Also

- `researchctl-js-user-guide`
- `researchctl-js-api-reference`
- `researchctl-project-yaml`
- `researchctl-getting-started`
