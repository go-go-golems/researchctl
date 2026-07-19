const codesign = require("codesign");

__package__({
  name: "codesign",
  short: "Executable codesign JavaScript API examples"
});

function canonicalRunBuilder() {
  return codesign.runSpec("two-device break-even")
    .experiment("EXP-001")
    .backend("cpu-sim")
    .topology(t => t
      .cpu("cpu0", { speed: 1 })
      .accelerator("accel0", { speed: 10, setupNs: 500 }))
    .workload(w => w
      .fixed({ count: 100, interarrivalNs: 100 })
      .stage("infer", {
        computeUnits: 10000,
        supportedDevices: ["cpu0", "accel0"]
      }))
    .policy("min_finish_time")
    .metrics(m => m
      .latencyP95()
      .tasksByDevice()
      .deviceUtilization());
}

function metric(result, id) {
  return result.metrics.find(m => m.id === id);
}

function buildRunSpec() {
  return canonicalRunBuilder().toSpec();
}

__verb__("buildRunSpec", {
  short: "Build the canonical two-device CodesignRun spec"
});

function validateRunSpec() {
  const validation = canonicalRunBuilder().validate();
  return {
    ok: validation.issues.length === 0,
    issueCount: validation.issues.length
  };
}

__verb__("validateRunSpec", {
  short: "Validate the canonical CodesignRun spec"
});

function runCanonical() {
  const result = canonicalRunBuilder().run({ runId: "run-jsverbs-canonical" });
  const tasks = metric(result, "tasks_by_device").value;
  return {
    runId: result.runId,
    eventCount: result.events.length,
    latencyP95: metric(result, "latency_p95").value,
    accelTasks: tasks.accel0,
    cpuTasks: tasks.cpu0
  };
}

__verb__("runCanonical", {
  short: "Run the canonical two-device simulation"
});

function summarizeCanonical() {
  const result = canonicalRunBuilder().run({ runId: "run-jsverbs-summary" });
  return {
    summary: codesign.summarize(result),
    configHash: codesign.configHash(canonicalRunBuilder())
  };
}

__verb__("summarizeCanonical", {
  short: "Return a compact summary and config hash for the canonical run"
});

function buildWorkloadVariants() {
  const baseTopology = r => r
    .experiment("EXP-WORKLOADS")
    .backend("cpu-sim")
    .topology(t => t.cpu("cpu0").gpu("gpu0"))
    .policy("min_finish_time")
    .metrics(m => m.requestCount().latencyP95());

  const variants = [
    codesign.runSpec("fixed workload").use(baseTopology)
      .workload(w => w.fixed({ count: 4, interarrivalNs: 10 }).stage("infer", { computeUnits: 100, supportedDevices: ["cpu0", "gpu0"] })),
    codesign.runSpec("poisson workload").use(baseTopology)
      .workload(w => w.poisson({ count: 4, meanInterarrivalNs: 10, seed: 7 }).stage("infer", { computeUnits: 100, supportedDevices: ["cpu0", "gpu0"] })),
    codesign.runSpec("bursty workload").use(baseTopology)
      .workload(w => w.bursty({ bursts: 2, burstSize: 3, intraBurstInterarrivalNs: 2, gapNs: 100 }).stage("infer", { computeUnits: 100, supportedDevices: ["cpu0", "gpu0"] })),
    codesign.runSpec("trace workload").use(baseTopology)
      .workload(w => w.trace({ arrivalsNs: [0, 5, 9] }).stage("infer", { computeUnits: 100, supportedDevices: ["cpu0", "gpu0"] })),
    codesign.runSpec("open loop workload").use(baseTopology)
      .workload(w => w.openLoop({ count: 3, interarrivalNs: 25 }).stage("infer", { computeUnits: 100, supportedDevices: ["cpu0", "gpu0"] })),
    codesign.runSpec("closed loop workload").use(baseTopology)
      .workload(w => w.closedLoop({ clients: 2, requestsPerClient: 2, thinkNs: 50 }).stage("infer", { computeUnits: 100, supportedDevices: ["cpu0", "gpu0"] }))
  ];

  return variants.map(v => {
    const spec = v.toSpec();
    const result = v.run({ runId: `run-${spec.workload.type}` });
    return {
      name: spec.name,
      workloadType: spec.workload.type,
      requestCount: metric(result, "request_count").value,
      eventCount: result.events.length
    };
  });
}

