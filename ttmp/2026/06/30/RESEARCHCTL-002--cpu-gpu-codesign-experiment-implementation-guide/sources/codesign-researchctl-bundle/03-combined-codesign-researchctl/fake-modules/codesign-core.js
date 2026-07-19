// Stand-in for what require("@codesign/core") would resolve to in go-go-goja.
// Loads the same kernel source validated in the codesign-bench IDE.
const fs = require('fs');
const path = require('path');
function read(p) { return fs.readFileSync(path.join(__dirname, '..', p), 'utf8'); }

const src = read('codesign-kernel.js');
const factory = new Function(src + '\nreturn { createResearch, simpleSimPlugin, defaultMetricsPlugin, bandwidthAwareDevicePlugin, roundRobinPolicyPlugin, preferAcceleratorUnlessSmallPlugin };');
module.exports = factory();
