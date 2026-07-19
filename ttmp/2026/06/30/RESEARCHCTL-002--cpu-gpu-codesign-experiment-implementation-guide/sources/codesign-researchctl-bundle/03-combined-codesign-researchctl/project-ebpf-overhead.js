const researchctl = require("researchctl")

// No `codesign` import at all -- this project's evidence comes from real
// bpftrace/USDT measurements on actual hardware, not a simulation. researchctl
// doesn't care: the graph and its gates work identically either way.
module.exports = researchctl.project("eBPF instrumentation overhead")
  .describe("How much does USDT + per-CPU counter aggregation cost on the real scheduler binary?")
  .goal("Keep measurement overhead low enough to run in production", g => g
    .id("GOAL-EBPF").priority("P1").status("active").asks("Q-EBPF"))
  .question("What is the steady-state CPU overhead of USDT probes on the hot scheduling path?", q => q
    .id("Q-EBPF").status("active").hypothesize("H-EBPF"))
  .hypothesis("Disabled USDT probes cost under 1% CPU; enabled probes with per-CPU aggregation cost under 5%", h => h
    .id("H-EBPF").testedBy("EXP-EBPF-001").confidence("unknown"))
  .experiment("bpftrace USDT overhead, scheduler hot path", e => e
    .id("EXP-EBPF-001").tests("H-EBPF").status("running").owner("manuel")
    .expectsArtifact("perf_trace", { required: true })
    .metric("cpu_overhead_pct", { required: true })
    .success("Enabled-probe overhead stays under 5% across a 10-minute soak"))
  .evidence("Soak test trace, 10 minutes, probes enabled vs disabled", ev => ev
    .id("EVD-EBPF-001").fromExperiment("EXP-EBPF-001").supports("H-EBPF"))
