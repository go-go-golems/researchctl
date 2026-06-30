// Fast-but-expensive-to-spin-up accelerator next to a cheap-to-spin-up one,
// so min_finish_time has to actually trade off setup cost vs raw speed.

var app = createResearch()
  .app('three-device-balance')
  .use(simpleSimPlugin())
  .use(defaultMetricsPlugin())

  .topology(function (t) {
    t.simpleCpu('cpu0', { speed: 1 });
    t.simpleAccelerator('accel-fast', { speed: 20, setupNs: 800 });
    t.simpleAccelerator('accel-cheap', { speed: 6, setupNs: 50 });
  })

  .workload(function (w) {
    w.fixed({ count: 200, interarrivalNs: 50 });
    w.stage('infer', { computeUnits: 2000, supportedDevices: ['cpu0', 'accel-fast', 'accel-cheap'] });
  })

  .policy('min_finish_time')

  .metric('latency_p95', 'latency_p95')
  .metric('tasks_by_device', 'tasks_by_device');

var result = app.run();
display(result);
