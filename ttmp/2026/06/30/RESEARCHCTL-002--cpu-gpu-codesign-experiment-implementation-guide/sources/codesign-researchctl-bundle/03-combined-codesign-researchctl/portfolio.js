// Runs once per project file. Doesn't care whether the project used `codesign`
// internally or not -- researchctl only ever sees the resulting spec.
function runPortfolio(buildProjectFns) {
  const rows = []
  const allSpecs = {}

  buildProjectFns.forEach(({ key, build }) => {
    const spec = build()
    allSpecs[key] = spec

    const v = validateProject(spec)
    const expIds = spec.experiments.map(e => e.id)
    const doneIds = expIds.filter(id => checkDone(spec, id).ok)

    rows.push({
      key: key,
      project: spec.name,
      entities: ["goals", "questions", "hypotheses", "experiments", "evidence", "decisions"]
        .reduce((a, k) => a + (spec[k] || []).length, 0),
      validate: v.ok ? "PASS" : "FAIL (" + v.issues.filter(i => i.severity === "error").length + ")",
      experimentsDone: doneIds.length + "/" + expIds.length
    })
  })

  return { rows: rows, specs: allSpecs }
}
