function queuePressurePlugin() {
  return {
    name: 'queue-pressure',
    register: function (registry) {
      registry.metric('device_task_share', function (spec) {
        return {
          id: spec.id,
          compute: function (events) {
            var counts = events.ofType('task_completed').groupBy(function (e) { return e.deviceId || 'unknown'; }).count();
            var total = 0;
            for (var k in counts) total += counts[k];
            var shares = {};
            for (var k2 in counts) shares[k2] = total === 0 ? 0 : counts[k2] / total;
            return { id: spec.id, value: shares, unit: 'ratio' };
          }
        };
      });
    }
  };
}
