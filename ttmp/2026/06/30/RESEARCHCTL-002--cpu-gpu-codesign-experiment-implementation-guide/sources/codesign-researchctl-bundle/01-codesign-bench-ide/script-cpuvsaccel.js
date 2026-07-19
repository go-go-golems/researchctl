// Two devices, one stage that can run on either.
// min_finish_time has to weigh the accelerator's setup cost against its raw speed.

var app = createResearch()
  .app('cpu-vs-accelerator')
  .use(simpleSimPlugin())
  .use(defaultMetricsPlugin())

  .topology(function (t) {
    t.simpleCpu('cpu0', { speed: 1, lanes: 1 });
    t.simpleAccelerator('accel0', { speed: 10, setupNs: 500 });
  })

  .workload(function (w) {
    w.fixed({ count: 100, interarrivalNs: 100 });
    w.stage('preprocess', { computeUnits: 100, supportedDevices: ['cpu0'] });
    w.stage('infer', { computeUnits: 10000, supportedDevices: ['cpu0', 'accel0'] });
    w.stage('postprocess', { computeUnits: 50, supportedDevices: ['cpu0'] });
  })

  .policy('min_finish_time')

  .metric('completed_requests', 'request_count')
  .metric('latency_p95', 'latency_p95')
  .metric('tasks_by_device', 'tasks_by_device');

var result = app.run();
console.log('cpu-vs-accelerator: ' + result.events.length + ' events emitted');
display(result);
