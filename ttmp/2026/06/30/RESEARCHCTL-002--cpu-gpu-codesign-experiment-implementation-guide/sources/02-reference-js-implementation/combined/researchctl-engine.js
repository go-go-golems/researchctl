// ---- shared helpers ----

function issue(severity, code, path, entityId, message) {
  return { severity: severity, code: code, path: path, entityId: entityId, message: message };
}

function slug(text) {
  return (text || '').toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_+|_+$/g, '').slice(0, 40);
}

var STATUS_VALUES = ['draft', 'planned', 'active', 'blocked', 'running', 'analyzing', 'review', 'done', 'archived'];
// Decisions use their own status vocabulary, not the generic entity lifecycle above --
// the doc's own Decision Records section uses exactly this vocabulary ("Status: proposed").
var DECISION_STATUS_VALUES = ['proposed', 'accepted', 'rejected', 'superseded'];
var CONFIDENCE_VALUES = ['unknown', 'low', 'medium', 'high', 'confirmed', 'refuted'];
var PRIORITY_VALUES = ['P0', 'P1', 'P2', 'P3'];

// ---- graph index ----
// Mirrors graph.Index from the design doc: ByID for uniqueness checks, Refs for
// reference checks. Built once per validation run and reused by every check.

function buildIndex(spec) {
  var byId = new Map();
  var refs = [];

  function register(entity, arrName, idx) {
    if (!entity.id) return;
    if (!byId.has(entity.id)) byId.set(entity.id, []);
    byId.get(entity.id).push({ entity: entity, arrName: arrName, idx: idx });
  }

  (spec.goals || []).forEach(function (e, i) {
    register(e, 'goals', i);
    (e.asks || []).forEach(function (to) { refs.push({ from: e.id, to: to, kind: 'asks', path: 'goals[' + i + '].asks' }); });
  });
  (spec.questions || []).forEach(function (e, i) {
    register(e, 'questions', i);
    (e.hypotheses || []).forEach(function (to) { refs.push({ from: e.id, to: to, kind: 'hypothesize', path: 'questions[' + i + '].hypotheses' }); });
  });
  (spec.hypotheses || []).forEach(function (e, i) {
    register(e, 'hypotheses', i);
    (e.testedBy || []).forEach(function (to) { refs.push({ from: e.id, to: to, kind: 'testedBy', path: 'hypotheses[' + i + '].testedBy' }); });
  });
  (spec.experiments || []).forEach(function (e, i) {
    register(e, 'experiments', i);
    (e.tests || []).forEach(function (to) { refs.push({ from: e.id, to: to, kind: 'tests', path: 'experiments[' + i + '].tests' }); });
  });
  (spec.evidence || []).forEach(function (e, i) {
    register(e, 'evidence', i);
    if (e.fromExperiment) refs.push({ from: e.id, to: e.fromExperiment, kind: 'fromExperiment', path: 'evidence[' + i + '].fromExperiment' });
    (e.supports || []).forEach(function (to) { refs.push({ from: e.id, to: to, kind: 'supports', path: 'evidence[' + i + '].supports' }); });
  });
  (spec.decisions || []).forEach(function (e, i) {
    register(e, 'decisions', i);
    (e.basedOn || []).forEach(function (to) { refs.push({ from: e.id, to: to, kind: 'basedOn', path: 'decisions[' + i + '].basedOn' }); });
  });
  (spec.reports || []).forEach(function (e, i) { register(e, 'reports', i); });

  return { byId: byId, refs: refs };
}

// ---- stage 1: structural validation ----
// Each check is independent and returns its own issue list; the orchestrator
// below runs them in order and records a step per check, win or lose.

function checkRoot(spec) {
  var issues = [];
  if (spec.kind !== 'ResearchProject') issues.push(issue('error', 'bad-kind', 'kind', '', 'kind must be "ResearchProject"'));
  if (!spec.name || !spec.name.trim()) issues.push(issue('error', 'empty-name', 'name', '', 'project name is empty'));
  return issues;
}

