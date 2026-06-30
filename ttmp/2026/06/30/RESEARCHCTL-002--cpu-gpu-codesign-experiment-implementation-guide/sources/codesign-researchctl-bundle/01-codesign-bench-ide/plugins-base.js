function simpleSimPlugin() {
  return {
    name: 'simple-sim',
    register: function (registry) {
      registry.device('simple_device', function (spec) {
        var speed = Number(spec.config.speed == null ? 1 : spec.config.speed);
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
            var durationNs = setupNs + Math.ceil(task.computeUnits / speed);
            var finishNs = startNs + durationNs;
            return { startNs: startNs, durationNs: durationNs, finishNs: finishNs, score: finishNs };
          },
          run: function (task, state) {
            // uses the closured `device` reference rather than `this` -- safe even if
            // `run` is ever destructured off the object instead of called as device.run(...)
            var estimate = device.estimate(task, state);
            var ds = state.deviceStates[spec.id];
            ds.busyUntilNs = estimate.finishNs;
            ds.tasksCompleted += 1;
            return { taskId: task.id, deviceId: spec.id, startNs: estimate.startNs, finishNs: estimate.finishNs };
          }
        };

        return device;
      });

      registry.policy('first_available', function (spec) {
        return {
          id: spec.id,
          choose: function (task, candidates) {
            var chosen = candidates[0];
            var scores = {};
            candidates.forEach(function (d) { scores[d.id] = 0; });
            return {
              taskId: task.id,
              chosenDeviceId: chosen.id,
              candidateScores: scores,
              reason: 'first available compatible device'
            };
          }
        };
      });

      registry.policy('min_finish_time', function (spec) {
        return {
          id: spec.id,
          choose: function (task, candidates, state) {
            var scores = {};
            candidates.forEach(function (d) {
              scores[d.id] = d.estimate(task, state).finishNs;
            });
            var chosenDeviceId = Object.keys(scores).sort(function (a, b) { return scores[a] - scores[b]; })[0];
            return {
              taskId: task.id,
              chosenDeviceId: chosenDeviceId,
              candidateScores: scores,
              reason: 'minimum estimated finish time'
            };
          }
        };
      });
    }
  };
}

function defaultMetricsPlugin() {
  return {
    name: 'default-metrics',
    register: function (registry) {
      registry.metric('request_count', function (spec) {
        return {
          id: spec.id,
          compute: function (events) {
            return { id: spec.id, value: events.ofType('request_completed').count(), unit: 'requests' };
          }
        };
      });

      registry.metric('latency_p95', function (spec) {
        return {
          id: spec.id,
          compute: function (events) {
            var p95 = events.ofType('request_completed').percentile(function (e) {
              return Number(e.metadata && e.metadata.latencyNs || 0);
            }, 95);
            return { id: spec.id, value: p95, unit: 'ns' };
          }
        };
      });

      registry.metric('tasks_by_device', function (spec) {
        return {
          id: spec.id,
          compute: function (events) {
            var counts = events.ofType('task_completed').groupBy(function (e) { return e.deviceId || 'unknown'; }).count();
            return { id: spec.id, value: counts, unit: 'tasks' };
          }
        };
      });
    }
  };
}