__verb__("buildWorkloadVariants", {
  short: "Run fixed, poisson, bursty, trace, open-loop, and closed-loop workload examples"
});

function speedLoopCases({ write = false, out = "artifacts/jsverbs/sweeps" } = {}) {
  const cases = [];
  let idx = 0;
  for (const gpuSpeed of [10, 20, 40]) {
    for (const computeUnits of [500, 1000]) {
      idx++;
      const caseId = "case-" + String(idx).padStart(3, "0");
      const run = codesign.runSpec("offload loop " + caseId)
        .experiment("EXP-SWEEP")
        .backend("cpu-sim")
        .topology(t => t.cpu("cpu0", { speed: 1 }).nvidiaBlackwell("gpu0", { speed: gpuSpeed, bandwidthBytesPerNs: 4096 }))
        .workload(w => w
          .fixed({ count: 10, interarrivalNs: 100 })
          .stage("infer", { computeUnits, bytesIn: 1024, supportedDevices: ["cpu0", "gpu0"] }))
        .policy("min_finish_time")
        .metrics(m => m.latencyP95().tasksByDevice().deviceUtilization());
      const result = run.run({ runId: "loop-" + caseId });
      if (write) {
        codesign.writeArtifacts(run, result, { out, events: false });
      }
      cases.push({ caseId, runId: result.runId, values: { gpuSpeed, computeUnits }, metrics: result.metrics, manifest: { runId: result.runId } });
    }
  }
  return { sweepId: "plain-js-speed-loop", cases };
}

function expandSpeedSweep() {
  const result = speedLoopCases({ write: false });
  return {
    caseCount: result.cases.length,
    firstCase: result.cases[0],
    lastCaseValues: result.cases[result.cases.length - 1].values
  };
}

__verb__("expandSpeedSweep", {
  short: "Build the speed/compute Cartesian case table without writing artifacts"
});

function runSpeedSweep(out) {
  const outputRoot = out || "artifacts/jsverbs/sweeps";
  const result = speedLoopCases({ write: true, out: outputRoot });
  return {
    sweepId: result.sweepId,
    caseCount: result.cases.length,
    firstRunId: result.cases[0].runId,
    outputRoot
  };
}

__verb__("runSpeedSweep", {
  short: "Run the speed/compute loop and write per-case YAML artifacts",
  fields: {
    out: { type: "string", default: "artifacts/jsverbs/sweeps", description: "Output directory for generated loop artifacts" }
  }
});

function compareSpeedSweep() {
  const result = speedLoopCases({ write: true, out: "artifacts/jsverbs/compare" });
  const comparison = codesign.compareMetric(result, "latency_p95", {
    baselineCase: "case-001",
    lowerIsBetter: true
  });
  return {
    caseCount: comparison.rows.length,
    baselineCase: comparison.baselineCase,
    meanLatency: comparison.reductions.mean,
    bestImprovement: comparison.rows.reduce((best, row) => Math.max(best, row.improvement), 0)
  };
}

__verb__("compareSpeedSweep", {
  short: "Run a plain JavaScript loop and compare latency_p95 against the first case"
});

