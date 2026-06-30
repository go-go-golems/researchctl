const fs = require('fs');
const path = require('path');

function read(name) {
  return fs.readFileSync(path.join(__dirname, name), 'utf8');
}

const CORE = read('core.js');
const BASE = read('plugins-base.js');
const BANDWIDTH = read('plugins-bandwidth.js');
const ROUNDROBIN = read('plugins-roundrobin.js');
const QUEUEPRESSURE = read('plugins-queuepressure.js');
const PREFERACCEL = read('plugins-preferaccel.js');

const pluginCombos = {
  base: [CORE, BASE],
  bandwidth: [CORE, BASE, BANDWIDTH],
  roundrobin: [CORE, BASE, ROUNDROBIN],
  queuepressure: [CORE, BASE, QUEUEPRESSURE],
  preferaccel: [CORE, BASE, PREFERACCEL],
  all: [CORE, BASE, BANDWIDTH, ROUNDROBIN, QUEUEPRESSURE, PREFERACCEL]
};

function runSource(source, extra) {
  extra = extra || {};
  const argNames = ['display', 'console'].concat(Object.keys(extra));
  const argValues = [
    (data) => { runSource.lastDisplays.push(data); },
    console
  ].concat(Object.values(extra));
  runSource.lastDisplays = [];
  const fn = new Function(...argNames, source);
  fn(...argValues);
  return runSource.lastDisplays;
}

function summarize(d) {
  if (d && Array.isArray(d.events) && Array.isArray(d.metrics)) {
    return `RunResult(events=${d.events.length}, metrics=${d.metrics.map(m => m.id).join(',')})`;
  }
  if (Array.isArray(d)) return `Array(len=${d.length})`;
  if (d && typeof d === 'object') return `Object(keys=${Object.keys(d).join(',')})`;
  return `Primitive(${JSON.stringify(d)})`;
}

const scripts = {
  cpuvsaccel: { file: 'script-cpuvsaccel.js', plugins: 'base' },
  threedevice: { file: 'script-threedevice.js', plugins: 'base' },
  transferbound: { file: 'script-transferbound.js', plugins: 'bandwidth' },
  policycomparison: { file: 'script-policycomparison.js', plugins: 'roundrobin' },
  sweep: { file: 'script-sweep.js', plugins: 'base' },
  adhoc: { file: 'script-adhoc.js', plugins: 'base' }
};

let lastResultForStreams = null;
let failures = 0;

console.log('=== SCRIPT PRESETS ===');
for (const [name, cfg] of Object.entries(scripts)) {
  const combo = pluginCombos[cfg.plugins];
  const fullSource = combo.join('\n') + '\n' + read(cfg.file);
  try {
    const displays = runSource(fullSource);
    console.log(`[OK] ${name}: ${displays.length} display() call(s) -> ${displays.map(summarize).join(' | ')}`);
    const rr = displays.find(d => d && Array.isArray(d.events) && Array.isArray(d.metrics));
    if (rr) lastResultForStreams = rr;
  } catch (err) {
    failures++;
    console.log(`[FAIL] ${name}: ${err.stack}`);
  }
}

console.log('');
console.log('=== STREAM PRESETS (against last RunResult) ===');
const streams = {
  meanduration: 'streams-meanduration.js',
  taskcount: 'streams-taskcount.js',
  p95: 'streams-p95.js',
  decisions: 'streams-decisions.js'
};

for (const [name, file] of Object.entries(streams)) {
  const fullSource = pluginCombos.base.join('\n') + '\n' + read(file);
  try {
    const displays = runSource(fullSource, { lastResult: lastResultForStreams });
    console.log(`[OK] ${name}: ${displays.map(summarize).join(' | ')}`);
  } catch (err) {
    failures++;
    console.log(`[FAIL] ${name}: ${err.stack}`);
  }
}

console.log('');
console.log('=== "all" PLUGIN COMBO LOADS CLEANLY ===');
try {
  runSource(pluginCombos.all.join('\n') + '\n' + 'display("plugins loaded ok");');
  console.log('[OK] all plugins registered without name collisions');
} catch (err) {
  failures++;
  console.log(`[FAIL] all combo: ${err.stack}`);
}

console.log('');
if (failures > 0) {
  console.log(`${failures} FAILURE(S)`);
  process.exit(1);
} else {
  console.log('ALL PRESETS OK');
}