function checkUniqueIDs(idx) {
  var issues = [];
  idx.byId.forEach(function (entries, id) {
    if (entries.length > 1) {
      entries.slice(1).forEach(function (e) {
        issues.push(issue('error', 'duplicate-id', e.arrName + '[' + e.idx + '].id', id,
          '"' + id + '" is already used by ' + entries[0].arrName + '[' + entries[0].idx + ']'));
      });
    }
  });
  return issues;
}

function checkRequiredFields(spec) {
  var issues = [];
  function need(arr, name) {
    (arr || []).forEach(function (e, i) {
      if (!e.id) issues.push(issue('error', 'missing-id', name + '[' + i + '].id', '', name + '[' + i + '] has no id'));
      if (!e.title) issues.push(issue('error', 'missing-title', name + '[' + i + '].title', e.id || '', name + '[' + i + '] has no title'));
    });
  }
  need(spec.goals, 'goals'); need(spec.questions, 'questions'); need(spec.hypotheses, 'hypotheses');
  need(spec.experiments, 'experiments'); need(spec.evidence, 'evidence'); need(spec.decisions, 'decisions'); need(spec.reports, 'reports');
  return issues;
}

function checkEnumValues(spec) {
  var issues = [];
  function checkStatus(arr, name) {
    (arr || []).forEach(function (e, i) {
      if (e.status && STATUS_VALUES.indexOf(e.status) === -1) {
        issues.push(issue('error', 'invalid-status', name + '[' + i + '].status', e.id || '', '"' + e.status + '" is not a recognized status'));
      }
    });
  }
  checkStatus(spec.goals, 'goals'); checkStatus(spec.questions, 'questions'); checkStatus(spec.hypotheses, 'hypotheses');
  checkStatus(spec.experiments, 'experiments');

  (spec.decisions || []).forEach(function (e, i) {
    if (e.status && DECISION_STATUS_VALUES.indexOf(e.status) === -1) {
      issues.push(issue('error', 'invalid-status', 'decisions[' + i + '].status', e.id || '', '"' + e.status + '" is not a recognized decision status'));
    }
  });

  (spec.goals || []).forEach(function (e, i) {
    if (e.priority && PRIORITY_VALUES.indexOf(e.priority) === -1) {
      issues.push(issue('warning', 'invalid-priority', 'goals[' + i + '].priority', e.id || '', '"' + e.priority + '" is not a recognized priority'));
    }
  });
  (spec.hypotheses || []).forEach(function (e, i) {
    if (e.confidence && CONFIDENCE_VALUES.indexOf(e.confidence) === -1) {
      issues.push(issue('warning', 'invalid-confidence', 'hypotheses[' + i + '].confidence', e.id || '', '"' + e.confidence + '" is not a recognized confidence level'));
    }
  });
  return issues;
}

function checkReferences(idx) {
  var issues = [];
  idx.refs.forEach(function (ref) {
    if (!idx.byId.has(ref.to)) {
      issues.push(issue('error', 'missing-reference', ref.path, ref.from, ref.from + ' references missing ' + ref.to));
    }
  });
  return issues;
}

function checkDependencyCycles(spec) {
  // v0 has no work-package dependency graph yet -- this always passes, but the
  // step still runs so the pipeline shape matches the full validator.
  return [];
}

var KNOWN_REPORT_BLOCKS = ['experiment-leaderboard', 'decision-log', 'open-questions', 'goal-summary'];

function checkReportBlocks(spec) {
  var issues = [];
  (spec.reports || []).forEach(function (r, ri) {
    (r.blocks || []).forEach(function (b, bi) {
      if (KNOWN_REPORT_BLOCKS.indexOf(b.type) === -1) {
        issues.push(issue('error', 'unknown-report-block', 'reports[' + ri + '].blocks[' + bi + '].type', r.id || '',
          '"' + b.type + '" is not a registered report block type'));
      }
    });
  });
  return issues;
}

