// Requires the "Bandwidth-aware device" plugin preset (Plugins tab).
// simple_device ignores bytesIn/bytesOut entirely; bandwidth_device accounts for them,
// so a fast-but-far accelerator can lose to the CPU on transfer-heavy stages.

var app = createResearch()
  .app('transfer-bound-pipeline')
  .use(simpleSimPlugin())
  .use(defaultMetricsPlugin())
  .use(bandwidthAwareDevicePlugin())

  .topology(function (t) {
    t.simpleCpu('cpu0', { speed: 2 });
    t.device('gpu0', 'bandwidth_device', { speed: 50, bandwidthBytesPerNs: 0.02, setupNs: 300 }); // ~20 GB/s
  })

  .workload(function (w) {
    w.fixed({ count: 80, interarrivalNs: 200 });
    w.stage('transfer_heavy_infer', {
      computeUnits: 3000,
      bytesIn: 250000,
      bytesOut: 4096,
      supportedDevices: ['cpu0', 'gpu0']
    });
  })

  .policy('min_finish_time')

  .metric('latency_p95', 'latency_p95')
  .metric('tasks_by_device', 'tasks_by_device');

var result = app.run();
display(result);
