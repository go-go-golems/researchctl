// app.run() returns plain data, so a sweep is just a loop -- no sweep
// infrastructure needed to get sweep-shaped answers.

var rows = [];

[2, 5, 10, 20, 40].forEach(function (speed) {
  var app = createResearch()
    .app('accel-speed-' + speed)
    .use(simpleSimPlugin())
    .use(defaultMetricsPlugin())
    .topology(function (t) {
      t.simpleCpu('cpu0', { speed: 1 });
      t.simpleAccelerator('accel0', { speed: speed, setupNs: 500 });
    })
    .workload(function (w) {
      w.fixed({ count: 150, interarrivalNs: 80 });
      w.stage('infer', { computeUnits: 4000, supportedDevices: ['cpu0', 'accel0'] });
    })
    .policy('min_finish_time')
    .metric('latency_p95', 'latency_p95')
    .metric('tasks_by_device', 'tasks_by_device');

  var result = app.run();
  var latencyP95 = result.metrics.find(function (m) { return m.id === 'latency_p95'; }).value;
  var byDevice = result.metrics.find(function (m) { return m.id === 'tasks_by_device'; }).value;
  var total = Object.keys(byDevice).reduce(function (a, k) { return a + byDevice[k]; }, 0);

  rows.push({
    acceleratorSpeed: speed,
    latencyP95: latencyP95,
    accelShare: total === 0 ? 0 : (byDevice['accel0'] || 0) / total
  });
});

console.log('swept ' + rows.length + ' accelerator speeds');
display(rows);
