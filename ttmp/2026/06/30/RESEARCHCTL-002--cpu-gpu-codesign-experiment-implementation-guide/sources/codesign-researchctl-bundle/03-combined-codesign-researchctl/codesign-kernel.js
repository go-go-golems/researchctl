// ---- Event stream ----
class EventStream {
  constructor(events) { this.events = events; }
  ofType(type) { return new EventStream(this.events.filter(function (e) { return e.eventType === type; })); }
  where(pred) { return new EventStream(this.events.filter(pred)); }
  count() { return this.events.length; }
  sum(sel) { return this.events.reduce(function (acc, e) { return acc + sel(e); }, 0); }
  mean(sel) { if (this.events.length === 0) return 0; return this.sum(sel) / this.events.length; }
  percentile(sel, p) {
    if (this.events.length === 0) return 0;
    var values = this.events.map(sel).slice().sort(function (a, b) { return a - b; });
    var idx = Math.ceil((p / 100) * values.length) - 1;
    return values[Math.max(0, Math.min(idx, values.length - 1))];
  }
  groupBy(key) {
    var groups = {};
    for (var i = 0; i < this.events.length; i++) {
      var e = this.events[i];
      var k = key(e);
      if (!groups[k]) groups[k] = [];
      groups[k].push(e);
    }
    return new GroupedEventStream(groups);
  }
}

class GroupedEventStream {
  constructor(groups) { this.groups = groups; }
  count() {
    var out = {};
    for (var k in this.groups) out[k] = this.groups[k].length;
    return out;
  }
  mean(sel) {
    var out = {};
    for (var k in this.groups) {
      var es = this.groups[k];
      var total = es.reduce(function (a, e) { return a + sel(e); }, 0);
      out[k] = es.length === 0 ? 0 : total / es.length;
    }
    return out;
  }
}

// ---- Plugin registry ----
class InMemoryRegistry {
  constructor() {
    this.deviceFactories = new Map();
    this.policyFactories = new Map();
    this.metricFactories = new Map();
  }
  device(type, factory) { this.deviceFactories.set(type, factory); }
  policy(type, factory) { this.policyFactories.set(type, factory); }
  metric(type, factory) { this.metricFactories.set(type, factory); }
  createDevice(spec) {
    var f = this.deviceFactories.get(spec.type);
    if (!f) throw new Error('Unknown device type: ' + spec.type);
    return f(spec);
  }
  createPolicy(spec) {
    var f = this.policyFactories.get(spec.type);
    if (!f) throw new Error('Unknown policy type: ' + spec.type);
    return f(spec);
  }
  createMetric(spec) {
    var f = this.metricFactories.get(spec.type);
    if (!f) throw new Error('Unknown metric type: ' + spec.type);
    return f(spec);
  }
}

// ---- Simple in-memory simulator ----
class SimpleSimulatorInterpreter {
  constructor(registry) { this.registry = registry; }
  run(spec) {
    var runId = 'run-' + Date.now() + '-' + Math.floor(Math.random() * 1e6);
    var events = [];
    var eventSeq = 0;

    function emit(event) {
      var full = { runId: runId, eventId: 'evt-' + (eventSeq++) };
      for (var k in event) full[k] = event[k];
      events.push(full);
    }

    var devices = spec.topology.devices.map(function (deviceSpec) {
      return this.registry.createDevice(deviceSpec);
    }, this);

    var deviceStates = {};
    devices.forEach(function (d) {
      deviceStates[d.id] = { queueDepth: 0, busyUntilNs: 0, tasksCompleted: 0 };
    });
    var state = { nowNs: 0, deviceStates: deviceStates };

    var policy = this.registry.createPolicy(spec.policy);

    emit({ eventType: 'run_started', tsNs: 0 });

    for (var i = 0; i < spec.workload.count; i++) {
      var requestId = 'req-' + i;
      var requestStartNs = i * spec.workload.interarrivalNs;
      var requestNowNs = requestStartNs;

      emit({ eventType: 'request_submitted', tsNs: requestStartNs, requestId: requestId });

      for (var s = 0; s < spec.workload.stages.length; s++) {
        var stage = spec.workload.stages[s];
        var task = {
          id: requestId + '.' + stage.id,
          requestId: requestId,
          stageId: stage.id,
          computeUnits: stage.computeUnits,
          bytesIn: stage.bytesIn || 0,
          bytesOut: stage.bytesOut || 0,
          supportedDevices: stage.supportedDevices
        };

        state.nowNs = requestNowNs;

        var candidates = devices.filter(function (d) { return d.canRun(task); });
        if (candidates.length === 0) {
          throw new Error('No device can run task ' + task.id + ' (stage ' + stage.id + ')');
        }

        var decision = policy.choose(task, candidates, state);
        var device = devices.find(function (d) { return d.id === decision.chosenDeviceId; });
        if (!device) {
          throw new Error('Policy chose missing device: ' + decision.chosenDeviceId);
        }

        emit({
          eventType: 'scheduler_decision',
          tsNs: requestNowNs,
          requestId: requestId,
          taskId: task.id,
          deviceId: device.id,
          policyId: spec.policy.id,
          metadata: {
            chosenDevice: decision.chosenDeviceId,
            candidateScores: decision.candidateScores,
            reason: decision.reason
          }
        });

        var result = device.run(task, state);

        emit({ eventType: 'task_started', tsNs: result.startNs, requestId: requestId, taskId: task.id, deviceId: device.id });
        emit({
          eventType: 'task_completed',
          tsNs: result.finishNs,
          requestId: requestId,
          taskId: task.id,
          deviceId: device.id,
          metadata: { durationNs: result.finishNs - result.startNs }
        });

        requestNowNs = result.finishNs;
      }

      emit({
        eventType: 'request_completed',
        tsNs: requestNowNs,
        requestId: requestId,
        metadata: { latencyNs: requestNowNs - requestStartNs }
      });
    }

    var maxTs = 0;
    for (var j = 0; j < events.length; j++) if (events[j].tsNs > maxTs) maxTs = events[j].tsNs;
    emit({ eventType: 'run_finished', tsNs: maxTs });

    var stream = new EventStream(events);
    var metrics = spec.metrics.map(function (metricSpec) {
      return this.registry.createMetric(metricSpec).compute(stream);
    }, this);

    return { runId: runId, events: events, metrics: metrics };
  }
}