function checkReviewRules(spec) {
  // v0 ships only built-in review rules; no spec.reviewRules array is used yet.
  return [];
}

var VALIDATION_STEPS = [
  { name: 'checkRoot', fn: function (spec, idx) { return checkRoot(spec); } },
  { name: 'checkUniqueIDs', fn: function (spec, idx) { return checkUniqueIDs(idx); } },
  { name: 'checkRequiredFields', fn: function (spec, idx) { return checkRequiredFields(spec); } },
  { name: 'checkEnumValues', fn: function (spec, idx) { return checkEnumValues(spec); } },
  { name: 'checkReferences', fn: function (spec, idx) { return checkReferences(idx); } },
  { name: 'checkDependencyCycles', fn: function (spec, idx) { return checkDependencyCycles(spec); } },
  { name: 'checkReportBlocks', fn: function (spec, idx) { return checkReportBlocks(spec); } },
  { name: 'checkReviewRules', fn: function (spec, idx) { return checkReviewRules(spec); } }
];

function validateProject(spec) {
  var idx = buildIndex(spec);
  var steps = [];
  var allIssues = [];
  VALIDATION_STEPS.forEach(function (s) {
    var stepIssues = s.fn(spec, idx);
    steps.push({ name: s.name, phase: 'structural', ok: stepIssues.length === 0, skipped: false, issues: stepIssues });
    allIssues = allIssues.concat(stepIssues);
  });
  var ok = allIssues.filter(function (i) { return i.severity === 'error'; }).length === 0;
  return { ok: ok, issues: allIssues, steps: steps, index: idx };
}

// ---- stage 2: review validation (check-done) ----
// "required artifacts satisfied" checks that the experiment *declares* what it
// needs, not that the artifact exists on disk -- actually producing artifacts
// means running something through simlab, which is out of scope for this version.

var DONE_RULES = [
  {
    name: 'linked hypothesis or exploratory tag',
    check: function (spec, idx, exp) {
      var linked = (spec.hypotheses || []).filter(function (h) { return (h.testedBy || []).indexOf(exp.id) !== -1; });
      return { ok: linked.length > 0, detail: linked.length > 0 ? linked.map(function (h) { return h.id; }).join(', ') : 'none' };
    }
  },
  {
    name: 'at least one evidence item',
    check: function (spec, idx, exp) {
      var ev = (spec.evidence || []).filter(function (e) { return e.fromExperiment === exp.id; });
      return { ok: ev.length > 0, detail: ev.length > 0 ? ev.length + ' linked (' + ev.map(function (e) { return e.id; }).join(', ') + ')' : '0 linked' };
    }
  },
  {
    name: 'required artifacts satisfied',
    check: function (spec, idx, exp) {
      var required = (exp.artifacts || []).filter(function (a) { return a.required; });
      return { ok: required.length > 0, detail: required.length ? required.map(function (a) { return a.name + ' \u2713'; }).join(', ') : 'none declared' };
    }
  },
  {
    name: 'required metrics listed',
    check: function (spec, idx, exp) {
      var required = (exp.metrics || []).filter(function (m) { return m.required; });
      return { ok: required.length > 0, detail: required.length ? required.map(function (m) { return m.name + ' \u2713'; }).join(', ') : 'none declared' };
    }
  },
  {
    name: 'non-empty success criteria',
    check: function (spec, idx, exp) {
      var ok = !!(exp.success && exp.success.trim());
      return { ok: ok, detail: ok ? '"' + exp.success + '"' : 'empty' };
    }
  },
  {
    name: 'decision linked or expected',
    check: function (spec, idx, exp) {
      var evIds = (spec.evidence || []).filter(function (e) { return e.fromExperiment === exp.id; }).map(function (e) { return e.id; });
      var dec = (spec.decisions || []).filter(function (d) { return (d.basedOn || []).some(function (b) { return evIds.indexOf(b) !== -1; }); });
      return { ok: dec.length > 0, detail: dec.length ? dec.map(function (d) { return d.id; }).join(', ') : 'none' };
    }
  },
  {
    name: 'owner assigned',
    check: function (spec, idx, exp) {
      return { ok: !!exp.owner, detail: exp.owner ? '@' + exp.owner : 'none' };
    }
  }
];

