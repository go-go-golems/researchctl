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
