// Requires the "Round-robin policy" plugin preset (Plugins tab).
// Same topology and workload, two different policies, run back to back.

function buildApp(policyType) {
  return createResearch()
    .app('policy-comparison-' + policyType)
    .use(simpleSimPlugin())
    .use(defaultMetricsPlugin())
    .use(roundRobinPolicyPlugin())
    .topology(function (t) {
      t.simpleCpu('cpu0', { speed: 1 });
      t.simpleAccelerator('accel0', { speed: 10, setupNs: 500 });
    })
    .workload(function (w) {
      w.fixed({ count: 100, interarrivalNs: 100 });
      w.stage('infer', { computeUnits: 5000, supportedDevices: ['cpu0', 'accel0'] });
    })
    .policy(policyType)
    .metric('latency_p95', 'latency_p95')
    .metric('tasks_by_device', 'tasks_by_device');
}

var minFinish = buildApp('min_finish_time').run();
var roundRobin = buildApp('round_robin').run();

console.log('min_finish_time and round_robin both ran -- compare the two cards on the right');
display(minFinish);
display(roundRobin);