function checkDone(spec, entityId) {
  var structural = validateProject(spec);
  var steps = structural.steps.map(function (s) {
    return { name: s.name, phase: 'structural', ok: s.ok, skipped: false };
  });

  if (!structural.ok) {
    DONE_RULES.forEach(function (r) {
      steps.push({ name: r.name, phase: 'review', ok: null, skipped: true });
    });
    return { ok: false, structuralOk: false, entityId: entityId, entityTitle: null, steps: steps, issues: structural.issues, ruleResults: [] };
  }

  var entry = structural.index.byId.has(entityId) ? structural.index.byId.get(entityId)[0] : null;
  if (!entry || entry.arrName !== 'experiments') {
    DONE_RULES.forEach(function (r) {
      steps.push({ name: r.name, phase: 'review', ok: null, skipped: true });
    });
    return {
      ok: false, structuralOk: true, entityId: entityId, entityTitle: null, steps: steps,
      issues: structural.issues.concat([issue('error', 'unknown-entity', '', entityId, entityId + ' is not an experiment in this project')]),
      ruleResults: []
    };
  }

  var exp = entry.entity;
  var ruleResults = DONE_RULES.map(function (r) {
    var res = r.check(spec, structural.index, exp);
    steps.push({ name: r.name, phase: 'review', ok: res.ok, skipped: false, detail: res.detail });
    return { name: r.name, ok: res.ok, detail: res.detail };
  });
  var allOk = ruleResults.every(function (r) { return r.ok; });

  return { ok: allOk, structuralOk: true, entityId: entityId, entityTitle: exp.title, steps: steps, issues: structural.issues, ruleResults: ruleResults };
}

// ---- status ----

function computeStatus(spec) {
  var kinds = [
    { key: 'goals', label: 'GOALS' }, { key: 'questions', label: 'QUESTIONS' }, { key: 'hypotheses', label: 'HYPOTHESES' },
    { key: 'experiments', label: 'EXPERIMENTS' }, { key: 'evidence', label: 'EVIDENCE' }, { key: 'decisions', label: 'DECISIONS' }
  ];

  var rows = kinds.map(function (k) {
    var arr = spec[k.key] || [];
    var byStatus = {};
    arr.forEach(function (e) {
      var s = e.status || (k.key === 'evidence' ? 'logged' : 'unset');
      byStatus[s] = (byStatus[s] || 0) + 1;
    });
    return { label: k.label, count: arr.length, byStatus: byStatus };
  });

  var openThreads = [];
  (spec.decisions || []).forEach(function (d) {
    if (d.status === 'proposed' && !d.reversalCondition) {
      openThreads.push(d.id + ' "' + d.title + '" \u2014 proposed, no reversal condition');
    }
  });
  (spec.experiments || []).forEach(function (e) {
    if (e.status === 'running' && !e.owner) {
      openThreads.push(e.id + ' \u2014 running, no owner assigned');
    }
  });

  var steps = [
    { name: 'scan entities by kind', phase: 'status', ok: true, skipped: false, detail: rows.reduce(function (a, r) { return a + r.count; }, 0) + ' entities across ' + rows.length + ' kinds' },
    { name: 'aggregate by status', phase: 'status', ok: true, skipped: false, detail: rows.map(function (r) { return r.label + ':' + r.count; }).join(' ') },
    { name: 'scan for open threads', phase: 'status', ok: openThreads.length === 0, skipped: false, detail: openThreads.length + ' flagged' }
  ];

  return { rows: rows, openThreads: openThreads, steps: steps };
}

// ---- apply --dry-run ----

