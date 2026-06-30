// Proves metrics are optional sugar, not a requirement -- result.events is
// always queryable directly via EventStream. No .metric(...) calls below.

var app = createResearch()
  .app('adhoc-analysis')
  .use(simpleSimPlugin())
  .use(defaultMetricsPlugin())
  .topology(function (t) {
    t.simpleCpu('cpu0', { speed: 1 });
    t.simpleAccelerator('accel0', { speed: 8, setupNs: 400 });
  })
  .workload(function (w) {
    w.fixed({ count: 60, interarrivalNs: 120 });
    w.stage('infer', { computeUnits: 3000, supportedDevices: ['cpu0', 'accel0'] });
  })
  .policy('min_finish_time');
  // no .metric(...) calls -- spec.metrics stays empty, nothing precomputed

var result = app.run();

var meanDurationByDevice = new EventStream(result.events)
  .ofType('task_completed')
  .groupBy(function (e) { return e.deviceId || 'unknown'; })
  .mean(function (e) { return Number(e.metadata && e.metadata.durationNs || 0); });

console.log('mean task duration by device, computed ad hoc:');
display(meanDurationByDevice);

// result is also stored for the Streams tab even though no metrics were declared
display(result);
