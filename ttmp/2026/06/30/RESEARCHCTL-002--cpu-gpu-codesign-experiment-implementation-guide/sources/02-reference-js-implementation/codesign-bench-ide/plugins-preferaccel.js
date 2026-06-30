function preferAcceleratorUnlessSmallPlugin() {
  return {
    name: 'prefer-accelerator-unless-small',
    register: function (registry) {
      registry.policy('prefer_accel_unless_small', function (spec) {
        var threshold = Number((spec.config && spec.config.threshold) || 1000);

        return {
          id: spec.id,
          choose: function (task, candidates, state) {
            var cpu = candidates.find(function (d) { return d.id.indexOf('cpu') !== -1; });
            var accel = candidates.find(function (d) { return d.id.indexOf('accel') !== -1; });

            var chosen = (task.computeUnits < threshold && cpu) ? cpu : (accel || cpu || candidates[0]);

            var scores = {};
            candidates.forEach(function (device) {
              var est = device.estimate(task, state);
              var bonus = device.id === chosen.id ? -1000000 : 0;
              scores[device.id] = est.finishNs + bonus;
            });

            return {
              taskId: task.id,
              chosenDeviceId: chosen.id,
              candidateScores: scores,
              reason: task.computeUnits < threshold ? 'small task routed to CPU' : 'large task routed to accelerator'
            };
          }
        };
      });
    }
  };
}
