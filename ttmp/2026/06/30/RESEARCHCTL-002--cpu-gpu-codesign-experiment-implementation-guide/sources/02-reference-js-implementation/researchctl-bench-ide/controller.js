(function () {
  'use strict';

  function $(sel, root) { return (root || document).querySelector(sel); }
  function el(tag, cls) { var e = document.createElement(tag); if (cls) e.className = cls; return e; }
  function srcText(id) { var node = document.getElementById(id); return node ? node.textContent.trim() : ''; }

  var GRAMMAR_SRC = srcText('src-grammar');
  var ENGINE_SRC = srcText('src-engine');

  // Load the engine once, exactly like a host page would load a compiled core --
  // this is the ONLY place engine.js's functions get invoked, never inside the
  // sandboxed project-script execution. Mirrors the doc's "Go owns correctness,
  // JS owns authoring ergonomics" split.
  var engine = (new Function(ENGINE_SRC + '\nreturn { buildIndex: buildIndex, validateProject: validateProject, checkDone: checkDone, computeStatus: computeStatus, buildApplyPlan: buildApplyPlan, renderReport: renderReport };'))();

  var PROJECT_PRESETS = {
    fullchain: { label: 'Full chain (with report)', id: 'src-project-fullchain' },
    broken: { label: 'Broken project (validation demo)', id: 'src-project-broken' },
    checkdoneBefore: { label: 'Check-done — before', id: 'src-project-checkdone-before' },
    checkdoneAfter: { label: 'Check-done — after', id: 'src-project-checkdone-after' }
  };

  var ENTITY_COLOR = {
    Goal: 'var(--c-goal)', Question: 'var(--c-question)', Hypothesis: 'var(--c-hypothesis)',
    Experiment: 'var(--c-experiment)', Evidence: 'var(--c-evidence)', Decision: 'var(--c-decision)', Report: 'var(--c-report)'
  };
  var CHART_COLOR = {
    GOALS: '#E3B34F', QUESTIONS: '#4F9FE3', HYPOTHESES: '#C792E6',
    EXPERIMENTS: '#4FE3A1', EVIDENCE: '#4FD7E3', DECISIONS: '#E3914F'
  };

  function formatNum(n) {
    if (typeof n !== 'number' || !isFinite(n)) return String(n);
    if (Math.abs(n) >= 1000) return n.toLocaleString(undefined, { maximumFractionDigits: 2 });
    return Number.isInteger(n) ? String(n) : n.toFixed(2);
  }

  // ---------- editors ----------
  function makeFallbackEditor(textarea) {
    textarea.style.display = 'block';
    textarea.addEventListener('keydown', function (e) {
      if (e.key === 'Tab') {
        e.preventDefault();
        var s = textarea.selectionStart, en = textarea.selectionEnd;
        textarea.value = textarea.value.slice(0, s) + '  ' + textarea.value.slice(en);
        textarea.selectionStart = textarea.selectionEnd = s + 2;
      }
    });
    return { getValue: function () { return textarea.value; }, setValue: function (v) { textarea.value = v; }, refresh: function () {} };
  }

  function makeEditor(textareaId, readOnly) {
    var textarea = document.getElementById(textareaId);
    if (!window.CodeMirror) return makeFallbackEditor(textarea);
    try {
      return CodeMirror.fromTextArea(textarea, {
        mode: 'javascript', lineNumbers: true, matchBrackets: true, autoCloseBrackets: true,
        styleActiveLine: true, tabSize: 2, indentUnit: 2, readOnly: !!readOnly
      });
    } catch (err) {
      return makeFallbackEditor(textarea);
    }
  }

  // ---------- state ----------
  var LEFT_TABS = ['grammar', 'engine', 'project'];
  var VIZ_TABS = ['graph', 'validate', 'checkdone', 'status', 'apply', 'render'];
  var activeLeftTab = 'project';
  var activeVizTab = 'graph';
  var currentSpec = null;
  var chartInstances = {};
  var chartCounter = 0;

  var editors = { grammar: null, engine: null, project: null };
  var selectedPreset = 'fullchain';

  // ---------- console ----------
  function appendLog(entry) {
    var body = $('#console-body');
    var line = el('div', 'log-line log-' + entry.level);
    var prefix = entry.level === 'error' ? '✗ ' : entry.level === 'warn' ? '! ' : '› ';
    line.textContent = prefix + entry.text;
    body.appendChild(line);
    body.scrollTop = body.scrollHeight;
  }
  function clearConsole() { $('#console-body').innerHTML = ''; }
  function fmtArgs(args) {
    return Array.prototype.map.call(args, function (a) {
      if (typeof a === 'string') return a;
      try { return JSON.stringify(a); } catch (e) { return String(a); }
    }).join(' ');
  }
  function makeSandboxConsole(logs) {
    return {
      log: function () { logs.push({ level: 'log', text: fmtArgs(arguments) }); },
      warn: function () { logs.push({ level: 'warn', text: fmtArgs(arguments) }); },
      error: function () { logs.push({ level: 'error', text: fmtArgs(arguments) }); },
      info: function () { logs.push({ level: 'log', text: fmtArgs(arguments) }); }
    };
  }
  function setStatus(s) {
    var pill = $('#status-pill');
    pill.className = 'status-pill status-' + s;
    pill.textContent = s === 'running' ? 'RUNNING' : s === 'ok' ? 'OK' : s === 'error' ? 'ERROR' : 'IDLE';
  }

  // ---------- shared: steps trace ----------
  function renderSteps(steps) {
    var wrap = el('div', 'steps');
    steps.forEach(function (s, i) {
      var row = el('div', 'step-row' + (s.skipped ? ' skipped' : ''));
      row.style.animationDelay = (i * 35) + 'ms';
      var icon = el('span', 'step-icon ' + (s.skipped ? 'skip' : s.ok ? 'ok' : 'fail'));
      icon.textContent = s.skipped ? '—' : s.ok ? '✓' : '✗';
      var name = el('span', 'step-name'); name.textContent = s.name;
      var phase = el('span', 'step-phase'); phase.textContent = s.phase;
      var detail = el('span', 'step-detail');
      detail.textContent = s.skipped ? 'skipped (structural validation failed first)' : (s.detail || (s.ok ? 'ok' : (s.issues && s.issues.length ? s.issues.length + ' issue(s)' : '')));
      row.appendChild(icon); row.appendChild(name); row.appendChild(phase); row.appendChild(detail);
      wrap.appendChild(row);
    });
    return wrap;
  }

  function stepsCard(title, meta, steps) {
    var card = el('div', 'card');
    var head = el('div', 'card-head');
    var t = el('span', 'card-title'); t.textContent = title;
    head.appendChild(t);
    if (meta) { var m = el('span', 'card-meta'); m.textContent = meta; head.appendChild(m); }
    card.appendChild(head);
    card.appendChild(renderSteps(steps));
    return card;
  }

  function buildTable(rows, columns, cellClassFn) {
    var table = el('table', 'data-table');
    var thead = el('thead'); var trh = el('tr');
    columns.forEach(function (c) { var th = el('th'); th.textContent = c; trh.appendChild(th); });
    thead.appendChild(trh); table.appendChild(thead);
    var tbody = el('tbody');
    rows.forEach(function (r) {
      var tr = el('tr');
      columns.forEach(function (c) {
        var td = el('td');
        var v = r[c];
        td.textContent = v === undefined ? '' : String(v);
        if (cellClassFn) { var cls = cellClassFn(c, v, r); if (cls) td.className = cls; }
        tr.appendChild(td);
      });
      tbody.appendChild(tr);
    });
    table.appendChild(tbody);
    return table;
  }

  function clearScreen(id) { var s = document.getElementById('vscreen-' + id); s.innerHTML = ''; return s; }
  function emptyState(container, msg) { var e = el('div', 'empty-state'); e.textContent = msg; container.appendChild(e); }

  // ---------- GRAPH ----------
  var LANE_ORDER = [
    { key: 'goals', kind: 'Goal', label: 'GOALS' },
    { key: 'questions', kind: 'Question', label: 'QUESTIONS' },
    { key: 'hypotheses', kind: 'Hypothesis', label: 'HYPOTHESES' },
    { key: 'experiments', kind: 'Experiment', label: 'EXPERIMENTS' },
    { key: 'evidence', kind: 'Evidence', label: 'EVIDENCE' },
    { key: 'decisions', kind: 'Decision', label: 'DECISIONS' },
    { key: 'reports', kind: 'Report', label: 'REPORTS' }
  ];

  function dedupRefs(refs) {
    var seen = new Map();
    var out = [];
    refs.forEach(function (r) {
      if (!r.from || !r.to) return;
      var key = [r.from, r.to].sort().join('::');
      if (seen.has(key)) {
        var existing = seen.get(key);
        if (existing.kinds.indexOf(r.kind) === -1) existing.kinds.push(r.kind);
        return;
      }
      var rec = { a: r.from, b: r.to, kinds: [r.kind] };
      seen.set(key, rec);
      out.push(rec);
    });
    return out;
  }

  function renderGraphTab(spec) {
    var screen = clearScreen('graph');
    var idx = engine.buildIndex(spec);
    var totalEntities = LANE_ORDER.reduce(function (a, l) { return a + (spec[l.key] || []).length; }, 0);

    screen.appendChild(stepsCard('GRAPH', spec.name, [
      { name: 'parse spec', phase: 'graph', ok: true, detail: totalEntities + ' entities' },
      { name: 'build reference index', phase: 'graph', ok: true, detail: idx.refs.length + ' edges' },
      { name: 'lay out lanes', phase: 'graph', ok: true, detail: LANE_ORDER.filter(function (l) { return (spec[l.key] || []).length > 0; }).length + ' lanes' }
    ]));

    var card = el('div', 'card');
    var head = el('div', 'card-head');
    var t = el('span', 'card-title'); t.textContent = 'PROJECT GRAPH';
    var m = el('span', 'card-meta'); m.textContent = spec.name;
    head.appendChild(t); head.appendChild(m);
    card.appendChild(head);

    var canvas = el('div', 'graph-canvas');
    var lanesPresent = LANE_ORDER.filter(function (l) { return (spec[l.key] || []).length > 0; });

    if (!lanesPresent.length) {
      var note = el('div', 'empty-note'); note.style.color = 'var(--text-dim)'; note.style.fontFamily = 'var(--mono)'; note.style.fontSize = '12px';
      note.textContent = '(no entities in this project yet)';
      card.appendChild(note);
      screen.appendChild(card);
      return;
    }

    lanesPresent.forEach(function (lane) {
      var row = el('div', 'graph-lane');
      var label = el('div', 'graph-lane-label');
      var swatch = el('span', 'lane-swatch'); swatch.style.background = ENTITY_COLOR[lane.kind];
      label.appendChild(swatch);
      var labelText = document.createTextNode(lane.label);
      label.appendChild(labelText);
      row.appendChild(label);

      var nodes = el('div', 'graph-nodes');
      (spec[lane.key] || []).forEach(function (entity) {
        var node = el('div', 'graph-node');
        node.id = 'gnode-' + entity.id;
        node.style.borderLeftColor = ENTITY_COLOR[lane.kind];
        var idEl = el('div', 'gn-id'); idEl.textContent = entity.id || '(no id)';
        var titleEl = el('div', 'gn-title'); titleEl.textContent = entity.title || '';
        var badges = el('div', 'gn-badges');
        if (entity.status) { var b1 = el('span', 'gn-badge'); b1.textContent = entity.status; badges.appendChild(b1); }
        if (entity.priority) { var b2 = el('span', 'gn-badge'); b2.textContent = entity.priority; badges.appendChild(b2); }
        if (entity.confidence) { var b3 = el('span', 'gn-badge'); b3.textContent = entity.confidence; badges.appendChild(b3); }
        if (entity.owner) { var b4 = el('span', 'gn-badge'); b4.textContent = '@' + entity.owner; badges.appendChild(b4); }
        node.appendChild(idEl); node.appendChild(titleEl); node.appendChild(badges);
        nodes.appendChild(node);
      });
      row.appendChild(nodes);
      canvas.appendChild(row);
    });

    var svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.setAttribute('class', 'graph-edges');
    canvas.appendChild(svg);
    card.appendChild(canvas);
    screen.appendChild(card);

    var edges = dedupRefs(idx.refs);
    requestAnimationFrame(function () {
      var containerRect = canvas.getBoundingClientRect();
      svg.setAttribute('width', containerRect.width);
      svg.setAttribute('height', containerRect.height);
      edges.forEach(function (edge) {
        var fromEl = document.getElementById('gnode-' + edge.a);
        var toEl = document.getElementById('gnode-' + edge.b);
        if (!fromEl || !toEl) return;
        var fr = fromEl.getBoundingClientRect();
        var tr = toEl.getBoundingClientRect();
        var x1 = fr.left + fr.width / 2 - containerRect.left;
        var y1 = fr.bottom - containerRect.top;
        var x2 = tr.left + tr.width / 2 - containerRect.left;
        var y2 = tr.top - containerRect.top;
        if (y2 < y1) { var sy1 = fr.top - containerRect.top; var sy2 = tr.bottom - containerRect.top; y1 = sy1; y2 = sy2; }
        var midY = (y1 + y2) / 2;
        var path = document.createElementNS('http://www.w3.org/2000/svg', 'path');
        path.setAttribute('d', 'M ' + x1 + ' ' + y1 + ' C ' + x1 + ' ' + midY + ', ' + x2 + ' ' + midY + ', ' + x2 + ' ' + y2);
        svg.appendChild(path);
        var label = document.createElementNS('http://www.w3.org/2000/svg', 'text');
        label.setAttribute('x', (x1 + x2) / 2 + 4);
        label.setAttribute('y', midY - 3);
        label.textContent = edge.kinds.join('/');
        svg.appendChild(label);
      });
    });
  }

  // ---------- VALIDATE ----------
  function renderValidateTab(spec) {
    var screen = clearScreen('validate');
    var result = engine.validateProject(spec);
    screen.appendChild(stepsCard('VALIDATE', result.ok ? 'PASS' : 'FAIL', result.steps));

    var card = el('div', 'card');
    var head = el('div', 'card-head');
    var t = el('span', 'card-title'); t.textContent = 'ISSUES';
    var errCount = result.issues.filter(function (i) { return i.severity === 'error'; }).length;
    var warnCount = result.issues.filter(function (i) { return i.severity === 'warning'; }).length;
    var m = el('span', 'card-meta'); m.textContent = errCount + ' errors · ' + warnCount + ' warnings';
    head.appendChild(t); head.appendChild(m);
    card.appendChild(head);

    if (!result.issues.length) {
      var ok = el('div'); ok.style.fontFamily = 'var(--mono)'; ok.style.color = 'var(--accent)'; ok.style.fontSize = '13px';
      ok.textContent = '✓ no structural issues found';
      card.appendChild(ok);
    } else {
      card.appendChild(buildTable(
        result.issues.map(function (i) { return { severity: i.severity, code: i.code, path: i.path, entityId: i.entityId, message: i.message }; }),
        ['severity', 'code', 'path', 'entityId', 'message'],
        function (c, v) { return c === 'severity' ? 'sev-' + v : ''; }
      ));
    }
    screen.appendChild(card);
  }

  // ---------- CHECK-DONE ----------
  function populateCheckDoneTarget(spec) {
    var select = $('#checkdone-target');
    select.innerHTML = '';
    (spec.experiments || []).forEach(function (e) {
      var opt = document.createElement('option');
      opt.value = e.id; opt.textContent = e.id + ' — ' + e.title;
      select.appendChild(opt);
    });
  }

  function renderCheckDoneTab(spec) {
    var screen = clearScreen('checkdone');
    if (!(spec.experiments || []).length) {
      emptyState(screen, 'This project defines no experiments yet — check-done only applies to experiments.');
      return;
    }
    var targetId = $('#checkdone-target').value || spec.experiments[0].id;
    var result = engine.checkDone(spec, targetId);

    var card = el('div', 'card');
    var head = el('div', 'card-head');
    var t = el('span', 'card-title'); t.textContent = 'CHECK-DONE  ' + targetId;
    var badge = el('span', 'gate-badge ' + (result.ok ? 'done' : 'notdone'));
    badge.textContent = result.ok ? '✓ DONE' : '✗ NOT DONE';
    head.appendChild(t); head.appendChild(badge);
    card.appendChild(head);
    if (result.entityTitle) {
      var sub = el('div'); sub.style.fontFamily = 'var(--mono)'; sub.style.fontSize = '11px'; sub.style.color = 'var(--text-dim)'; sub.style.marginBottom = '10px';
      sub.textContent = result.entityTitle;
      card.appendChild(sub);
    }
    screen.appendChild(card);

    screen.appendChild(stepsCard('PIPELINE', null, result.steps));

    if (result.ruleResults.length) {
      var rcard = el('div', 'card');
      var rhead = el('div', 'card-head');
      var rt = el('span', 'card-title'); rt.textContent = 'DONE RULES';
      rhead.appendChild(rt);
      rcard.appendChild(rhead);
      result.ruleResults.forEach(function (r) {
        var row = el('div', 'rule-row');
        var icon = el('span', 'rule-icon ' + (r.ok ? 'ok' : 'fail')); icon.textContent = r.ok ? '✓' : '✗';
        var name = el('span', 'rule-name'); name.textContent = r.name;
        var detail = el('span', 'rule-detail'); detail.textContent = r.detail;
        row.appendChild(icon); row.appendChild(name); row.appendChild(detail);
        rcard.appendChild(row);
      });
      screen.appendChild(rcard);
    } else if (!result.structuralOk) {
      var note = el('div', 'card');
      var noteBody = el('div'); noteBody.style.fontFamily = 'var(--mono)'; noteBody.style.fontSize = '12px'; noteBody.style.color = 'var(--text-muted)';
      noteBody.textContent = 'Structural validation failed first -- check-done never reaches the review rules. See the Validate tab for the underlying issues.';
      note.appendChild(noteBody);
      screen.appendChild(note);
    }
  }

  // ---------- STATUS ----------
  function renderStatusTab(spec) {
    var screen = clearScreen('status');
    var result = engine.computeStatus(spec);
    screen.appendChild(stepsCard('STATUS', spec.name, result.steps));

    var card = el('div', 'card');
    var head = el('div', 'card-head');
    var t = el('span', 'card-title'); t.textContent = 'ENTITY COUNTS';
    head.appendChild(t);
    card.appendChild(head);

    result.rows.forEach(function (r) {
      var row = el('div', 'status-row');
      var label = el('span', 'status-label'); label.textContent = r.label;
      var count = el('span', 'status-count'); count.textContent = r.count;
      var breakdown = el('span', 'status-breakdown');
      breakdown.textContent = Object.keys(r.byStatus).map(function (k) { return k + ':' + r.byStatus[k]; }).join('  ');
      row.appendChild(label); row.appendChild(count); row.appendChild(breakdown);
      card.appendChild(row);
    });

    if (window.Chart) {
      var wrap = el('div', 'chart-canvas-wrap');
      wrap.style.marginTop = '12px';
      var canvas = document.createElement('canvas'); canvas.id = 'schart-' + (chartCounter++);
      wrap.appendChild(canvas);
      card.appendChild(wrap);
      requestAnimationFrame(function () {
        try {
          new Chart(canvas.getContext('2d'), {
            type: 'bar',
            data: {
              labels: result.rows.map(function (r) { return r.label; }),
              datasets: [{ data: result.rows.map(function (r) { return r.count; }), backgroundColor: result.rows.map(function (r) { return CHART_COLOR[r.label] || '#7C8696'; }), borderRadius: 3, borderSkipped: false }]
            },
            options: {
              indexAxis: 'y', responsive: true, maintainAspectRatio: false, plugins: { legend: { display: false } },
              scales: {
                x: { ticks: { color: '#7C8696', font: { family: 'IBM Plex Mono', size: 10 } }, grid: { color: '#1C232E' }, beginAtZero: true },
                y: { ticks: { color: '#7C8696', font: { family: 'IBM Plex Mono', size: 10 } }, grid: { display: false } }
              }
            }
          });
        } catch (e) { /* best effort */ }
      });
    }
    screen.appendChild(card);

    var tcard = el('div', 'card');
    var thead = el('div', 'card-head');
    var tt = el('span', 'card-title'); tt.textContent = 'OPEN THREADS';
    var tm = el('span', 'card-meta'); tm.textContent = result.openThreads.length;
    thead.appendChild(tt); thead.appendChild(tm);
    tcard.appendChild(thead);
    if (!result.openThreads.length) {
      var ok = el('div'); ok.style.fontFamily = 'var(--mono)'; ok.style.fontSize = '12px'; ok.style.color = 'var(--text-dim)';
      ok.textContent = '(none)';
      tcard.appendChild(ok);
    } else {
      result.openThreads.forEach(function (th) {
        var row = el('div', 'thread-row'); row.textContent = '· ' + th;
        tcard.appendChild(row);
      });
    }
    screen.appendChild(tcard);
  }

  // ---------- APPLY ----------
  function renderApplyTab(spec) {
    var screen = clearScreen('apply');
    var plan = engine.buildApplyPlan(spec);
    screen.appendChild(stepsCard('APPLY --DRY-RUN', plan.files.length + ' files', plan.steps));

    var card = el('div', 'card');
    var head = el('div', 'card-head');
    var t = el('span', 'card-title'); t.textContent = 'FILE PLAN';
    head.appendChild(t);
    card.appendChild(head);
    card.appendChild(buildTable(
      plan.files.map(function (f) { return { path: f.path, action: f.action, generated: f.generated ? 'yes' : 'no' }; }),
      ['path', 'action', 'generated'],
      function (c, v) { return c === 'action' ? 'action-' + v : ''; }
    ));
    screen.appendChild(card);
  }

  // ---------- RENDER ----------
  function populateRenderTarget(spec) {
    var select = $('#render-target');
    select.innerHTML = '';
    (spec.reports || []).forEach(function (r) {
      var opt = document.createElement('option');
      opt.value = r.id; opt.textContent = r.id + ' — ' + r.title;
      select.appendChild(opt);
    });
  }

  function renderMiniMarkdown(md) {
    var lines = md.split('\n');
    var html = [];
    var i = 0;
    function esc(s) { return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;'); }
    function inline(s) { return esc(s).replace(/\*\*(.+?)\*\*/g, '<strong>$1<\/strong>'); }
    while (i < lines.length) {
      var line = lines[i];
      if (/^#\s+/.test(line)) { html.push('<h1>' + inline(line.replace(/^#\s+/, '')) + '<\/h1>'); i++; continue; }
      if (/^##\s+/.test(line)) { html.push('<h2>' + inline(line.replace(/^##\s+/, '')) + '<\/h2>'); i++; continue; }
      if (/^\|/.test(line)) {
        var rows = [];
        while (i < lines.length && /^\|/.test(lines[i])) { rows.push(lines[i]); i++; }
        var headerCells = rows[0].split('|').slice(1, -1).map(function (c) { return c.trim(); });
        var bodyRows = rows.slice(2).map(function (r) { return r.split('|').slice(1, -1).map(function (c) { return c.trim(); }); });
        var tbl = '<table class="md-table"><thead><tr>' + headerCells.map(function (c) { return '<th>' + inline(c) + '<\/th>'; }).join('') + '<\/tr><\/thead><tbody>';
        bodyRows.forEach(function (r) { tbl += '<tr>' + r.map(function (c) { return '<td>' + inline(c) + '<\/td>'; }).join('') + '<\/tr>'; });
        tbl += '<\/tbody><\/table>';
        html.push(tbl);
        continue;
      }
      if (/^-\s+/.test(line)) {
        var items = [];
        while (i < lines.length && /^-\s+/.test(lines[i])) { items.push(lines[i].replace(/^-\s+/, '')); i++; }
        html.push('<ul>' + items.map(function (it) { return '<li>' + inline(it) + '<\/li>'; }).join('') + '<\/ul>');
        continue;
      }
      if (line.trim() === '') { i++; continue; }
      if (/^_.*_$/.test(line.trim())) { html.push('<p class="md-italic">' + inline(line.trim().replace(/^_|_$/g, '')) + '<\/p>'); i++; continue; }
      html.push('<p>' + inline(line) + '<\/p>');
      i++;
    }
    return html.join('\n');
  }

  function renderRenderTab(spec) {
    var screen = clearScreen('render');
    if (!(spec.reports || []).length) {
      emptyState(screen, 'No reports defined in this project -- render only applies to reports.');
      return;
    }
    var targetId = $('#render-target').value || spec.reports[0].id;
    var result = engine.renderReport(spec, targetId);
    screen.appendChild(stepsCard('RENDER  ' + targetId, result.found ? 'OK' : 'NOT FOUND', result.steps));

    if (result.found) {
      var card = el('div', 'card');
      var head = el('div', 'card-head');
      var t = el('span', 'card-title'); t.textContent = 'REPORT PREVIEW';
      head.appendChild(t);
      card.appendChild(head);
      var preview = el('div', 'md-preview');
      preview.innerHTML = renderMiniMarkdown(result.markdown);
      card.appendChild(preview);
      screen.appendChild(card);
    }
  }

  // ---------- run pipeline ----------
  function computeAllViews(spec) {
    currentSpec = spec;
    populateCheckDoneTarget(spec);
    populateRenderTarget(spec);
    renderGraphTab(spec);
    renderValidateTab(spec);
    renderCheckDoneTab(spec);
    renderStatusTab(spec);
    renderApplyTab(spec);
    renderRenderTab(spec);
  }

  function showAllError(msg) {
    VIZ_TABS.forEach(function (t) {
      var screen = clearScreen(t);
      emptyState(screen, msg);
    });
  }

  function runProject() {
    clearConsole();
    setStatus('running');
    var logs = [];
    var sandboxConsole = makeSandboxConsole(logs);
    var moduleObj = { exports: {} };

    var tail = '\n\nvar __exported = module.exports;\nvar __spec;\n' +
      'if (__exported && typeof __exported.toSpec === "function") {\n' +
      '  console.log("module.exports was a ProjectBuilder -- calling toSpec() automatically.");\n' +
      '  __spec = __exported.toSpec();\n' +
      '} else if (__exported && __exported.kind === "ResearchProject") {\n' +
      '  __spec = __exported;\n' +
      '} else {\n' +
      '  throw new Error("module.exports must produce a ProjectBuilder or a ResearchProjectSpec.");\n' +
      '}\nreturn __spec;\n';

    var source = GRAMMAR_SRC + '\n\nvar module = { exports: {} };\n' + editors.project.getValue() + tail;

    var spec = null;
    try {
      var fn = new Function('console', source);
      spec = fn(sandboxConsole);
      setStatus('ok');
    } catch (err) {
      logs.push({ level: 'error', text: (err && err.stack) || String(err) });
      setStatus('error');
      flushLogs(logs);
      showAllError('Project script failed -- see the console for details.');
      return;
    }

    flushLogs(logs);
    appendLog({ level: 'log', text: 'Built "' + spec.name + '" — ' + LANE_ORDER.reduce(function (a, l) { return a + (spec[l.key] || []).length; }, 0) + ' entities. Computing all six views.' });
    computeAllViews(spec);
  }

  function flushLogs(logs) { logs.forEach(appendLog); }

  // ---------- tabs + presets wiring ----------
  function selectLeftTab(tab) {
    activeLeftTab = tab;
    LEFT_TABS.forEach(function (t) {
      document.getElementById('tabbtn-' + t).classList.toggle('active', t === tab);
      document.getElementById('editorwell-' + t).classList.toggle('active', t === tab);
    });
    $('#preset-row').style.display = tab === 'project' ? 'flex' : 'none';
    requestAnimationFrame(function () { if (editors[tab]) editors[tab].refresh(); });
  }

  function selectVizTab(tab) {
    activeVizTab = tab;
    VIZ_TABS.forEach(function (t) {
      document.getElementById('vtabbtn-' + t).classList.toggle('active', t === tab);
      document.getElementById('vscreen-' + t).classList.toggle('active', t === tab);
    });
    $('#vctx-checkdone').classList.toggle('active', tab === 'checkdone');
    $('#vctx-render').classList.toggle('active', tab === 'render');
  }

  function loadPreset(key) {
    selectedPreset = key;
    editors.project.setValue(srcText(PROJECT_PRESETS[key].id));
    $('#preset-select').value = key;
  }

  function init() {
    editors.grammar = makeEditor('ta-grammar', true);
    editors.grammar.setValue(GRAMMAR_SRC);
    editors.engine = makeEditor('ta-engine', true);
    editors.engine.setValue(ENGINE_SRC);
    editors.project = makeEditor('ta-project', false);

    var presetSelect = $('#preset-select');
    Object.keys(PROJECT_PRESETS).forEach(function (key) {
      var opt = document.createElement('option');
      opt.value = key; opt.textContent = PROJECT_PRESETS[key].label;
      presetSelect.appendChild(opt);
    });
    loadPreset('fullchain');

    LEFT_TABS.forEach(function (t) { document.getElementById('tabbtn-' + t).addEventListener('click', function () { selectLeftTab(t); }); });
    selectLeftTab('project');

    VIZ_TABS.forEach(function (t) { document.getElementById('vtabbtn-' + t).addEventListener('click', function () { selectVizTab(t); }); });
    selectVizTab('graph');

    presetSelect.addEventListener('change', function (e) { loadPreset(e.target.value); });
    $('#run-btn').addEventListener('click', runProject);
    $('#checkdone-target').addEventListener('change', function () { if (currentSpec) renderCheckDoneTab(currentSpec); });
    $('#render-target').addEventListener('change', function () { if (currentSpec) renderRenderTab(currentSpec); });

    setTimeout(function () { try { runProject(); } catch (e) { /* surfaced in console */ } }, 50);
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init);
  else init();
})();
