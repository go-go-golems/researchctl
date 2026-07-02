/**
 * ============================================================================
 * EXPERIMENT: E9 — Coalesced vs strided/random memory access
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 7.
 * CATALOG ID: E9 (RESEARCHCTL-004).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Coalesced warp loads produce one wide transaction (waste factor = 1). Strided
 * loads waste bandwidth proportional to the stride. Random loads waste the
 * most. Inflating effective bytes by a waste factor raises transfer time and
 * lowers throughput proportionally.
 *
 * ----------------------------------------------------------------------------
 * WHY A CUSTOM DEVICE IS REQUIRED
 * ----------------------------------------------------------------------------
 * The built-in bandwidth_device uses raw bytes for its transfer cost. It cannot
 * inflate bytes by an access-pattern factor. The accessPatternDevice from
 * lib/devices.js reads task.config.accessPattern and task.config.stride to
 * compute: effectiveBytes = bytes * wasteFactor(pattern, stride). Coalesced=1,
 * strided≈stride, random=randomFactor (default 4).
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Coalesced access has the lowest latency.
 * 2. Strided access with stride=2 has ~2x the transfer time of coalesced.
 * 3. Random access has ~4x the transfer time of coalesced.
 * 4. Latency increases proportionally with the waste factor.
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * One accessPatternDevice (speed=20, bw=8, randomFactor=4). Fixed workload
 * (count=50, bytesIn=1000, computeUnits=2000). Three runs with different stage
 * metadata: coalesced (accessPattern="coalesced"), strided (accessPattern=
 * "strided", stride=2), random (accessPattern="random"). Compare p95 latency.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - Coalesced: transfer = ceil(1000/8) = 125 ns.
 * - Strided (stride=2): effectiveBytes = 2000, transfer = ceil(2000/8) = 250 ns.
 * - Random: effectiveBytes = 4000, transfer = ceil(4000/8) = 500 ns.
 * - Latency: coalesced < strided < random.
 * - Ratios: strided/coalesced ≈ (250+100)/(125+100) ≈ 1.55.
 *            random/coalesced ≈ (500+100)/(125+100) ≈ 2.67.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Quantifies the cost of poor memory layout — among the most common and most
 * fixable GPU performance problems.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch07-memory-access/e9-access-patterns.js
 * ============================================================================
 */

const codesign = require("codesign");
const { accessPatternDevice } = require("../lib/devices");

const EXPERIMENT_ID = "EXP-CH7-E9-ACCESS-PATTERN";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch07-memory-access/e9-access-patterns";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-004";
const SPEED = 20;
const BANDWIDTH = 8;
const COUNT = 50;
const BYTES_IN = 1000;
const COMPUTE_UNITS = 2000;

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, runId, accessPattern, stride) {
  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.use(accessPatternDevice("mem0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: 0, randomFactor: 4,
    })))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits: COMPUTE_UNITS,
        bytesIn: BYTES_IN,
        supportedDevices: ["mem0"],
        accessPattern,
        stride: stride || 0,
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat").deviceUtilization("util"));
}

function main() {
  const patterns = [
    { name: "coalesced", accessPattern: "coalesced", stride: 0, expectedWaste: 1 },
    { name: "strided-2", accessPattern: "strided", stride: 2, expectedWaste: 2 },
    { name: "strided-4", accessPattern: "strided", stride: 4, expectedWaste: 4 },
    { name: "random", accessPattern: "random", stride: 0, expectedWaste: 4 },
  ];

  const rows = [];
  for (const p of patterns) {
    const run = buildRun(`access ${p.name}`, `e9-${p.name}`, p.accessPattern, p.stride);
    const res = run.run({ runId: `e9-${p.name}` });
    const lat = metric(res, "lat");

    if (p.name === "random") {
      codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    const expectedTransfer = Math.ceil((BYTES_IN * p.expectedWaste) / BANDWIDTH);
    rows.push({
      pattern: p.name,
      wasteFactor: p.expectedWaste,
      expectedTransferNs: expectedTransfer,
      latencyP95: lat,
    });
  }

  const coalesced = rows[0];
  const summary = {
    experiment: "e9-access-patterns",
    catalogId: "E9",
    hypothesis: "coalesced < strided < random; latency scales with waste factor",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, bytesIn: BYTES_IN, computeUnits: COMPUTE_UNITS },
    rows,
    conclusion: {
      coalescedLowest: rows[0].latencyP95 === Math.min(...rows.map(r => r.latencyP95)),
      randomHighest: rows[rows.length - 1].latencyP95 === Math.max(...rows.map(r => r.latencyP95)),
      stridedVsCoalesced: Number((rows[1].latencyP95 / coalesced.latencyP95).toFixed(4)),
      randomVsCoalesced: Number((rows[3].latencyP95 / coalesced.latencyP95).toFixed(4)),
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
