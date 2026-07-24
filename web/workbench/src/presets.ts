export type WorkbenchTab = "project" | "repl" | "manifest" | "streams";

export type WorkbenchPreset = {
  id: string;
  tab: WorkbenchTab;
  label: string;
  description: string;
  source: string;
};

export const defaultProjectSource = `const { project } = require("researchctl");

module.exports = project("PRJ-CPU-GPU-INFERENCE", "CPU/GPU Inference Bench")
  .goal("Map CPU/GPU scheduling tradeoffs", g => g.id("G-1"))
  .experiment("Batch-size sweep", e => e
    .id("EXP-1")
    .status("planned")
    .metric("latency_p95", { required: true })
    .metric("tasks_by_device", { required: true }))
  .report("Scheduling report", r => r
    .id("R-1")
    .includes("G-1")
    .block("summary"));`;

export const defaultReplSource = `(() => {
  const codesign = require("codesign");
  const descriptor = codesign.runSpec("two-device break-even")
    .experiment("EXP-001")
    .backend("cpu-sim")
    .topology(t => t.cpu("cpu0", { speed: 1 }).accelerator("accel0", { speed: 10, setupNs: 500 }))
    .workload(w => w.fixed({ count: 20, interarrivalNs: 100 }).stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] }))
    .policy("min_finish_time")
    .metrics(m => m.latencyP95().tasksByDevice());
  return { specification: descriptor.toSpec(), validation: descriptor.validate(), configHash: codesign.configHash(descriptor) };
})();`;

const disaggregationProjectSource = `const { project } = require("researchctl");

module.exports = project("PRJ-DISAGGREGATED-PD", "Disaggregated Prefill/Decode Study")
  .goal("Quantify when separating prefill and decode improves goodput", g => g.id("G-DISAGG"))
  .question("Does a dedicated decode pool reduce tail latency?", q => q.id("Q-D1").hypothesize("H-D1"))
  .hypothesis("Dedicated prefill/decode pools improve p95 latency under bursty arrivals", h => h.id("H-D1").testedBy("EXP-D1"))
  .experiment("Compare colocated versus disaggregated pools", e => e
    .id("EXP-D1")
    .status("planned")
    .tests("H-D1")
    .metric("latency_p95", { required: true })
    .metric("goodput", { required: true }))
  .report("Disaggregation decision memo", r => r
    .id("R-DISAGG")
    .includes("G-DISAGG")
    .includes("EXP-D1")
    .block("summary")
    .block("evidence"));`;

const kvCacheProjectSource = `const { project } = require("researchctl");

module.exports = project("PRJ-KV-CACHE", "KV Cache Capacity Planning")
  .goal("Choose KV-cache sizing and tiering policies for long-context inference", g => g.id("G-KV"))
  .hypothesis("GQA and tier-aware admission control avoid memory pressure without large latency regressions", h => h.id("H-KV").testedBy("EXP-KV1").testedBy("EXP-KV2"))
  .experiment("KV cache sizing sweep", e => e
    .id("EXP-KV1")
    .status("planned")
    .metric("kv_bytes", { required: true })
    .metric("accepted_requests", { required: true }))
  .experiment("Tiered KV transfer policy", e => e
    .id("EXP-KV2")
    .status("planned")
    .metric("latency_p95", { required: true })
    .metric("transfer_bytes", { required: true }))
  .report("KV cache tuning report", r => r.id("R-KV").includes("G-KV").block("summary"));`;

const rooflineReplSource = `(() => {
  const codesign = require("codesign");
  return [0.25, 1, 4, 16].map(ai => {
    const bytes = 4096;
    const descriptor = codesign.runSpec("roofline-ai-" + ai)
      .experiment("EXP-ROOFLINE").backend("cpu-sim")
      .topology(t => t.gpu("gpu0", { speed: 64, setupNs: 20 }))
      .workload(w => w.fixed({ count: 8, interarrivalNs: 50 }).stage("kernel", { computeUnits: Math.round(bytes * ai), bytesIn: bytes, bytesOut: bytes, supportedDevices: ["gpu0"] }))
      .policy("min_finish_time").metrics(m => m.latencyP95().deviceUtilization());
    return { factors: { arithmeticIntensity: ai }, specification: descriptor.toSpec(), validation: descriptor.validate() };
  });
})();`;

