const fs = require('fs');
const path = require('path');
function read(n) { return fs.readFileSync(path.join(__dirname, n), 'utf8'); }

function wrapProjectScript(scriptSrc, label) {
  // Each project file does `module.exports = researchctl.project(...)`. Wrap it
  // so the portfolio runner can call it as build() and get a fresh module scope
  // every time, exactly like a real loader would invoke each project file.
  return (
    'function __build_' + label + '() {\n' +
    '  var module = { exports: {} };\n' +
    '  (function () {\n' + scriptSrc + '\n  })();\n' +
    '  var exported = module.exports;\n' +
    '  if (exported && typeof exported.toSpec === "function") return exported.toSpec();\n' +
    '  if (exported && exported.kind === "ResearchProject") return exported;\n' +
    '  throw new Error("project " + ' + JSON.stringify(label) + ' + " did not export a builder or spec");\n' +
    '}\n'
  );
}

const KERNEL = [
  read('codesign-kernel.js'),
  read('researchctl-builders.js'),
  read('bridge.js'),
  read('researchctl-engine.js'),
  read('portfolio.js')
].join('\n\n');

const PROJECTS = [
  { key: 'smoke', file: 'tier1-smoke.js' },
  { key: 'offload', file: 'tier2-program.js' },
  { key: 'ladder', file: 'tier3-ladder.js' },
  { key: 'edge', file: 'project-edge-accelerator.js' },
  { key: 'ebpf', file: 'project-ebpf-overhead.js' }
];

const wrappedFns = PROJECTS.map(p => wrapProjectScript(read(p.file), p.key)).join('\n\n');

const driver =
  '\nvar __fns = [' + PROJECTS.map(p => '{ key: ' + JSON.stringify(p.key) + ', build: __build_' + p.key + ' }').join(', ') + '];\n' +
  'return runPortfolio(__fns);\n';

const fullSource = KERNEL + '\n\n' + wrappedFns + '\n\n' + driver;

const fn = new Function('console', fullSource);
const result = fn(console);

console.log('=== PORTFOLIO ===');
console.table(result.rows);

let failures = 0;
function assert(cond, msg) { if (!cond) { failures++; console.log('  [ASSERT FAIL] ' + msg); } else console.log('  [ok] ' + msg); }

assert(result.rows.length === 5, 'all 5 projects built, got ' + result.rows.length);
assert(result.rows.every(r => r.validate === 'PASS'), 'every project validates clean');
assert(result.specs.smoke.experiments.length === 1 && result.rows.find(r => r.key === 'smoke').experimentsDone === '0/1', 'smoke project: 1 experiment, 0 done (no hypothesis attached, as designed)');
assert(result.rows.find(r => r.key === 'offload').experimentsDone === '3/3', 'offload project: all 3 experiments done');
assert(result.rows.find(r => r.key === 'ladder').experimentsDone === '5/5', 'ladder project: all 5 tiers done');
assert(result.rows.find(r => r.key === 'edge').experimentsDone === '1/1', 'edge project: experiment done');
assert(result.rows.find(r => r.key === 'ebpf').experimentsDone === '0/1', 'ebpf project: not done yet (no evidence-based decision, no owner check issue -- let\'s see actual reason)');

// inspect why ebpf isn't done, since unlike the others it's NOT sim-backed
const ebpfSpec = result.specs.ebpf;
const ebpfCheck = checkDoneStandalone(ebpfSpec, 'EXP-EBPF-001');
console.log('  ebpf check-done detail:', JSON.stringify(ebpfCheck.ruleResults.filter(r => !r.ok), null, 2));

function checkDoneStandalone(spec, id) {
  const fn2 = new Function('spec', 'id', KERNEL + '\nreturn checkDone(spec, id);');
  return fn2(spec, id);
}

const edgeSpec = result.specs.edge;
console.log('  edge tasks_by_device metric:', JSON.stringify(edgeSpec.experiments[0].success));

console.log('');
if (failures > 0) { console.log(failures + ' FAILURE(S)'); process.exit(1); }
else console.log('ALL ASSERTIONS PASSED');