function deviceFamilyRun() {
  const run = codesign.runSpec("device families")
    .experiment("EXP-FAMILY")
    .backend("cpu-sim")
    .topology(t => t
      .cpu("cpu0", { speed: 1 })
      .appleMSeries("m3", { speed: 12 })
      .nvidiaBlackwell("b200", { speed: 80, bandwidthBytesPerNs: 8192 }))
    .workload(w => w
      .fixed({ count: 5, interarrivalNs: 100 })
      .stage("infer", { computeUnits: 1200, bytesIn: 4096, supportedDevices: ["cpu0", "m3", "b200"] }))
    .policy("min_finish_time")
    .metrics(m => m.taskTimeByDevice().deviceUtilization());

  const spec = run.toSpec();
  const result = run.run({ runId: "run-jsverbs-family" });
  return {
    deviceFamilies: spec.topology.devices.map(d => d.config.family),
    taskTimeByDevice: metric(result, "task_time_by_device").value,
    utilization: metric(result, "device_utilization").value
  };
}

__verb__("deviceFamilyRun", {
  short: "Run a device-family example with device-derived metrics"
});

function callbackRun() {
  const run = codesign.runSpec("callback prototype")
    .experiment("EXP-CALLBACK")
    .backend("cpu-sim")
    .topology(t => t
      .cpu("cpu0")
      .jsDevice("js0", (phase, task, state, fallback) => ({
        startNs: fallback.startNs,
        durationNs: 1,
        finishNs: fallback.startNs + 1,
        score: fallback.startNs + 1
      }), { speed: 100 }))
    .workload(w => w
      .fixed({ count: 2, interarrivalNs: 0 })
      .stage("infer", { computeUnits: 100, supportedDevices: ["cpu0", "js0"] }))
    .policyCallback("choose-js", () => "js0")
    .metrics(m => m.callback("completed", events => ({
      value: events.filter(e => e.eventType === "request_completed").length,
      unit: "requests"
    })));

  const result = run.run({ runId: "run-jsverbs-callback" });
  return {
    runId: result.runId,
    jsTasks: result.events.filter(e => e.eventType === "task_completed" && e.deviceId === "js0").length,
    completedRequests: metric(result, "completed").value
  };
}

__verb__("callbackRun", {
  short: "Run JavaScript callback device, policy, and metric examples"
});

function buildManifestOnly() {
  const run = canonicalRunBuilder();
  const result = run.run({ runId: "run-jsverbs-manifest" });
  const manifest = codesign.manifest(run, result, {
    startedAt: "2026-07-01T12:00:00Z",
    projectId: "jsverbs-demo"
  });
  return {
    runId: manifest.runId,
    eventCount: manifest.eventCount,
    workloadType: manifest.workloadType,
    configHash: manifest.configHash,
    deviceTypes: manifest.deviceTypes
  };
}

__verb__("buildManifestOnly", {
  short: "Build a run manifest without writing artifacts"
});

function writeCanonicalArtifacts(out) {
  const outputRoot = out || "artifacts/jsverbs/runs";
  const run = canonicalRunBuilder();
  const result = run.run({ runId: "run-jsverbs-artifacts" });
  const written = codesign.writeArtifacts(run, result, {
    out: outputRoot,
    events: true,
    startedAt: "2026-07-01T12:00:00Z",
    projectId: "jsverbs-demo"
  });
  return {
    outputRoot,
    runSpecPath: written.runSpecPath,
    manifestPath: written.manifestPath,
    eventsPath: written.eventsPath,
    eventCount: written.manifest.eventCount
  };
}

__verb__("writeCanonicalArtifacts", {
  short: "Run the canonical simulation and write run.yaml, run_manifest.yaml, and events.yaml",
  fields: {
    out: { type: "string", default: "artifacts/jsverbs/runs", description: "Output directory for generated run artifacts" }
  }
});

function summarizeCodesignApiSurface() {
  return {
    runSpec: buildRunSpec().kind,
    workloadVariants: buildWorkloadVariants().length,
    sweepCases: speedLoopCases({ write: false }).cases.length,
    callbackCompletedRequests: callbackRun().completedRequests
  };
}

__verb__("summarizeCodesignApiSurface", {
  short: "Exercise and summarize the codesign JavaScript API surface"
});
