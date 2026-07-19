function bandwidthAwareDevicePlugin() {
  return {
    name: 'bandwidth-aware-device',
    register: function (registry) {
      registry.device('bandwidth_device', function (spec) {
        var computeUnitsPerNs = Number(spec.config.speed == null ? 1 : spec.config.speed);
        var bandwidthBytesPerNs = Number(spec.config.bandwidthBytesPerNs == null ? 1 : spec.config.bandwidthBytesPerNs);
        var setupNs = Number(spec.config.setupNs || 0);

        var device = {
          id: spec.id,
          type: spec.type,
          canRun: function (task) {
            return !task.supportedDevices || task.supportedDevices.indexOf(spec.id) !== -1;
          },
          estimate: function (task, state) {
            var ds = state.deviceStates[spec.id];
            var startNs = Math.max(state.nowNs, ds.busyUntilNs);
            var transferNs = Math.ceil((task.bytesIn + task.bytesOut) / bandwidthBytesPerNs);
            var computeNs = Math.ceil(task.computeUnits / computeUnitsPerNs);
            var finishNs = startNs + setupNs + transferNs + computeNs;
            return { startNs: startNs, durationNs: finishNs - startNs, finishNs: finishNs, score: finishNs };
          },
          run: function (task, state) {
            var estimate = device.estimate(task, state);
            var ds = state.deviceStates[spec.id];
            ds.busyUntilNs = estimate.finishNs;
            ds.tasksCompleted += 1;
            return { taskId: task.id, deviceId: spec.id, startNs: estimate.startNs, finishNs: estimate.finishNs };
          }
        };

        return device;
      });
    }
  };
}
