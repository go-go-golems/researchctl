#!/usr/bin/env node
const path = require('path');
const researchctl = require('../fake-modules/researchctl');

const [, , cmd, ...rest] = process.argv;

function loadProjectFile(file) {
  const full = path.resolve(file);
  delete require.cache[require.resolve(full)];
  const exported = require(full);
  return typeof exported.toSpec === 'function' ? exported.toSpec() : exported;
}

function flagValue(name) {
  const i = rest.indexOf(name);
  return i === -1 ? null : rest[i + 1];
}

if (cmd === 'validate') {
  const spec = loadProjectFile(rest[0]);
  const result = researchctl.validate(spec);
  console.log(result.ok ? 'OK' : 'FAIL');
  result.issues.forEach(i => console.log('  ' + i.severity + '  ' + i.code + '  ' + i.path + '  ' + i.message));
  process.exit(result.ok ? 0 : 1);
}

if (cmd === 'check-done') {
  const id = rest[0];
  const spec = loadProjectFile(flagValue('--project'));
  const result = researchctl.checkDone(spec, id);
  console.log(result.ok ? 'DONE' : 'NOT DONE');
  result.ruleResults.filter(r => !r.ok).forEach(r => console.log('  \u2717 ' + r.name + ' -- ' + r.detail));
  result.ruleResults.filter(r => r.ok).forEach(r => console.log('  \u2713 ' + r.name + ' -- ' + r.detail));
  process.exit(result.ok ? 0 : 1);
}

if (cmd === 'status') {
  const spec = loadProjectFile(flagValue('--project'));
  const result = researchctl.status(spec);
  console.table(result.rows.map(r => ({ kind: r.label, count: r.count })));
  result.openThreads.forEach(t => console.log('  open thread: ' + t));
}

if (!cmd) {
  console.log('usage: researchctl <validate|check-done|status> ...');
  process.exit(1);
}
