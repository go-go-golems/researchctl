// ---- entity builders ----
// Each builder only accumulates fields -- it never checks anything against the
// rest of the graph. All cross-entity checking happens later, in validateProject().

class GoalBuilder {
  constructor(title) { this.fields = { kind: 'Goal', id: null, title, priority: null, status: null, asks: [] }; }
  id(v) { this.fields.id = v; return this; }
  priority(v) { this.fields.priority = v; return this; }
  status(v) { this.fields.status = v; return this; }
  asks(questionId) { this.fields.asks.push(questionId); return this; }
  build() { return this.fields; }
}

class QuestionBuilder {
  constructor(title) { this.fields = { kind: 'Question', id: null, title, status: null, hypotheses: [] }; }
  id(v) { this.fields.id = v; return this; }
  status(v) { this.fields.status = v; return this; }
  hypothesize(hypothesisId) { this.fields.hypotheses.push(hypothesisId); return this; }
  build() { return this.fields; }
}

class HypothesisBuilder {
  constructor(title) { this.fields = { kind: 'Hypothesis', id: null, title, status: null, confidence: null, testedBy: [] }; }
  id(v) { this.fields.id = v; return this; }
  status(v) { this.fields.status = v; return this; }
  confidence(v) { this.fields.confidence = v; return this; }
  testedBy(experimentId) { this.fields.testedBy.push(experimentId); return this; }
  build() { return this.fields; }
}

class ExperimentBuilder {
  constructor(title) {
    this.fields = {
      kind: 'Experiment', id: null, title, status: null, owner: null,
      tests: [], artifacts: [], metrics: [], success: null
    };
  }
  id(v) { this.fields.id = v; return this; }
  status(v) { this.fields.status = v; return this; }
  owner(v) { this.fields.owner = v; return this; }
  tests(hypothesisId) { this.fields.tests.push(hypothesisId); return this; }
  expectsArtifact(name, opts) { this.fields.artifacts.push({ name, required: !!(opts && opts.required) }); return this; }
  metric(name, opts) { this.fields.metrics.push({ name, required: !!(opts && opts.required) }); return this; }
  success(v) { this.fields.success = v; return this; }
  build() { return this.fields; }
}

class EvidenceBuilder {
  constructor(title) { this.fields = { kind: 'Evidence', id: null, title, fromExperiment: null, supports: [] }; }
  id(v) { this.fields.id = v; return this; }
  fromExperiment(experimentId) { this.fields.fromExperiment = experimentId; return this; }
  supports(hypothesisId) { this.fields.supports.push(hypothesisId); return this; }
  build() { return this.fields; }
}

class DecisionBuilder {
  constructor(title) { this.fields = { kind: 'Decision', id: null, title, status: null, basedOn: [], reversalCondition: null }; }
  id(v) { this.fields.id = v; return this; }
  status(v) { this.fields.status = v; return this; }
  basedOn(evidenceId) { this.fields.basedOn.push(evidenceId); return this; }
  reversalCondition(v) { this.fields.reversalCondition = v; return this; }
  build() { return this.fields; }
}

class ReportBuilder {
  constructor(title) { this.fields = { kind: 'Report', id: null, title, blocks: [] }; }
  id(v) { this.fields.id = v; return this; }
  block(type, config) { this.fields.blocks.push({ type, config: config || {} }); return this; }
  build() { return this.fields; }
}

// ---- project builder / root IR ----

class ProjectBuilder {
  constructor(name) {
    this.spec = {
      schemaVersion: 1,
      kind: 'ResearchProject',
      name: name,
      description: '',
      goals: [], questions: [], hypotheses: [], experiments: [],
      evidence: [], decisions: [], reports: []
    };
  }
  describe(text) { this.spec.description = text; return this; }
  goal(title, fn) { var b = new GoalBuilder(title); fn(b); this.spec.goals.push(b.build()); return this; }
  question(title, fn) { var b = new QuestionBuilder(title); fn(b); this.spec.questions.push(b.build()); return this; }
  hypothesis(title, fn) { var b = new HypothesisBuilder(title); fn(b); this.spec.hypotheses.push(b.build()); return this; }
  experiment(title, fn) { var b = new ExperimentBuilder(title); fn(b); this.spec.experiments.push(b.build()); return this; }
  evidence(title, fn) { var b = new EvidenceBuilder(title); fn(b); this.spec.evidence.push(b.build()); return this; }
  decision(title, fn) { var b = new DecisionBuilder(title); fn(b); this.spec.decisions.push(b.build()); return this; }
  report(title, fn) { var b = new ReportBuilder(title); fn(b); this.spec.reports.push(b.build()); return this; }
  toSpec() { return this.spec; }
}

// ---- sandbox CommonJS shim ----
// go-go-goja exposes `require("researchctl")` backed by a real native module.
// This in-browser stand-in does the same thing with plain JS, so the example
// scripts can be lifted verbatim into the real runtime later.

function require(name) {
  if (name === 'researchctl') {
    return { project: function (projectName) { return new ProjectBuilder(projectName); } };
  }
  throw new Error('Unknown module: "' + name + '". Only "researchctl" is available in this sandbox.');
}
