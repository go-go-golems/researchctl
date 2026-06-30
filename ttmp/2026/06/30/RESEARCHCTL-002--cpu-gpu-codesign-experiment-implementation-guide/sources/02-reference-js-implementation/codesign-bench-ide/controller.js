(function () {
  'use strict';

  // ---------- small DOM helpers ----------
  function $(sel, root) { return (root || document).querySelector(sel); }
  function el(tag, cls) { var e = document.createElement(tag); if (cls) e.className = cls; return e; }
  function srcText(id) { var node = document.getElementById(id); return node ? node.textContent.trim() : ''; }

  function formatNum(n) {
    if (typeof n !== 'number' || !isFinite(n)) return String(n);
    if (Math.abs(n) >= 1000) return n.toLocaleString(undefined, { maximumFractionDigits: 2 });
    return Number.isInteger(n) ? String(n) : n.toFixed(3);
  }

  var DEVICE_COLORS = ['#4FE3A1', '#4F9FE3', '#E3914F', '#C792E6', '#E3D34F', '#4FD7E3'];

  function deviceColorMap(events) {
    var order = [];
    events.forEach(function (e) {
      if (e.deviceId && order.indexOf(e.deviceId) === -1) order.push(e.deviceId);
    });
    var map = {};
    order.forEach(function (id, i) { map[id] = DEVICE_COLORS[i % DEVICE_COLORS.length]; });
    return map;
  }

  // ---------- source registry ----------
  var CORE_SRC = srcText('src-core');

  var PLUGIN_PRESETS = {
    base: { label: 'Base plugins only', ids: ['src-plugins-base'] },
    bandwidth: { label: 'Base + bandwidth-aware device', ids: ['src-plugins-base', 'src-plugins-bandwidth'] },
    roundrobin: { label: 'Base + round-robin policy', ids: ['src-plugins-base', 'src-plugins-roundrobin'] },
    queuepressure: { label: 'Base + queue-pressure metric', ids: ['src-plugins-base', 'src-plugins-queuepressure'] },
    preferaccel: { label: 'Base + prefer-accelerator policy', ids: ['src-plugins-base', 'src-plugins-preferaccel'] },
    all: { label: 'All plugins', ids: ['src-plugins-base', 'src-plugins-bandwidth', 'src-plugins-roundrobin', 'src-plugins-queuepressure', 'src-plugins-preferaccel'] }
  };

  var SCRIPT_PRESETS = {
    cpuvsaccel: { label: 'CPU vs accelerator', id: 'src-script-cpuvsaccel', requiresPlugins: 'base' },
    threedevice: { label: 'Three-device balance', id: 'src-script-threedevice', requiresPlugins: 'base' },
    transferbound: { label: 'Transfer-bound pipeline', id: 'src-script-transferbound', requiresPlugins: 'bandwidth' },
    policycomparison: { label: 'Policy comparison (min-finish vs round-robin)', id: 'src-script-policycomparison', requiresPlugins: 'roundrobin' },
    sweep: { label: 'Manual sweep over accelerator speed', id: 'src-script-sweep', requiresPlugins: 'base' },
    adhoc: { label: 'Ad-hoc analysis (no declared metrics)', id: 'src-script-adhoc', requiresPlugins: 'base' }
  };

  var STREAM_PRESETS = {
    meanduration: { label: 'Mean task duration by device', id: 'src-streams-meanduration' },
    taskcount: { label: 'Task count by device', id: 'src-streams-taskcount' },
    p95: { label: 'p95 latency (recomputed from raw events)', id: 'src-streams-p95' },
    decisions: { label: 'Raw scheduler decisions (first 20)', id: 'src-streams-decisions' },
    blank: { label: 'Blank scratchpad', id: 'src-streams-blank' }
  };

  function pluginPresetSource(key) {
    return PLUGIN_PRESETS[key].ids.map(srcText).join('\n\n');
  }

  // ---------- editor setup (CodeMirror with plain-textarea fallback) ----------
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
    return {
      getValue: function () { return textarea.value; },
      setValue: function (v) { textarea.value = v; },
      refresh: function () {}
    };
  }

  function makeEditor(textareaId, readOnly) {
    var textarea = document.getElementById(textareaId);
    if (!window.CodeMirror) return makeFallbackEditor(textarea);
    try {
      var cm = CodeMirror.fromTextArea(textarea, {
        mode: 'javascript',
        lineNumbers: true,
        matchBrackets: true,
        autoCloseBrackets: true,
        styleActiveLine: true,
        tabSize: 2,
        indentUnit: 2,
        readOnly: !!readOnly
      });
      return cm;
    } catch (err) {
      return makeFallbackEditor(textarea);
    }
  }

  // ---------- state ----------
  var TABS = ['core', 'plugins', 'script', 'streams'];
  var activeTab = 'script';
  var lastResult = null;
  var chartCounter = 0;

  var editors = {
    core: null, plugins: null, script: null, streams: null
  };
  var selected = { plugins: 'base', script: 'cpuvsaccel', streams: 'meanduration' };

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
  function flushLogs(logs) { logs.forEach(appendLog); }

  function fmtArgs(args) {
    return args.map(function (a) {
      if (typeof a === 'string') return a;
      try { return JSON.stringify(a); } catch (e) { return String(a); }
    }).join(' ');
  }

  function makeSandboxConsole(logs) {
    return {
      log: function () { logs.push({ level: 'log', text: fmtArgs(Array.prototype.slice.call(arguments)) }); },
      warn: function () { logs.push({ level: 'warn', text: fmtArgs(Array.prototype.slice.call(arguments)) }); },
      error: function () { logs.push({ level: 'error', text: fmtArgs(Array.prototype.slice.call(arguments)) }); },
      table: function () { logs.push({ level: 'log', text: fmtArgs(Array.prototype.slice.call(arguments)) }); },
      info: function () { logs.push({ level: 'log', text: fmtArgs(Array.prototype.slice.call(arguments)) }); }
    };
  }

  function setStatus(s) {
    var pill = $('#status-pill');
    pill.className = 'status-pill status-' + s;
    pill.textContent = s === 'running' ? 'RUNNING' : s === 'ok' ? 'OK' : s === 'error' ? 'ERROR' : 'IDLE';
  }

  // ---------- visualization rendering ----------
  function clearViz() { $('#viz-pane').innerHTML = ''; }
  function showVizEmpty(msg) {
    var div = el('div', 'empty-state');
    div.textContent = msg;
    $('#viz-pane').appendChild(div);
  }

  function buildTable(rows, columns) {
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
        td.textContent = (typeof v === 'number') ? formatNum(v) : (v === undefined ? '' : String(v));
        tr.appendChild(td);
      });
      tbody.appendChild(tr);
    });
    table.appendChild(tbody);
    return table;
  }

  function renderMetricCard(m) {
    var card = el('div', 'metric-card');
    var label = el('div', 'metric-label');
    label.textContent = m.id + (m.unit ? ' (' + m.unit + ')' : '');
    card.appendChild(label);
    if (m.value && typeof m.value === 'object') {
      var list = el('div', 'metric-mini-list');
      Object.keys(m.value).forEach(function (k) {
        var row = el('div', 'metric-mini-row');
        var a = el('span'); a.textContent = k;
        var b = el('span'); b.textContent = formatNum(m.value[k]);
        row.appendChild(a); row.appendChild(b);
        list.appendChild(row);
      });
      card.appendChild(list);
    } else {
      var val = el('div', 'metric-value');
      val.textContent = formatNum(Number(m.value));
      card.appendChild(val);
    }
    return card;
  }

  function renderBarChartBlock(title, valueObj, colorMap) {
    var block = el('div', 'chart-block');
    var head = el('div', 'chart-head');
    head.textContent = title.replace(/_/g, ' ');
    block.appendChild(head);
    var keys = Object.keys(valueObj);
    var values = keys.map(function (k) { return Number(valueObj[k]); });

    if (window.Chart) {
      var wrap = el('div', 'chart-canvas-wrap');
      var canvas = document.createElement('canvas');
      canvas.id = 'chart-' + (chartCounter++);
      wrap.appendChild(canvas);
      block.appendChild(wrap);
      requestAnimationFrame(function () {
        try {
          new Chart(canvas.getContext('2d'), {
            type: 'bar',
            data: {
              labels: keys,
              datasets: [{
                data: values,
                backgroundColor: keys.map(function (k, i) { return (colorMap && colorMap[k]) || DEVICE_COLORS[i % DEVICE_COLORS.length]; }),
                borderRadius: 3,
                borderSkipped: false
              }]
            },
            options: {
              responsive: true,
              maintainAspectRatio: false,
              plugins: { legend: { display: false } },
              scales: {
                x: { ticks: { color: '#7C8696', font: { family: 'IBM Plex Mono', size: 10 } }, grid: { color: '#1C232E' } },
                y: { ticks: { color: '#7C8696', font: { family: 'IBM Plex Mono', size: 10 } }, grid: { color: '#1C232E' }, beginAtZero: true }
              }
            }
          });
        } catch (err) { /* charting is best-effort */ }
      });
    } else {
      block.appendChild(buildTable(keys.map(function (k) { return { key: k, value: valueObj[k] }; }), ['key', 'value']));
    }
    return block;
  }

  function renderTimeline(events) {
    var starts = {};
    var spans = [];
    var maxTs = 0;
    events.forEach(function (e) {
      if (e.tsNs > maxTs) maxTs = e.tsNs;
      if (e.eventType === 'task_started') starts[e.taskId] = e.tsNs;
      if (e.eventType === 'task_completed') {
        var s = starts[e.taskId];
        if (s != null) spans.push({ deviceId: e.deviceId, taskId: e.taskId, startNs: s, finishNs: e.tsNs });
      }
    });
    if (!spans.length || maxTs <= 0) return null;

    var colors = deviceColorMap(events);
    var deviceOrder = Object.keys(colors);

    var wrap = el('div', 'timeline');
    var head = el('div', 'timeline-head');
    head.textContent = 'Device timeline — ' + spans.length + ' tasks over ' + formatNum(maxTs) + ' simulated ns';
    wrap.appendChild(head);

    deviceOrder.forEach(function (deviceId) {
      var row = el('div', 'timeline-row');
      var label = el('div', 'timeline-label');
      label.textContent = deviceId;
      label.style.color = colors[deviceId];
      var track = el('div', 'timeline-track');
      spans.filter(function (s) { return s.deviceId === deviceId; }).forEach(function (s) {
        var bar = el('div', 'timeline-bar');
        var leftPct = (s.startNs / maxTs) * 100;
        var widthPct = Math.max(0.2, ((s.finishNs - s.startNs) / maxTs) * 100);
        bar.style.left = leftPct + '%';
        bar.style.width = widthPct + '%';
        bar.style.background = colors[deviceId];
        bar.style.color = colors[deviceId];
        bar.title = s.taskId + ' · ' + formatNum(s.finishNs - s.startNs) + ' ns';
        track.appendChild(bar);
      });
      row.appendChild(label);
      row.appendChild(track);
      wrap.appendChild(row);
    });

    return wrap;
  }

  function renderRunResult(result, container) {
    var card = el('div', 'card');
    var head = el('div', 'card-head');
    var title = el('span', 'card-title'); title.textContent = 'RUN RESULT';
    var meta = el('span', 'card-meta'); meta.textContent = result.runId + ' · ' + result.events.length + ' events';
    head.appendChild(title); head.appendChild(meta);
    card.appendChild(head);

    if (result.metrics.length) {
      var row = el('div', 'metric-row');
      result.metrics.forEach(function (m) { row.appendChild(renderMetricCard(m)); });
      card.appendChild(row);
    }

    var timeline = renderTimeline(result.events);
    if (timeline) card.appendChild(timeline);

    var colorMap = deviceColorMap(result.events);
    result.metrics.forEach(function (m) {
      if (m.value && typeof m.value === 'object' && !Array.isArray(m.value)) {
        card.appendChild(renderBarChartBlock(m.id, m.value, colorMap));
      }
    });

    container.appendChild(card);
  }

  function renderArrayResult(arr, container) {
    var card = el('div', 'card');
    var head = el('div', 'card-head');
    var title = el('span', 'card-title'); title.textContent = 'TABLE';
    var meta = el('span', 'card-meta'); meta.textContent = arr.length + ' row(s)';
    head.appendChild(title); head.appendChild(meta);
    card.appendChild(head);

    if (!arr.length) {
      var note = el('div', 'empty-note'); note.textContent = '(empty array)';
      card.appendChild(note);
      container.appendChild(card);
      return;
    }

    if (typeof arr[0] !== 'object' || arr[0] === null) {
      var list = el('div', 'primitive-list');
      arr.forEach(function (v) { var r = el('div', 'primitive-row'); r.textContent = String(v); list.appendChild(r); });
      card.appendChild(list);
      container.appendChild(card);
      return;
    }

    var columns = Object.keys(arr[0]);
    card.appendChild(buildTable(arr, columns));

    var numericCols = columns.filter(function (c) { return typeof arr[0][c] === 'number'; });
    if (numericCols.length && window.Chart) {
      var labelCol = columns.filter(function (c) { return numericCols.indexOf(c) === -1; })[0] || columns[0];
      var block = el('div', 'chart-block');
      var ch = el('div', 'chart-head'); ch.textContent = numericCols[0] + ' by ' + labelCol;
      block.appendChild(ch);
      var wrap = el('div', 'chart-canvas-wrap');
      var canvas = document.createElement('canvas'); canvas.id = 'chart-' + (chartCounter++);
      wrap.appendChild(canvas); block.appendChild(wrap);
      card.appendChild(block);
      requestAnimationFrame(function () {
        try {
          new Chart(canvas.getContext('2d'), {
            type: 'line',
            data: {
              labels: arr.map(function (r) { return String(r[labelCol]); }),
              datasets: [{
                data: arr.map(function (r) { return r[numericCols[0]]; }),
                borderColor: DEVICE_COLORS[0],
                backgroundColor: 'transparent',
                tension: 0.25,
                pointBackgroundColor: DEVICE_COLORS[0]
              }]
            },
            options: {
              responsive: true,
              maintainAspectRatio: false,
              plugins: { legend: { display: false } },
              scales: {
                x: { ticks: { color: '#7C8696', font: { family: 'IBM Plex Mono', size: 10 } }, grid: { color: '#1C232E' } },
                y: { ticks: { color: '#7C8696', font: { family: 'IBM Plex Mono', size: 10 } }, grid: { color: '#1C232E' } }
              }
            }
          });
        } catch (err) { /* charting is best-effort */ }
      });
    }

    container.appendChild(card);
  }

  function renderPlainObjectResult(obj, container) {
    var card = el('div', 'card');
    var head = el('div', 'card-head');
    var title = el('span', 'card-title'); title.textContent = 'RESULT';
    head.appendChild(title);
    card.appendChild(head);

    var keys = Object.keys(obj);
    var allNumeric = keys.length > 0 && keys.every(function (k) { return typeof obj[k] === 'number'; });

    if (allNumeric) {
      card.appendChild(renderBarChartBlock('value', obj, null));
      card.appendChild(buildTable(keys.map(function (k) { return { key: k, value: obj[k] }; }), ['key', 'value']));
    } else {
      var pre = el('pre', 'json-block');
      try { pre.textContent = JSON.stringify(obj, null, 2); } catch (e) { pre.textContent = String(obj); }
      card.appendChild(pre);
    }
    container.appendChild(card);
  }

  function renderPrimitiveResult(value, container) {
    var card = el('div', 'card');
    var head = el('div', 'card-head');
    var title = el('span', 'card-title'); title.textContent = 'VALUE';
    head.appendChild(title);
    card.appendChild(head);
    var big = el('div', 'primitive-value');
    big.textContent = value === undefined ? 'undefined' : (typeof value === 'number' ? formatNum(value) : String(value));
    card.appendChild(big);
    container.appendChild(card);
  }

  function renderDisplay(data, container) {
    if (data && Array.isArray(data.events) && Array.isArray(data.metrics) && typeof data.runId === 'string') {
      renderRunResult(data, container);
    } else if (Array.isArray(data)) {
      renderArrayResult(data, container);
    } else if (data && typeof data === 'object') {
      renderPlainObjectResult(data, container);
    } else {
      renderPrimitiveResult(data, container);
    }
  }

  // ---------- execution ----------
  function runScript() {
    clearConsole();
    clearViz();
    setStatus('running');

    var source = [CORE_SRC, editors.plugins.getValue(), editors.script.getValue()].join('\n\n');
    var logs = [];
    var displays = [];
    var sandboxConsole = makeSandboxConsole(logs);

    try {
      var fn = new Function('display', 'console', source);
      fn(function (d) { displays.push(d); }, sandboxConsole);
      setStatus('ok');
    } catch (err) {
      logs.push({ level: 'error', text: (err && err.stack) || String(err) });
      setStatus('error');
    }

    flushLogs(logs);

    if (!displays.length) {
      showVizEmpty('Script ran but never called display(...). Call display(result) with whatever you want to see.');
    } else {
      var vizPane = $('#viz-pane');
      displays.forEach(function (d) { renderDisplay(d, vizPane); });
    }

    var rr = displays.filter(function (d) { return d && Array.isArray(d.events) && Array.isArray(d.metrics) && typeof d.runId === 'string'; }).pop();
    if (rr) {
      lastResult = rr;
      appendLog({ level: 'log', text: 'Stored run result for the Streams tab (' + rr.events.length + ' events).' });
    }
  }

  function runQuery() {
    clearConsole();
    clearViz();

    if (!lastResult) {
      showVizEmpty('No run result yet. Switch to the Script tab and run a script first.');
      appendLog({ level: 'warn', text: 'No lastResult available -- run a script before querying.' });
      return;
    }

    setStatus('running');
    var source = [CORE_SRC, editors.plugins.getValue(), editors.streams.getValue()].join('\n\n');
    var logs = [];
    var displays = [];
    var sandboxConsole = makeSandboxConsole(logs);

    try {
      var fn = new Function('display', 'console', 'lastResult', source);
      fn(function (d) { displays.push(d); }, sandboxConsole, lastResult);
      setStatus('ok');
    } catch (err) {
      logs.push({ level: 'error', text: (err && err.stack) || String(err) });
      setStatus('error');
    }

    flushLogs(logs);

    if (!displays.length) {
      showVizEmpty('Query ran but never called display(...).');
    } else {
      var vizPane = $('#viz-pane');
      displays.forEach(function (d) { renderDisplay(d, vizPane); });
    }
  }

  // ---------- tabs + presets ----------
  function updateRunButtonLabel() {
    $('#run-btn').textContent = activeTab === 'streams' ? '▶ Run Query' : '▶ Run Script';
  }

  function populatePresetSelect(tab) {
    var registry = tab === 'plugins' ? PLUGIN_PRESETS : tab === 'script' ? SCRIPT_PRESETS : STREAM_PRESETS;
    var select = $('#preset-select');
    select.innerHTML = '';
    Object.keys(registry).forEach(function (key) {
      var opt = document.createElement('option');
      opt.value = key;
      opt.textContent = registry[key].label;
      select.appendChild(opt);
    });
    select.value = selected[tab];
  }

  function loadPreset(tab, key, opts) {
    opts = opts || {};
    selected[tab] = key;

    if (tab === 'plugins') {
      editors.plugins.setValue(pluginPresetSource(key));
    } else if (tab === 'script') {
      editors.script.setValue(srcText(SCRIPT_PRESETS[key].id));
      if (!opts.skipSync) {
        var need = SCRIPT_PRESETS[key].requiresPlugins;
        if (need && selected.plugins !== need) {
          loadPreset('plugins', need, { skipSync: true });
          appendLog({ level: 'log', text: 'Synced Plugins tab to "' + PLUGIN_PRESETS[need].label + '" to match this script.' });
        }
      }
    } else if (tab === 'streams') {
      editors.streams.setValue(srcText(STREAM_PRESETS[key].id));
    }

    if (activeTab === tab) $('#preset-select').value = key;
  }

  function selectTab(tab) {
    activeTab = tab;
    TABS.forEach(function (t) {
      document.getElementById('tabbtn-' + t).classList.toggle('active', t === tab);
      document.getElementById('editorwell-' + t).classList.toggle('active', t === tab);
    });
    $('#preset-row').style.display = tab === 'core' ? 'none' : 'flex';
    if (tab !== 'core') populatePresetSelect(tab);
    updateRunButtonLabel();
    requestAnimationFrame(function () { if (editors[tab]) editors[tab].refresh(); });
  }

  // ---------- wiring ----------
  function init() {
    editors.core = makeEditor('ta-core', true);
    editors.core.setValue(CORE_SRC);
    editors.plugins = makeEditor('ta-plugins', false);
    editors.script = makeEditor('ta-script', false);
    editors.streams = makeEditor('ta-streams', false);

    loadPreset('plugins', 'base');
    loadPreset('script', 'cpuvsaccel');
    loadPreset('streams', 'meanduration');

    TABS.forEach(function (t) {
      document.getElementById('tabbtn-' + t).addEventListener('click', function () { selectTab(t); });
    });
    selectTab('script');

    $('#preset-select').addEventListener('change', function (e) {
      loadPreset(activeTab, e.target.value);
    });

    $('#run-btn').addEventListener('click', function () {
      if (activeTab === 'streams') runQuery(); else runScript();
    });

    // run the default script once on load so the right pane isn't empty
    setTimeout(function () {
      try { runScript(); } catch (err) { /* surfaced in console already */ }
    }, 50);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