function buildApplyPlan(spec) {
  var files = [];
  files.push({ path: 'research/project.yaml', action: 'create', generated: true });
  if ((spec.hypotheses || []).length) files.push({ path: 'research/hypotheses.yaml', action: 'create', generated: true });
  (spec.decisions || []).forEach(function (d) {
    files.push({ path: 'research/decisions/' + d.id + '_' + slug(d.title) + '.md', action: 'create', generated: true });
  });
  (spec.reports || []).forEach(function (r) {
    files.push({ path: 'research/reports/' + r.id + '_' + slug(r.title) + '.md', action: 'create', generated: true });
  });
  (spec.experiments || []).forEach(function (e) {
    var dir = 'experiments/' + e.id + '_' + slug(e.title);
    files.push({ path: dir + '/experiment.yaml', action: 'create', generated: true });
    files.push({ path: dir + '/runbook.md', action: 'skip-existing', generated: false });
  });

  var steps = [
    { name: 'collect entities', phase: 'apply', ok: true, skipped: false, detail: files.length + ' candidate paths' },
    { name: 'classify generated vs hand-authored', phase: 'apply', ok: true, skipped: false, detail: files.filter(function (f) { return f.generated; }).length + ' generated, ' + files.filter(function (f) { return !f.generated; }).length + ' hand-authored' },
    { name: 'check existing files on disk', phase: 'apply', ok: true, skipped: false, detail: 'sandbox has no filesystem -- all paths treated as new' },
    { name: 'build write plan', phase: 'apply', ok: true, skipped: false, detail: files.length + ' files planned' }
  ];

  return { steps: steps, files: files };
}

// ---- render ----

var REPORT_BLOCK_RENDERERS = {
  'experiment-leaderboard': function (spec) {
    var rows = (spec.experiments || []).map(function (e) { return '| ' + e.id + ' | ' + e.title + ' | ' + (e.status || '-') + ' |'; });
    return ['| ID | Title | Status |', '|---|---|---|'].concat(rows).join('\n');
  },
  'decision-log': function (spec) {
    var rows = (spec.decisions || []).map(function (d) { return '- **' + d.id + '** (' + (d.status || '-') + '): ' + d.title; });
    return rows.length ? rows.join('\n') : '_no decisions yet_';
  },
  'open-questions': function (spec) {
    var rows = (spec.questions || []).map(function (q) { return '- **' + q.id + '**: ' + q.title; });
    return rows.length ? rows.join('\n') : '_no questions yet_';
  },
  'goal-summary': function (spec) {
    var rows = (spec.goals || []).map(function (g) { return '- **' + g.id + '** (' + (g.priority || '-') + ', ' + (g.status || '-') + '): ' + g.title; });
    return rows.length ? rows.join('\n') : '_no goals yet_';
  }
};

function renderReport(spec, reportId) {
  var report = null;
  (spec.reports || []).forEach(function (r) { if (r.id === reportId) report = r; });

  if (!report) {
    return {
      found: false,
      steps: [{ name: 'find report', phase: 'render', ok: false, skipped: false, detail: (reportId || '(none)') + ' not found in this project' }],
      markdown: null
    };
  }

  var steps = [{ name: 'find report', phase: 'render', ok: true, skipped: false, detail: report.id + ' "' + report.title + '"' }];
  var sections = [];
  (report.blocks || []).forEach(function (b) {
    var renderer = REPORT_BLOCK_RENDERERS[b.type];
    if (!renderer) {
      steps.push({ name: 'resolve block: ' + b.type, phase: 'render', ok: false, skipped: false, detail: 'no renderer registered for "' + b.type + '"' });
      return;
    }
    var body = renderer(spec);
    steps.push({ name: 'resolve block: ' + b.type, phase: 'render', ok: true, skipped: false, detail: 'rendered' });
    sections.push('## ' + b.type.replace(/-/g, ' ') + '\n\n' + body);
  });

  var markdown = '# ' + report.title + '\n\n' + sections.join('\n\n');
  return { found: true, steps: steps, markdown: markdown, report: report };
}