const disaggregationReplSource = `(() => {
  const codesign = require("codesign");
  const makeDescriptor = (name, devices) => codesign.runSpec(name)
    .experiment("EXP-DISAGG").backend("cpu-sim").topology(t => devices(t))
    .workload(w => w.poisson({ count: 24, meanInterarrivalNs: 600, seed: 42 })
      .stage("prefill", { computeUnits: 16000, bytesIn: 4096, bytesOut: 8192, supportedDevices: ["prefill"] })
      .stage("decode", { computeUnits: 2500, bytesIn: 8192, bytesOut: 2048, supportedDevices: ["decode"] }))
    .policy("min_finish_time").metrics(m => m.latencyP95().tasksByDevice().deviceUtilization());
  const cases = [
    makeDescriptor("colocated", t => t.bandwidthDevice("prefill", { speed: 12, bandwidthBytesPerNs: 8 }).bandwidthDevice("decode", { speed: 12, bandwidthBytesPerNs: 8 })),
    makeDescriptor("split-pd", t => t.bandwidthDevice("prefill", { speed: 28, bandwidthBytesPerNs: 8 }).bandwidthDevice("decode", { speed: 8, bandwidthBytesPerNs: 32 }))
  ];
  return cases.map(descriptor => ({ specification: descriptor.toSpec(), validation: descriptor.validate() }));
})();`;

const manifestPresetSource = `{
  "schemaVersion": 1,
  "runId": "workbench-demo",
  "experimentId": "EXP-1",
  "backend": "cpu-sim",
  "workloadType": "fixed",
  "startedAt": "2026-07-01T00:00:00Z",
  "eventCount": 102,
  "metrics": [
    { "id": "latency_p95", "value": 10420, "unit": "ns" },
    { "id": "tasks_by_device", "value": { "cpu0": 2, "accel0": 18 }, "unit": "tasks" }
  ],
  "artifacts": [
    { "kind": "events", "path": "artifacts/workbench-demo/events.jsonl" },
    { "kind": "manifest", "path": "artifacts/workbench-demo/run_manifest.json" }
  ],
  "configHash": "demo-config-hash"
}`;

const streamsPresetSource = `// Artifact stream preview: lines resemble events returned by /api/workbench/artifacts/events.
{"eventType":"run_started","tsNs":0,"runId":"workbench-demo"}
{"eventType":"task_started","tsNs":100,"requestId":"req-001","taskId":"infer","deviceId":"cpu0"}
{"eventType":"task_completed","tsNs":10420,"requestId":"req-001","taskId":"infer","deviceId":"accel0"}
{"eventType":"run_completed","tsNs":11000,"runId":"workbench-demo"}`;

export const workbenchPresets: WorkbenchPreset[] = [
  { id: "project-cpu-gpu", tab: "project", label: "CPU/GPU inference benchmark", description: "Minimal valid research graph for the default codesign run.", source: defaultProjectSource },
  { id: "project-disaggregation", tab: "project", label: "Disaggregated prefill/decode graph", description: "Goals, hypothesis, experiment, and report for split prefill/decode pools.", source: disaggregationProjectSource },
  { id: "project-kv-cache", tab: "project", label: "KV-cache tuning graph", description: "Capacity, tiering, and admission-control research graph skeleton.", source: kvCacheProjectSource },
  { id: "repl-codesign-default", tab: "repl", label: "Codesign descriptor demo", description: "Builds and validates one immutable execution specification without running it in the browser.", source: defaultReplSource },
  { id: "repl-roofline", tab: "repl", label: "Roofline arithmetic-intensity cases", description: "Builds validated specifications and factor assignments for Researchctl plan execution.", source: rooflineReplSource },
  { id: "repl-disaggregation", tab: "repl", label: "Prefill/decode descriptors", description: "Builds colocated and split specifications without a second browser execution lifecycle.", source: disaggregationReplSource },
  { id: "manifest-demo", tab: "manifest", label: "Codesign run manifest", description: "Read-only example of a historical codesign run manifest shape.", source: manifestPresetSource },
  { id: "streams-demo", tab: "streams", label: "Events JSONL stream", description: "Example artifact event stream lines for the timeline/table visualizers.", source: streamsPresetSource },
];

export function presetsForTab(tab: WorkbenchTab): WorkbenchPreset[] {
  return workbenchPresets.filter((preset) => preset.tab === tab);
}

export function firstPresetForTab(tab: WorkbenchTab): WorkbenchPreset {
  const preset = presetsForTab(tab)[0];
  if (!preset) {
    throw new Error(`no preset configured for tab ${tab}`);
  }
  return preset;
}