// ---- Builders ----
class TopologyBuilder {
  constructor() { this.devices = []; }
  device(id, type, config) {
    this.devices.push({ id: id, type: type, config: config || {} });
    return this;
  }
  simpleCpu(id, config) {
    return this.device(id, 'simple_device', { speed: config.speed, lanes: config.lanes == null ? 1 : config.lanes });
  }
  simpleAccelerator(id, config) {
    return this.device(id, 'simple_device', { speed: config.speed, setupNs: config.setupNs || 0, lanes: 1 });
  }
  build() { return { devices: this.devices }; }
}

class WorkloadBuilder {
  constructor() { this.spec = { type: 'fixed', count: 1, interarrivalNs: 0, stages: [] }; }
  fixed(config) {
    this.spec.count = config.count;
    this.spec.interarrivalNs = config.interarrivalNs;
    return this;
  }
  stage(id, config) {
    this.spec.stages.push({
      id: id,
      computeUnits: config.computeUnits,
      bytesIn: config.bytesIn || 0,
      bytesOut: config.bytesOut || 0,
      supportedDevices: config.supportedDevices
    });
    return this;
  }
  build() { return this.spec; }
}

class AppBuilder {
  constructor(name, plugins) {
    this.plugins = plugins;
    this.spec = {
      schemaVersion: 1,
      name: name,
      plugins: [],
      topology: { devices: [] },
      workload: { type: 'fixed', count: 1, interarrivalNs: 0, stages: [] },
      policy: { id: 'default', type: 'first_available' },
      metrics: []
    };
  }
  use(plugin) {
    this.plugins.push(plugin);
    this.spec.plugins.push(plugin.name);
    return this;
  }
  topology(fn) {
    var t = new TopologyBuilder();
    fn(t);
    this.spec.topology = t.build();
    return this;
  }
  workload(fn) {
    var w = new WorkloadBuilder();
    fn(w);
    this.spec.workload = w.build();
    return this;
  }
  policy(type, config) {
    this.spec.policy = { id: type, type: type, config: config };
    return this;
  }
  metric(id, type, config) {
    this.spec.metrics.push({ id: id, type: type, config: config });
    return this;
  }
  toSpec() { return this.spec; }
  run() {
    var registry = new InMemoryRegistry();
    this.plugins.forEach(function (plugin) { plugin.register(registry); });
    var interpreter = new SimpleSimulatorInterpreter(registry);
    return interpreter.run(this.spec);
  }
}

class Research {
  constructor() { this.plugins = []; }
  use(plugin) { this.plugins.push(plugin); return this; }
  app(name) { return new AppBuilder(name, this.plugins); }
}

function createResearch() { return new Research(); }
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
function roundRobinPolicyPlugin() {
  return {
    name: 'round-robin-policy',
    register: function (registry) {
      registry.policy('round_robin', function (spec) {
        var cursor = 0; // closure state, persists across choose() calls for this run

        return {
          id: spec.id,
          choose: function (task, candidates) {
            if (candidates.length === 0) throw new Error('round_robin: no candidates for ' + task.id);
            var chosen = candidates[cursor % candidates.length];
            cursor += 1;
            var scores = {};
            candidates.forEach(function (d) { scores[d.id] = d.id === chosen.id ? 0 : 1; });
            return {
              taskId: task.id,
              chosenDeviceId: chosen.id,
              candidateScores: scores,
              reason: 'round robin, cursor=' + (cursor - 1)
            };
          }
        };
      });
    }
  };
}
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
