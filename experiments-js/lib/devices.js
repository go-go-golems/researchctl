/**
 * devices.js — reusable jsDevice topology fragments for codesign experiments.
 *
 * These fragments define custom device timing formulas as JavaScript callback
 * devices through codesign.jsDevice(...). They are the JS-first mechanism for
 * modeling GPU performance concepts that the built-in Go devices
 * (simple_device, bandwidth_device) cannot express, WITHOUT requiring a Go
 * recompile. Each fragment returns a topology-builder function suitable for
 * .use(...) on a TopologyBuilder.
 *
 * Runtime constraints (verified by RESEARCHCTL-008 probe):
 *   - The xgoja host exposes only: Math, JSON, console, require (relative + the
 *     "researchctl"/"codesign" native modules). There is NO fs, path, process,
 *     or crypto. All file output happens through codesign.writeArtifacts (Go).
 *   - Callback devices MUST be deterministic (no Date.now(), no Math.random()
 *     without a seed) so that artifacts are reproducible and configHash is stable.
 *
 * Convention for every fragment:
 *   function <name>Device(id, cfg)  ->  (topologyBuilder) => void
 *   cfg carries the device parameters (speed, bandwidthBytesPerNs, setupNs, ...).
 *   The fragment reads task fields (computeUnits, bytesIn, bytesOut) and any
 *   stage metadata the simulator copies into task.config (accessPattern, stride,
 *   divergenceFactor, branchCount, mathCycles, memoryBytes).
 */

const codesign = require("codesign");
const SOURCE = "../lib/devices.js";
codesign.registerSource(SOURCE);

function registerDeviceCallback(id, fnName) {
  codesign.registerCallbackSource("device", id, `${SOURCE}:${fnName}`);
}

/**
 * pipelinedDevice — models transfer/compute overlap (chapter 10/11).
 *
 * Built-in bandwidth_device:  duration = setup + transfer + compute   (serial sum)
 * This device:                duration = setup + max(transfer, compute) (overlap)
 *
 * The overlap model hides DRAM latency behind ongoing compute, which is the
 * central claim of intra-kernel double-buffered pipelines (P1) and cross-stream
 * cudaStream overlap (S2). The speedup over the serial model is largest when
 * transfer and compute are balanced and vanishes when one dominates.
 *
 * @param {string} id - stable device id used by stages and events
 * @param {object} cfg - { speed, bandwidthBytesPerNs, setupNs? }
 * @returns {(t) => void} topology fragment
 */
function pipelinedDevice(id, cfg) {
  registerDeviceCallback(id, "pipelinedDevice");
  const speed = cfg.speed;
  const bandwidthBytesPerNs = cfg.bandwidthBytesPerNs;
  const setupNs = cfg.setupNs || 0;
  return t => t.jsDevice(id, (phase, task, state, fallback) => {
    const transfer = Math.ceil((task.bytesIn + task.bytesOut) / bandwidthBytesPerNs);
    const compute = Math.ceil(task.computeUnits / speed);
    const duration = setupNs + Math.max(transfer, compute);
    return {
      startNs: fallback.startNs,
      durationNs: duration,
      finishNs: fallback.startNs + duration,
      score: fallback.startNs + duration,
    };
  }, cfg);
}

/**
 * divergenceDevice — models warp divergence (chapter 8).
 *
 * Built-in devices use raw computeUnits. This device inflates compute by a
 * divergence factor (read from task.config.divergenceFactor), modeling the
 * serial execution of divergent branch paths. A 50/50 if/else ≈ factor 2.0,
 * which roughly halves throughput.
 *
 * @param {string} id
 * @param {object} cfg - { speed, setupNs? }
 * @returns {(t) => void} topology fragment
 */
function divergenceDevice(id, cfg) {
  registerDeviceCallback(id, "divergenceDevice");
  const speed = cfg.speed;
  const setupNs = cfg.setupNs || 0;
  return t => t.jsDevice(id, (phase, task, state, fallback) => {
    const factor = (task.config && task.config.divergenceFactor) || 1;
    const effectiveCompute = task.computeUnits * factor;
    const duration = setupNs + Math.ceil(effectiveCompute / speed);
    return {
      startNs: fallback.startNs,
      durationNs: duration,
      finishNs: fallback.startNs + duration,
      score: fallback.startNs + duration,
    };
  }, cfg);
}

/**
 * accessPatternDevice — models memory access efficiency (chapter 7).
 *
 * Built-in bandwidth_device uses raw bytes. This device inflates the effective
 * transferred bytes by a waste factor derived from the access pattern (read
 * from task.config.accessPattern / task.config.stride): coalesced=1, strided≈stride,
 * random=higher. Models the bandwidth waste from uncoalesced loads.
 *
 * @param {string} id
 * @param {object} cfg - { speed, bandwidthBytesPerNs, setupNs?, randomFactor? }
 * @returns {(t) => void} topology fragment
 */
function accessPatternDevice(id, cfg) {
  registerDeviceCallback(id, "accessPatternDevice");
  const speed = cfg.speed;
  const bandwidthBytesPerNs = cfg.bandwidthBytesPerNs;
  const setupNs = cfg.setupNs || 0;
  const randomFactor = cfg.randomFactor || 4;
  return t => t.jsDevice(id, (phase, task, state, fallback) => {
    const pattern = (task.config && task.config.accessPattern) || "coalesced";
    const stride = (task.config && task.config.stride) || 1;
    const waste = pattern === "random" ? randomFactor
      : pattern === "strided" ? Math.max(1, stride)
      : 1;
    const effectiveBytes = (task.bytesIn + task.bytesOut) * waste;
    const transfer = Math.ceil(effectiveBytes / bandwidthBytesPerNs);
    const compute = Math.ceil(task.computeUnits / speed);
    const duration = setupNs + transfer + compute;
    return {
      startNs: fallback.startNs,
      durationNs: duration,
      finishNs: fallback.startNs + duration,
      score: fallback.startNs + duration,
    };
  }, cfg);
}

/**
 * reuseAmplifierDevice — models thread-block-cluster multicast reuse (chapter 10 P3).
 *
 * Divides effective transferred bytes by a reuse factor, modeling the DSMEM
 * multicast traffic reduction (up to 4x for a 2x2 cluster).
 *
 * @param {string} id
 * @param {object} cfg - { speed, bandwidthBytesPerNs, setupNs?, reuseFactor? }
 * @returns {(t) => void} topology fragment
 */
function reuseAmplifierDevice(id, cfg) {
  registerDeviceCallback(id, "reuseAmplifierDevice");
  const speed = cfg.speed;
  const bandwidthBytesPerNs = cfg.bandwidthBytesPerNs;
  const setupNs = cfg.setupNs || 0;
  const reuseFactor = cfg.reuseFactor || 1;
  return t => t.jsDevice(id, (phase, task, state, fallback) => {
    const effectiveBytes = Math.ceil((task.bytesIn + task.bytesOut) / reuseFactor);
    const transfer = Math.ceil(effectiveBytes / bandwidthBytesPerNs);
    const compute = Math.ceil(task.computeUnits / speed);
    const duration = setupNs + transfer + compute;
    return {
      startNs: fallback.startNs,
      durationNs: duration,
      finishNs: fallback.startNs + duration,
      score: fallback.startNs + duration,
    };
  }, cfg);
}

module.exports = {
  pipelinedDevice,
  divergenceDevice,
  accessPatternDevice,
  reuseAmplifierDevice,
};
