---
title: CPU-GPU Codesign Architectures
source: https://chatgpt.com/c/6a43f0ea-7f04-83ea-ad0e-1bba7b015f8a
---

# CPU-GPU Codesign Architectures

#### You:
<time datetime="2026-06-30T16:38:43.702Z" title="6/30/2026, 9:38:43 AM">09:38 AM</time>

Blackwell gpu time is expensive, but I want to test cpu-gpu codesign algorithms on cheaper, what arch are avail? Nvidia, etc… but also what about on mlx or even pure cpu?

#### ChatGPT:
<time datetime="2026-06-30T16:38:44.626Z" title="6/30/2026, 9:38:44 AM">09:38 AM</time>

I’ll map this by fidelity versus cost: real hardware, cheaper dev clouds, simulators/emulators, Apple MLX/M-series, and pure-CPU stand-ins.The useful split is architectural behavior versus exact silicon behavior. You can test scheduling, partitioning, and data-placement cheaply; Blackwell-specific tensor/memory behavior still needs final validation.


#### You:
<time datetime="2026-06-30T16:40:07.144Z" title="6/30/2026, 9:40:07 AM">09:40 AM</time>

Can I add ebpf hooks (or similar style approach) to a normal c++ binary? Or even go or python? To do high freq metrics and scripting 

#### ChatGPT:
<time datetime="2026-06-30T16:40:45.366Z" title="6/30/2026, 9:40:45 AM">09:40 AM</time>

Yes. Use **eBPF/USDT as the measurement and control-plane hook layer**, but do not put eBPF probes on every inner-loop event unless you sample or aggregate aggressively.

## Cheap architecture ladder for CPU-GPU codesign

For Blackwell-targeted work, separate **policy validation** from **final hardware validation**.

| Tier                                          | Good for                                                                  | Notes                                                                                                                                                                                                                                                                                                                                                                  |
| --------------------------------------------- | ------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Pure CPU simulator**                        | Scheduling policy, partitioning, queueing, batching, dataflow cost models | Fast iteration. Model GPU kernels as tasks with calibrated latency/bandwidth. Not good for cache/Tensor Core behavior.                                                                                                                                                                                                                                                 |
| **Apple MLX / M-series**                      | CPU/GPU split, unified memory behavior, low-overhead prototyping          | MLX explicitly uses Apple silicon unified memory; CPU and GPU can access the same memory pool, and operations can be scheduled on `mx.cpu` or `mx.gpu`. This is very relevant for CPU-GPU placement algorithms, though not CUDA-like. ([ML Explore](https://ml-explore.github.io/mlx/build/html/usage/unified_memory.html))                                            |
| **NVIDIA consumer/workstation RTX**           | CUDA streams, kernel launch behavior, occupancy, memory-transfer policy   | Ada / RTX 40 and consumer Blackwell / RTX 50 are much cheaper than B200/H100 class. NVIDIA’s current compute-capability table lists Ada at **8.9**, Hopper at **9.0**, datacenter Blackwell B200/GB200 at **10.0**, B300/GB300 at **10.3**, and RTX 50 / RTX PRO Blackwell workstation parts at **12.0**. ([NVIDIA Developer](https://developer.nvidia.com/cuda/gpus)) |
| **Cloud L4 / L40S / A10 / A100**              | CUDA portability, older-GPU scaling, economic testing                     | L4/L40S are Ada-class and much cheaper than Hopper/Blackwell. A100 is still useful for memory-bandwidth-heavy work.                                                                                                                                                                                                                                                    |
| **H100/H200 short runs**                      | Hopper-specific scheduling/TMA-ish assumptions                            | Good intermediate check before Blackwell.                                                                                                                                                                                                                                                                                                                              |
| **B200/GB200 final runs**                     | Final correctness/perf                                                    | Needed for Blackwell-specific tensor/memory behavior. CUDA’s Blackwell compatibility guide says PTX-containing binaries can run on Blackwell, but native cubins or rebuilt targets are needed for full architecture support. ([NVIDIA Docs](https://docs.nvidia.com/cuda/blackwell-compatibility-guide/))                                                              |
| **AMD ROCm / HIP**                            | Portability stress test                                                   | HIP is CUDA-like and targets AMD GPUs; useful if your algorithm should not hard-code CUDA assumptions. ([ROCm Documentation](https://rocm.docs.amd.com/projects/HIP/?utm_source=chatgpt.com))                                                                                                                                                                          |
| **Intel oneAPI / SYCL / Level Zero**          | Backend abstraction stress test                                           | Level Zero is Intel’s low-level direct-to-metal API for oneAPI devices; useful for testing whether your scheduler assumes CUDA semantics too strongly. ([Intel](https://www.intel.com/content/www/us/en/docs/dpcpp-cpp-compiler/developer-guide-reference/2024-2/intel-oneapi-level-zero-switch.html?utm_source=chatgpt.com))                                          |
| **OpenMP target / SYCL / Kokkos-style layer** | Cross-architecture policy research                                        | Best when you care about host/device placement more than hand-tuned kernels. OpenMP target uses a host-device offload model. ([enccs.github.io](https://enccs.github.io/openmp-gpu/target/?utm_source=chatgpt.com))                                                                                                                                                    |

My recommendation: prototype the policy on **pure CPU + trace replay**, then run on **MLX/M-series** for unified-memory CPU/GPU behavior, then **RTX 4060/4070/5060/5070 or L4/L40S**, then validate on **H100/H200**, then final Blackwell.

## eBPF hooks in normal binaries

Yes.

You have three practical modes:

### 1. No-recompile dynamic hooks: uprobes

You can attach eBPF to user-space functions in a normal ELF binary using **uprobes**. This works for C++, Go, Rust, shared libraries, libc calls, CUDA runtime calls, etc., provided you can identify a symbol or instruction offset. bpftrace supports dynamic and static tracing for both kernel and user space. ([bpftrace.org](https://bpftrace.org/docs/0.22)) libbpf also exposes APIs for attaching BPF programs to multiple uprobes by symbol or offset. ([docs.ebpf.io](https://docs.ebpf.io/ebpf-library/libbpf/userspace/bpf_program__attach_uprobe_multi/))

Example style:

```bash
sudo bpftrace -e '
uprobe:/path/to/app:Scheduler::submit {
  @submits[tid] = count();
}
'
```

C++ caveats: symbol mangling, inlining, LTO, stripped binaries. For serious use, keep symbols or export a stable C ABI wrapper around the locations you want to observe.

### 2. Recompile with stable tracepoints: USDT

For C/C++, the better production-style hook is **USDT**: compile static tracepoints into the binary. Disabled probes are basically NOP sites plus ELF metadata; tracing tools can attach later. eBPF docs describe USDT as user-space tracepoints that tools can attach to; for C/C++ the common library is `<sys/sdt.h>`. ([docs.ebpf.io](https://docs.ebpf.io/linux/concepts/usdt/))

C++ sketch:

```cpp
#include <sys/sdt.h>

void schedule_tile(int device, int tile_id, uint64_t bytes) {
    DTRACE_PROBE3(codesign, schedule_tile, device, tile_id, bytes);
    // normal scheduler logic
}
```

Then:

```bash
sudo bpftrace -e '
usdt:/path/to/app:codesign:schedule_tile {
  @tiles[arg0] = count();
  @bytes[arg0] = sum(arg2);
}
'
```

This is the cleanest approach for high-frequency **semantic events**: “kernel chosen,” “tile migrated,” “queue wait,” “copy issued,” “GPU completion,” “fallback to CPU,” etc.

### 3. Runtime-level tracing for Go and Python

**Go:** uprobes can trace Go functions, and this has been used for production debugging without recompilation, but Go has practical issues: inlining, ABI details, goroutine stacks, and runtime changes. ([Pixie Labs Blog](https://blog.px.dev/ebpf-function-tracing/)) For stable metrics, prefer explicit tracepoints/log counters in Go, or eBPF sampling/profiling plus a small number of uprobes around exported functions.

**Python:** CPython has DTrace/SystemTap static markers for things like function entry/return when built with the right support; Python’s docs show `function__entry` and `function__return` markers. ([Python documentation](https://docs.python.org/3/howto/instrumentation.html)) For high frequency, do not trace every Python function call. Put probes in native extensions, C++ backend code, or coarse Python scheduler boundaries.

## High-frequency metrics design

For your use case, I would build this as:

```text
C++/Go/Python runtime
  ├─ USDT semantic probes: scheduling decisions, queueing, copy, launch, completion
  ├─ uprobes on CUDA/HIP/Metal runtime calls
  ├─ perf/eBPF sampling for CPU stacks
  ├─ GPU-side telemetry from CUPTI / ROCm SMI / Metal counters where available
  └─ user-space controller script reads BPF maps and updates policy
```

Avoid streaming every event to user space. Aggregate in BPF maps:

```text
per-device counters
per-kernel latency histograms
per-phase queue depth
CPU fallback counts
copy bytes by direction
scheduler decision counts
sampled stack traces
```

Use ring buffers only for sampled or rare events. For a hot path, prefer:

```text
USDT probe -> eBPF increments per-CPU counter/histogram -> Python/Go script polls every 100ms-1s
```

not:

```text
USDT probe -> emit every event -> Python callback
```

That second design will distort exactly the thing you are trying to measure.

## Important limitation

eBPF is excellent for **metrics, tracing, sampling, and low-rate control**, but it is not a general scripting VM for arbitrary user-space logic. Kernel eBPF is verifier-limited, has restricted helpers, no normal heap, limited stack, and is not where you want complex scheduling policy code. Put the policy in user space; keep eBPF as the fast measurement/aggregation layer.

For Apple/MLX specifically: Linux eBPF is not the right layer on macOS. Use **Instruments**, **os\_signpost**, **Metal counters**, MLX stream timing, or your own tracepoint ring buffer. The conceptual model is the same, but the tooling is not eBPF.

## Practical stack I’d use

For your CPU-GPU codesign experiments:

1. **C++ core runtime** with explicit USDT tracepoints.
2. **Python control script** for policy experiments and trace analysis.
3. **bpftrace for ad hoc probing**, then **libbpf/Cilium eBPF** for durable tooling.
4. **CPU simulator backend** for fast CI.
5. **MLX backend** for unified-memory CPU/GPU policy testing.
6. **CUDA backend** on RTX/L4/A10/A100/H100 for portability and calibration.
7. **Final Blackwell validation** only after the scheduler looks good.

The central idea: make your scheduler observable at semantic boundaries, not hardware-instruction boundaries. Then you can replay the same decision traces across CPU, MLX, CUDA, ROCm, and eventually Blackwell.


#### You:
<time datetime="2026-06-30T17:22:16.067Z" title="6/30/2026, 10:22:16 AM">10:22 AM</time>

Now imagine the gpu / capability matrix the other way, for each type of implementation part and monitoring and study methods, what inference hardware would be appropriate. Think also small m5stack style embedded compute accelerators or fpgas

#### ChatGPT:
<time datetime="2026-06-30T17:23:01.165Z" title="6/30/2026, 10:23:01 AM">10:23 AM</time>

Yes. Invert the matrix like this: **start from the implementation/study question**, then choose the cheapest hardware that still exposes the relevant bottleneck.

## Hardware classes worth considering

| Class                         | Examples                                                                         | Best use                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| ----------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **CPU-only**                  | x86 workstation, EPYC/Xeon cloud, ARM SBC                                        | Scheduler logic, trace replay, cost modeling, reference kernels                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| **Apple unified-memory GPU**  | M1/M2/M3/M4/M5 Macs via MLX/Metal                                                | CPU/GPU placement, unified memory, low-friction local inference                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| **Cheap NVIDIA CUDA**         | RTX 30/40/50, L4, A10, L40S                                                      | CUDA streams, TensorRT, kernel launch, GPU/CPU overlap                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| **NVIDIA edge**               | Jetson Orin Nano/NX/AGX                                                          | Edge robotics, sensor pipelines, CUDA + power constraints; Orin Nano series now reaches up to 67 TOPS in a small Jetson form factor. ([NVIDIA](https://www.nvidia.com/en-us/autonomous-machines/embedded-systems/jetson-orin/nano-super-developer-kit/?utm_source=chatgpt.com), [NVIDIA](https://www.nvidia.com/en-us/autonomous-machines/embedded-systems/jetson-orin/?utm_source=chatgpt.com))                                                                                                                                                                                                                                       |
| **NVIDIA final target**       | H100/H200, B200/GB200, RTX PRO Blackwell                                         | Final validation of Tensor Core, memory, NVLink, Blackwell behavior; NVIDIA lists Blackwell datacenter GPUs such as B200/GB200 at newer compute capabilities than Hopper. ([NVIDIA Developer](https://developer.nvidia.com/cuda/gpus?utm_source=chatgpt.com))                                                                                                                                                                                                                                                                                                                                                                          |
| **AMD GPU / APU / NPU**       | Radeon/Instinct ROCm, Ryzen AI XDNA                                              | Portability, HIP/ROCm, client NPU scheduling; AMD describes Ryzen AI NPUs as XDNA-based dedicated AI engines. ([AMD](https://www.amd.com/en/products/processors/consumer/ryzen-ai.html?utm_source=chatgpt.com))                                                                                                                                                                                                                                                                                                                                                                                                                        |
| **Intel client/edge**         | Arc GPU, Core Ultra NPU, Altera FPGA                                             | OpenVINO/SYCL/Level Zero, AI PC style inference, FPGA flows                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| **USB/M.2 edge accelerators** | Coral Edge TPU, Hailo-8/8L, Raspberry Pi AI Kit                                  | Static int8 vision/audio pipelines, low-power deployment; Coral-class Edge TPU modules are around 4 TOPS, while Hailo-8 is up to 26 TOPS and Raspberry Pi’s AI Kit uses Hailo-8L at 13 TOPS. ([Murata Manufacturing Co., Ltd.](https://www.murata.com/en-us/products/connectivitymodule/edge-ai/overview/lineup/type1wv?utm_source=chatgpt.com), [Hailo](https://hailo.ai/products/ai-accelerators/hailo-8-ai-accelerator/?utm_source=chatgpt.com), [Raspberry Pi](https://www.raspberrypi.com/documentation/accessories/ai-kit.html?utm_source=chatgpt.com))                                                                          |
| **M5Stack-style modules**     | UnitV K210, M5Stack LLM AX630C                                                   | Tiny embedded perception/control demos; M5Stack’s UnitV uses a Kendryte K210 RISC-V SoC with a neural processor, and its AX630C LLM module claims 12.8 TOPS INT4 / 3.2 TOPS INT8. ([m5stack-store](https://shop.m5stack.com/products/unitv-k210-edge-computing-ai-camera-ov7740?srsltid=AfmBOooHqhUTt5Qpmen2nzznTenqF-CAwi7UngKbWhYxBh9H72bn6koQ\&utm_source=chatgpt.com), [m5stack-store](https://shop.m5stack.com/products/m5stack-llm-large-language-model-module-kit-ax630c?srsltid=AfmBOopoximYrgC7Zb8ro6e_XTnyQS1mS-8X8DX3-Em09Lj3y7JmhAdt\&utm_source=chatgpt.com))                                                             |
| **FPGA / spatial compute**    | AMD Zynq/Versal/Alveo, Altera FPGA AI Suite, Lattice sensAI, Microchip PolarFire | Dataflow experiments, deterministic latency, near-sensor compute, custom precision/operators; Vitis AI provides DPU IP for AMD adaptive targets, Altera FPGA AI Suite targets inference on FPGAs, and Lattice sensAI is aimed at low-power far-edge AI. ([xilinx.github.io](https://xilinx.github.io/Vitis-AI/3.5/html/docs/workflow-system-integration.html?utm_source=chatgpt.com), [Intel](https://www.intel.com/content/www/us/en/docs/programmable/863373/2025-3-1/handbook.html?utm_source=chatgpt.com), [latticesemi.com](https://www.latticesemi.com/en/Solutions/Solutions/SolutionsDetails02/sensAI?utm_source=chatgpt.com)) |

## Inverted matrix: implementation part → appropriate hardware

| Implementation part                 | What you are really testing                               | Appropriate hardware                                                                    | Monitoring / study method                                                                                                                                                                                                                                                                                                                                                        |
| ----------------------------------- | --------------------------------------------------------- | --------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Scheduler policy**                | Which work goes to CPU, GPU, NPU, FPGA, or remote backend | CPU-only first; Apple MLX second; cheap RTX/L4 third                                    | Trace replay, synthetic latency/bandwidth models, USDT/eBPF counters                                                                                                                                                                                                                                                                                                             |
| **Queueing and batching**           | Backpressure, admission control, dynamic batch sizing     | CPU-only, Apple MLX, RTX 3060/4060/5060, L4, Jetson Orin                                | Per-stage queue depth, p50/p95/p99 latency, timeline traces                                                                                                                                                                                                                                                                                                                      |
| **Host-device overlap**             | Whether CPU preprocessing overlaps GPU inference          | NVIDIA RTX/L4/Jetson; AMD ROCm GPU; Apple MLX for unified-memory contrast               | Nsight Systems for NVIDIA CPU/GPU timelines; ROCProfiler for AMD; CUPTI for custom CUDA tracing. ([NVIDIA Developer](https://developer.nvidia.com/nsight-systems?utm_source=chatgpt.com), [ROCm Documentation](https://rocm.docs.amd.com/projects/rocprofiler/en/latest/?utm_source=chatgpt.com), [NVIDIA Developer](https://developer.nvidia.com/cupti?utm_source=chatgpt.com)) |
| **Memory-placement algorithm**      | Copies vs shared memory vs pinned memory vs cache reuse   | Apple Silicon, Jetson, discrete NVIDIA, AMD APU/GPU                                     | Copy-byte counters, page-fault tracking, launch-to-completion timing                                                                                                                                                                                                                                                                                                             |
| **Kernel fusion / graph execution** | Whether fewer launches beat modular kernels               | RTX/L4/A10/H100; later B200                                                             | CUDA Graphs, CUPTI activity records, Nsight Compute/Systems                                                                                                                                                                                                                                                                                                                      |
| **Quantized matmul / attention**    | INT8/FP8/FP4/W4A16 behavior                               | NVIDIA RTX/H100/B200; AMD Ryzen AI NPU; Apple MLX; FPGA for custom low-bit              | Microbenchmarks, roofline, energy/token, accuracy drift                                                                                                                                                                                                                                                                                                                          |
| **Static vision pipeline**          | Camera → resize → detect → classify → act                 | Jetson Orin, Hailo-8/8L, Coral, Raspberry Pi AI Kit, M5Stack UnitV                      | FPS/W, frame drops, sensor-to-action latency                                                                                                                                                                                                                                                                                                                                     |
| **Tiny perception node**            | Wake word, gesture, low-res object detection              | M5Stack UnitV/K210, AX630C module, ESP32 + external accelerator, Lattice/Microchip FPGA | GPIO timestamping, power rail sampling, serial trace logs                                                                                                                                                                                                                                                                                                                        |
| **On-device small LLM**             | Local assistant, command parser, semantic router          | Apple MLX, Jetson Orin Nano/NX, M5Stack AX630C for tiny/offline demos, RTX card         | TTFT, tokens/s, memory footprint, thermal throttling                                                                                                                                                                                                                                                                                                                             |
| **Multi-accelerator routing**       | CPU + GPU + NPU + FPGA selection                          | Desktop with NVIDIA/AMD GPU + CPU; Ryzen AI laptop; Jetson + Hailo/Coral; FPGA SoC      | Unified event trace, per-backend histograms, policy ablations                                                                                                                                                                                                                                                                                                                    |
| **Custom operator research**        | Operators not supported by TensorRT/Hailo/Coral           | CPU, CUDA, ROCm, MLX, FPGA/HLS                                                          | Golden reference checks, numerical error envelopes                                                                                                                                                                                                                                                                                                                               |
| **Deterministic latency**           | Hard-ish real-time behavior                               | FPGA, Microchip PolarFire, Lattice, Jetson with real-time tuning                        | Worst-case latency, jitter, interrupt/IRQ tracing                                                                                                                                                                                                                                                                                                                                |
| **Power/thermal policy**            | Throughput under power caps                               | Jetson, Apple laptop, Ryzen AI laptop, Hailo/Coral, FPGA dev board                      | External wattmeter, SoC telemetry, thermal soak tests                                                                                                                                                                                                                                                                                                                            |
| **Final Blackwell validation**      | Tensor Core, memory hierarchy, launch behavior, NVLink    | B200/GB200, RTX PRO Blackwell, maybe RTX 50 for partial consumer-side behavior          | Full profiler run, calibration against cheap backends                                                                                                                                                                                                                                                                                                                            |

## Study-method matrix

| Study method                   | Hardware to use                                                     | Why                                                                                                                                                                                                                              |
| ------------------------------ | ------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Trace replay**               | CPU-only, Apple MLX, cheap RTX                                      | Cheapest way to debug placement decisions without paying Blackwell prices                                                                                                                                                        |
| **Semantic runtime tracing**   | Linux CPU host, Jetson, CUDA workstation                            | eBPF/USDT works well on normal Linux binaries; bpftrace supports kernel and user-space dynamic/static tracing. ([bpftrace.org](https://bpftrace.org/docs/0.22?utm_source=chatgpt.com))                                           |
| **CUDA runtime tracing**       | RTX/L4/A10/H100/B200                                                | CUPTI is the right API for building CUDA profiling/tracing tools. ([NVIDIA Developer](https://developer.nvidia.com/cupti?utm_source=chatgpt.com))                                                                                |
| **Timeline profiling**         | NVIDIA RTX/L4/H100/B200/Jetson                                      | Nsight Systems is specifically built to correlate CPU and GPU activity in timelines. ([NVIDIA Developer](https://developer.nvidia.com/nsight-systems?utm_source=chatgpt.com))                                                    |
| **ROCm profiling**             | AMD Radeon/Instinct                                                 | ROCProfiler targets HIP/ROCm bottleneck analysis and runtime/hardware traces. ([ROCm Documentation](https://rocm.docs.amd.com/projects/rocprofiler/en/latest/?utm_source=chatgpt.com))                                           |
| **Unified-memory experiments** | Apple Silicon / MLX                                                 | MLX uses Apple silicon unified memory, so CPU and GPU access the same memory pool without explicit array placement. ([ML Explore](https://ml-explore.github.io/mlx/build/html/usage/unified_memory.html?utm_source=chatgpt.com)) |
| **NPU compiler/runtime study** | Ryzen AI, Intel Core Ultra, Hailo, Coral                            | Good for static graph partitioning and quantized inference, weaker for arbitrary dynamic scheduling                                                                                                                              |
| **Spatial dataflow study**     | FPGA: AMD Vitis AI, Altera FPGA AI Suite, Lattice sensAI, PolarFire | Good when you care about pipeline structure, custom precision, deterministic latency, or near-sensor deployment                                                                                                                  |
| **Edge power study**           | Jetson, Hailo, Coral, Raspberry Pi AI Kit, M5Stack, FPGA            | Exposes thermal and power constraints that desktop GPUs hide                                                                                                                                                                     |
| **Blackwell-specific study**   | B200/GB200, RTX PRO Blackwell, RTX 50 as partial proxy              | Needed only after algorithms survive cheaper backends                                                                                                                                                                            |

## How I would structure your experiment stack

Use **four backends**, not one:

```text
backend_cpu_sim
  deterministic trace replay, cost models, CI

backend_unified
  MLX / Apple Silicon, tests shared-memory placement assumptions

backend_cuda
  RTX/L4/Jetson first, H100/H200/B200 later

backend_edge_static
  Hailo / Coral / M5Stack / FPGA for static quantized pipelines
```

Then put the policy above them:

```text
policy engine
  ├─ device selection
  ├─ batching
  ├─ queueing
  ├─ fallback
  ├─ thermal/power constraints
  └─ calibration table per backend
```

## Hardware picks by research goal

| Goal                           | Best cheap hardware                                     | Later validation                                                  |
| ------------------------------ | ------------------------------------------------------- | ----------------------------------------------------------------- |
| CPU/GPU scheduling algorithm   | CPU simulator + MLX Mac + RTX 4060/5060                 | H100/B200                                                         |
| CUDA launch/stream behavior    | Used RTX 30/40 or cloud L4                              | H100/B200                                                         |
| Unified-memory policy          | Apple M-series with MLX                                 | Jetson / Grace-Hopper / Grace-Blackwell class systems if relevant |
| Edge robotics / sensors        | Jetson Orin Nano/NX                                     | Jetson AGX Orin / Thor-class systems                              |
| Static object detection        | Raspberry Pi AI Kit, Hailo-8L, Coral                    | Hailo-8, Jetson, FPGA                                             |
| Tiny autonomous sensor node    | M5Stack UnitV/K210, M5Stack AX630C, ESP32 + accelerator | Custom board / FPGA / ASIC-like path                              |
| Custom low-bit kernels         | CUDA RTX, MLX, Ryzen AI NPU, FPGA                       | H100/B200, Versal, production NPU                                 |
| Deterministic latency          | Lattice/Microchip FPGA, AMD Zynq                        | Versal / production FPGA                                          |
| Multi-backend compiler/runtime | CPU + MLX + CUDA + Hailo/Coral                          | Real product hardware mix                                         |

## Important distinction

For **algorithmic CPU-GPU codesign**, tiny accelerators are useful, but not as Blackwell proxies. They are useful because they force the scheduler to handle:

```text
small memory
fixed graph support
limited operators
high transfer/setup overhead
thermal limits
batch-size = 1
sensor-coupled latency
```

That is exactly the opposite regime from B200. Good codesign algorithms should survive both regimes.

## My suggested “cheap lab” stack

A practical setup:

```text
1. CPU-only workstation
2. Apple Silicon Mac with MLX
3. One NVIDIA RTX card
4. Jetson Orin Nano Super or Orin NX
5. Raspberry Pi 5 + AI Kit / Hailo-8L
6. M5Stack UnitV or AX630C LLM module
7. One FPGA board only if spatial/dataflow is a real research axis
```

Use Blackwell only for final calibration. The policy logic should be mostly debugged before you spend serious B200/GB200 time.


#### You:
<time datetime="2026-06-30T17:26:37.577Z" title="6/30/2026, 10:26:37 AM">10:26 AM</time>

Does Nvidia have special gpu/cpu or is it just pcie? Would custom kernel drivers benefit?

#### ChatGPT:
<time datetime="2026-06-30T17:26:38.833Z" title="6/30/2026, 10:26:38 AM">10:26 AM</time>

I’ll separate ordinary discrete GPU systems from Grace-Hopper/Grace-Blackwell style systems, then address where custom drivers can and cannot help.

Yes, NVIDIA has both cases:

1. **Normal discrete GPU systems:** mostly **PCIe** between CPU and GPU.
2. **Special NVIDIA CPU-GPU systems:** Grace-Hopper / Grace-Blackwell use **Grace CPU + NVIDIA GPU connected by NVLink-C2C**, with coherent / unified memory behavior.

## The main NVIDIA CPU-GPU configurations

| System type                                  |                                             CPU-GPU link | Memory model                                                                | Relevance to your codesign work                                                                                                                                                                                                                                                                                                                                               |
| -------------------------------------------- | -------------------------------------------------------: | --------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Normal RTX / A-series / H100 PCIe server** |                                           PCIe Gen4/Gen5 | Separate CPU DRAM + GPU HBM/VRAM; copies, mapped memory, UVM migration      | Best cheap proxy for launch overhead, streams, batching, copy/computation overlap                                                                                                                                                                                                                                                                                             |
| **SXM GPU servers**                          |                PCIe to CPU, NVLink/NVSwitch between GPUs | CPU-GPU still host/device; GPU-GPU is much faster                           | Useful for multi-GPU scheduling, less for CPU-GPU coherence                                                                                                                                                                                                                                                                                                                   |
| **GH200 Grace Hopper**                       |                    **NVLink-C2C**, around 900 GB/s class | CPU and GPU can address a unified/coherent memory space                     | Very relevant for CPU-GPU memory-placement and out-of-core algorithms; NVIDIA markets GH200 around Grace CPU + Hopper GPU with NVLink-C2C and combined CPU/GPU memory. ([NVIDIA](https://www.nvidia.com/en-us/data-center/grace-hopper-superchip/?utm_source=chatgpt.com), [NVIDIA](https://www.nvidia.com/en-us/data-center/grace-cpu/?utm_source=chatgpt.com))              |
| **GB200 / GB300 Grace Blackwell**            |                                           **NVLink-C2C** | Grace CPU + Blackwell GPUs with coherent/unified memory designs             | Closest to Blackwell CPU-GPU codesign; NVIDIA describes GB200 as Grace CPU + two Blackwell GPUs over NVLink-C2C, and DGX Station GB300 as having hundreds of GB of coherent memory. ([NVIDIA](https://www.nvidia.com/en-us/data-center/nvlink-c2c/?utm_source=chatgpt.com), [NVIDIA](https://www.nvidia.com/en-us/products/workstations/dgx-station/?utm_source=chatgpt.com)) |
| **Jetson / embedded SoC**                    | On-package/integrated fabric, not desktop PCIe GPU model | Shared system memory, integrated CPU/GPU/NPU-style components depending SKU | Good for edge scheduling, power, sensor pipelines; not a Blackwell proxy                                                                                                                                                                                                                                                                                                      |
| **BlueField + GPU**                          |                                   PCIe / networking path | DPU can move/mediate data near NIC/storage                                  | Useful for GPUDirect RDMA, networking, storage, inference serving ingress/egress                                                                                                                                                                                                                                                                                              |

So: **ordinary NVIDIA GPU = usually PCIe from CPU to GPU**.\
**Grace-Hopper / Grace-Blackwell = special coherent CPU-GPU superchip architecture.**

## Why Grace matters

Grace-Hopper and Grace-Blackwell are interesting because they weaken the traditional rule:

```text
CPU owns system DRAM
GPU owns HBM
crossing boundary is expensive
```

With NVLink-C2C, CPU and GPU memory access becomes much more integrated. Research papers on GH200 describe integrated CPU-GPU page tables, hardware-level addressing of system-allocated memory, and cache-coherent NVLink-C2C. ([arXiv](https://arxiv.org/abs/2407.07850?utm_source=chatgpt.com))

That changes what a scheduler can do. For example:

```text
PCIe system:
  avoid CPU-GPU boundary unless compute benefit is large

Grace-Hopper / Grace-Blackwell:
  maybe leave cold weights / sparse data / overflow tensors in CPU memory
  stream or access over C2C
  use HBM for hot working set
```

This is why GH/GB systems are very relevant for inference serving, out-of-core inference, model multiplexing, and CPU-GPU co-placement.

## Would custom kernel drivers help?

Usually: **not for the scheduler itself**.

For your kind of work, the stack should probably be:

```text
user-space scheduler / runtime
  CUDA / TensorRT / Triton / custom kernels
  CUPTI / NVML / Nsight / eBPF / USDT for telemetry
  optional LD_PRELOAD or API interposition
  optional kernel modules only for special I/O paths
```

Custom kernel drivers help only in narrower cases.

## Cases where custom kernel work can help

| Need                                  | Custom kernel driver useful? | Better first option                                            |
| ------------------------------------- | ---------------------------: | -------------------------------------------------------------- |
| High-frequency app metrics            |                   Usually no | USDT/eBPF, perf events, CUPTI, in-process counters             |
| CUDA launch tracing                   |                   Usually no | CUPTI, Nsight Systems, CUDA events                             |
| GPU memory telemetry                  |                   Usually no | NVML, DCGM, CUPTI, allocator instrumentation                   |
| Intercepting scheduler decisions      |                           No | Put probes in your runtime                                     |
| Network → GPU direct path             |               Yes, sometimes | GPUDirect RDMA / `nvidia-peermem`                              |
| Storage → GPU direct path             |               Yes, sometimes | GPUDirect Storage                                              |
| Camera / FPGA / NIC → GPU DMA         |               Yes, sometimes | GPUDirect RDMA peer-memory path                                |
| Bypassing CUDA driver                 |    Mostly no / research only | CUDA Driver API, custom CUDA kernels                           |
| Studying command submission internals |         Maybe, research only | Instrument open GPU kernel modules carefully                   |
| Deterministic real-time edge control  |                    Sometimes | PREEMPT\_RT, pinned threads, CUDA streams, Jetson tuning first |

NVIDIA’s GPUDirect RDMA documentation describes direct exchange between a GPU and third-party PCIe peer devices using standard PCIe features, which is exactly the class of problem where kernel/driver work can matter. ([NVIDIA Docs](https://docs.nvidia.com/cuda/gpudirect-rdma/?utm_source=chatgpt.com)) NVIDIA also documents GPUDirect RDMA/Storage paths for network devices such as ConnectX or BlueField and storage-style data movement. ([NVIDIA Docs](https://docs.nvidia.com/datacenter/cloud-native/gpu-operator/latest/gpu-operator-rdma.html?utm_source=chatgpt.com))

## The trap: modifying NVIDIA’s driver is not the same as optimizing your runtime

NVIDIA has open GPU kernel modules for modern Linux systems, but that does not mean the whole CUDA stack is open or that rewriting the driver is a productive optimization path. The official open kernel modules cover the kernel-side modules and support Turing and newer GPUs; much CUDA orchestration still lives in user-space libraries and firmware paths. ([GitHub](https://github.com/nvidia/open-gpu-kernel-modules?utm_source=chatgpt.com), [NVIDIA Docs](https://docs.nvidia.com/datacenter/tesla/driver-installation-guide/kernel-modules.html?utm_source=chatgpt.com))

For performance work, custom kernel drivers are usually a last resort because they create:

```text
maintenance burden
driver-version fragility
support/debug complexity
security constraints
hard deployment story
```

## Better low-level approaches before a custom driver

For **measurement**:

```text
USDT probes in your C++/Go/Python runtime
eBPF uprobes on your functions and CUDA API boundaries
CUPTI for CUDA activity tracing
NVML/DCGM for device telemetry
Nsight Systems for timeline validation
CUDA events for scoped kernel/copy timing
```

For **control**:

```text
user-space scheduler
pinned CPU threads
NUMA placement
cudaHostAlloc / pinned buffers
cudaMemcpyAsync
CUDA streams
CUDA graphs
custom CUDA kernels
allocator control
MIG partitioning where available
```

For **I/O-heavy inference**:

```text
GPUDirect RDMA
GPUDirect Storage
BlueField / ConnectX
kernel-bypass networking
shared memory rings
io_uring
DPDK-style packet path
```

## My recommendation

Do **not** start with a custom kernel driver.

Start with:

```text
1. User-space runtime with explicit semantic probes.
2. eBPF/USDT for high-frequency aggregated metrics.
3. CUPTI for CUDA timelines.
4. LD_PRELOAD / wrapper layer around CUDA, TensorRT, malloc, mmap if needed.
5. GPUDirect / peermem only if external devices must DMA into GPU memory.
6. Custom kernel module only for device integration or command-path research.
```

For your CPU-GPU codesign experiments, the useful architecture split is:

```text
PCIe NVIDIA:
  study transfer avoidance, batching, async overlap, copy scheduling

Grace-Hopper / Grace-Blackwell:
  study coherent memory placement, HBM-vs-LPDDR residency, out-of-core serving

Jetson:
  study embedded shared-memory, power, thermal, sensor latency

Custom driver:
  only if data enters from NIC / FPGA / camera / storage and must bypass CPU copies
```

So the answer is: **NVIDIA is not just PCIe, but most cheap systems are. The special path is Grace + NVLink-C2C. Custom kernel drivers can help for peer-device data movement and deep systems research, but for scheduler/metrics work they are usually the wrong first lever.**


#### You:
<time datetime="2026-06-30T17:27:48.582Z" title="6/30/2026, 10:27:48 AM">10:27 AM</time>

The rtx 10/20/30 consumer series 

#### ChatGPT:
<time datetime="2026-06-30T17:27:49.676Z" title="6/30/2026, 10:27:49 AM">10:27 AM</time>

I’ll treat this as “how do GTX/RTX 10/20/30 consumer GPUs fit into the cheap test matrix,” especially for CPU-GPU scheduling and monitoring.

For **GTX/RTX 10/20/30 consumer cards**, assume **ordinary discrete PCIe GPUs**, not Grace-style CPU-GPU systems.

Also: the **10-series is GTX, not RTX**. RTX starts with the **20-series**.

## Consumer 10/20/30 series in this context

| Series     | Architecture | Typical cards                            | CUDA compute capability |  Tensor Cores? | Good for codesign testing?                                                                                      |
| ---------- | ------------ | ---------------------------------------- | ----------------------: | -------------: | --------------------------------------------------------------------------------------------------------------- |
| **GTX 10** | Pascal       | GTX 1060, 1070, 1080, 1080 Ti            |          mostly **6.1** |             No | Limited. Good for old CUDA, PCIe transfer experiments, basic kernels. Poor proxy for modern inference.          |
| **RTX 20** | Turing       | RTX 2060, 2070, 2080, 2080 Ti, Titan RTX |                 **7.5** | Yes, early gen | Useful cheap floor for Tensor Core-era inference and CUDA scheduling.                                           |
| **RTX 30** | Ampere       | RTX 3060, 3070, 3080, 3090               |                 **8.6** |    Yes, better | Best cheap older generation for inference/runtime experiments. 3090 is especially useful because of 24 GB VRAM. |

NVIDIA’s CUDA GPU tables define compute capability as the hardware feature/instruction level; the legacy table covers Pascal/Turing-era cards, and the current table covers newer GPUs. ([NVIDIA Developer](https://developer.nvidia.com/cuda/gpus?utm_source=chatgpt.com), [NVIDIA Developer](https://developer.nvidia.com/cuda/gpus/legacy?utm_source=chatgpt.com))

## How they differ for your work

### GTX 10 / Pascal

Use it for:

```text
PCIe transfer cost experiments
CUDA stream scheduling
CPU-GPU overlap
basic kernel launch overhead
old-style FP32/FP16-ish workloads
```

Do **not** use it for:

```text
modern Tensor Core inference
FP8 / BF16 / TF32 behavior
Blackwell/Hopper-like scheduling assumptions
current ML framework compatibility testing
```

Pascal is aging out. NVIDIA says Maxwell, Pascal, and Volta GeForce GPUs receive only critical security driver updates from October 2025 through October 2028, while Game Ready feature/performance updates continue for Turing, Ampere, Ada, and Blackwell. ([nvidia.custhelp.com](https://nvidia.custhelp.com/app/answers/detail/a_id/5676/~/support-plan-for-maxwell%2C-pascal%2C-and-volta-series-geforce-gpus.?utm_source=chatgpt.com)) On Linux, NVIDIA says the 580.\* legacy driver series is the last to support Maxwell, Pascal, and Volta. ([nvidia.custhelp.com](https://nvidia.custhelp.com/app/answers/detail/a_id/3142/~/support-timeframes-for-unix-legacy-gpu-releases?utm_source=chatgpt.com))

### RTX 20 / Turing

Use it for:

```text
first-generation RTX/Tensor Core behavior
CUDA graph / stream / launch experiments
small inference pipelines
profiling and tracing stack development
```

This is the **minimum reasonable RTX-era card** if your codesign logic involves Tensor Core inference. NVIDIA describes Turing as adding Tensor Cores and RT Cores in the RTX generation. ([NVIDIA Developer](https://developer.nvidia.com/blog/nvidia-turing-architecture-in-depth/?utm_source=chatgpt.com))

Avoid relying on it for:

```text
large LLM inference
modern low-precision behavior
high memory bandwidth studies
```

### RTX 30 / Ampere

This is the sweet spot among old consumer cards.

Use it for:

```text
TensorRT / CUDA runtime development
batching and queueing policy
CPU preprocessing + GPU inference overlap
medium model serving
memory pressure studies
CUDA profiling pipeline
```

RTX 30 is Ampere, with NVIDIA describing the series as using second-generation RTX architecture, second-generation RT Cores, and third-generation Tensor Cores. ([NVIDIA](https://www.nvidia.com/en-us/geforce/graphics-cards/30-series/?utm_source=chatgpt.com))

Best practical picks:

| Card                  | Why                                                                                      |
| --------------------- | ---------------------------------------------------------------------------------------- |
| **RTX 3060 12 GB**    | Cheap, decent VRAM, good low-end test target                                             |
| **RTX 3080 10/12 GB** | Good bandwidth/compute, but VRAM-constrained                                             |
| **RTX 3090 24 GB**    | Best used consumer lab card from this set; enough VRAM for serious inference experiments |
| **RTX 3090 Ti 24 GB** | Faster but power-hungry; less attractive unless cheap                                    |

## Driver / monitoring implications

For **RTX 20 and RTX 30**, your normal Linux stack is fine:

```text
NVIDIA driver
CUDA 12.x / 13.x depending framework support
Nsight Systems
Nsight Compute
CUPTI
NVML/DCGM
eBPF/USDT on your host runtime
```

For **GTX 10**, be careful. It may still run CUDA workloads with legacy-supported driver branches, but it is not a safe target for current ML stack compatibility. Treat it as a **legacy CUDA/PCIe test device**, not a modern inference card.

## Where they fit in the research matrix

| Research question              |    GTX 10 |  RTX 20 |                             RTX 30 |
| ------------------------------ | --------: | ------: | ---------------------------------: |
| PCIe copy scheduling           |      Good |    Good |                               Good |
| CUDA stream scheduling         |      Good |    Good |                               Good |
| Kernel launch overhead         |      Good |    Good |                               Good |
| eBPF/USDT host tracing         |      Good |    Good |                               Good |
| TensorRT inference             |      Weak |      OK |                               Good |
| Tensor Core policy             |        No |   Basic |                               Good |
| LLM inference                  |      Poor | Limited |                       Good on 3090 |
| Mixed precision study          |      Weak |      OK |                               Good |
| Modern framework compatibility |     Risky |  Better |                               Good |
| Blackwell proxy                | Very weak |    Weak | Moderate for runtime behavior only |

## Bottom line

For your purposes:

```text
GTX 10:
  use only if almost free; PCIe/CUDA control-plane experiments

RTX 20:
  minimum useful RTX/Tensor Core testbed

RTX 30:
  best cheap serious lab target, especially RTX 3090 24 GB
```

None of these are special CPU-GPU coherent systems. They are **PCIe discrete GPUs**. They are useful for testing **runtime architecture, tracing, scheduling, batching, and memory-copy policies**, but they do not model Grace-Hopper / Grace-Blackwell unified-coherent CPU-GPU behavior.


#### You:
<time datetime="2026-06-30T17:29:41.034Z" title="6/30/2026, 10:29:41 AM">10:29 AM</time>

Ok I have a cpu and a m5stack llm mate. I want to build as many small experiments and tools and scripts as possible, I have a whole team for a short while that can build for me. Make a list of experiments and projects, with a tiny bit of technical detail and steps to build and measure . That way I can start making projects and handing it out to the teams

#### ChatGPT:
<time datetime="2026-06-30T17:29:42.260Z" title="6/30/2026, 10:29:42 AM">10:29 AM</time>

I’ll ground this in the actual M5Stack LLM Mate capabilities, then give you a handoff-ready project backlog with build steps and measurement targets.Useful hardware assumptions: the kit exposes UART JSON control and can also run an OpenAI-compatible API; the module has KWS, ASR, LLM, TTS units, with Ethernet/serial/debug paths via the Mate board. That gives you many small independent projects.

Assumption: you have the **Module LLM + Module13.2 LLM Mate** kit, not only the Mate carrier board. M5Stack describes the Mate board as the interface/power/debug/Ethernet expansion board; the actual inference device is the **Module LLM** with AX630C, 4GB LPDDR4, 32GB eMMC, built-in KWS/ASR/LLM/TTS, UART JSON control, and optional OpenAI-compatible API. ([M5Stack Docs](https://docs.m5stack.com/en/module/Module%20LLM%20Kit), [M5Stack Docs](https://docs.m5stack.com/en/stackflow/module_llm/api), [M5Stack Docs](https://docs.m5stack.com/en/module/Module-LLM))

Below is a handoff-ready backlog.

## First: common harness every team should use

Build this before splitting into experiments.

**Shared repo layout**

```text
m5lab/
  host/
    py/                 # Python host tools
    cpp/                # C++ harnesses
    go/                 # Go service experiments
  device/
    scripts/            # SSH/ADB scripts for M5Stack module
  experiments/
    001_latency_ping/
    002_openai_proxy/
    ...
  metrics/
    schema.json
  dashboards/
  docs/
```

**Common metric event**

```json
{
  "experiment": "voice_assistant_latency",
  "run_id": "2026-06-30T12-00-00Z",
  "request_id": "abc123",
  "path": "cpu->m5_llm->cpu",
  "input_bytes": 248,
  "output_tokens": 42,
  "t_submit_ns": 0,
  "t_first_byte_ns": 0,
  "t_first_token_ns": 0,
  "t_done_ns": 0,
  "host_cpu_pct": 0,
  "host_rss_mb": 0,
  "device_temp_c": null,
  "power_w": null,
  "error": null
}
```

**Baseline interfaces to implement**

1. **UART client**: default UART is documented as `115200bps 8N1`, using JSON packets. ([M5Stack Docs](https://docs.m5stack.com/en/stackflow/module_llm/api))
2. **OpenAI-compatible client**: M5Stack documents `/v1/models` usage and an OpenAI SDK-style `base_url` pointed at the device. ([M5Stack Docs](https://docs.m5stack.com/en/stackflow/openai_api/models))
3. **SSH/ADB maintenance scripts**: M5Stack documents terminal access through ADB/UART/SSH and apt-based package updates. ([M5Stack Docs](https://docs.m5stack.com/en/stackflow/module_llm/software))
4. **Power measurement**: use a USB-C power meter or inline INA219/INA226 board; do not rely only on software telemetry.

---

# A. Bring-up and observability projects

## 1. Device inventory script

**Goal:** one command prints hardware, firmware, installed models, active services


#### You:
<time datetime="2026-06-30T17:30:33.651Z" title="6/30/2026, 10:30:33 AM">10:30 AM</time>

Ground this in simulation first, we’ll do llm mate another sprint 

#### ChatGPT:
<time datetime="2026-06-30T17:30:34.792Z" title="6/30/2026, 10:30:34 AM">10:30 AM</time>

Understood. I’ll re-scope this to a CPU-only simulation lab: no M5Stack dependency, just schedulers, traces, replay, synthetic devices, and measurement harnesses the team can build quickly.

Good. For this sprint, treat hardware as **simulated devices**. The goal is not accurate silicon; it is to produce many small experiments that test scheduling, batching, placement, latency, power, and observability logic before touching the M5Stack LLM Mate or any GPU.

Use **Python + SimPy** for most work. SimPy is a process-based discrete-event simulation framework, so it is a good fit for queues, resources, simulated devices, transfers, and latency modeling. For deeper CPU/memory architecture studies, keep **gem5** as a later optional path; it is a modular computer-system architecture simulator, but it is heavier and should not be the sprint default. For telemetry schemas, use an OpenTelemetry-style model: traces, metrics, and logs as separate but correlated signals. ([simpy.readthedocs.io](https://simpy.readthedocs.io/?utm_source=chatgpt.com), [gem5](https://www.gem5.org/?utm_source=chatgpt.com), [OpenTelemetry](https://opentelemetry.io/docs/?utm_source=chatgpt.com))

# Simulation-first project backlog

## 0. Common simulator foundation

### 0.1 Discrete-event simulator skeleton

**Goal:** Build the base engine everyone else extends.

**Technical detail:** Model requests, tasks, devices, queues, transfers, and completion callbacks.

**Build steps:**

```text
1. Create Python package: simlab/
2. Implement Request, Task, Device, Link, Scheduler, MetricSink.
3. Use SimPy env.process(...) for each device worker.
4. Emit structured JSONL events for every submit/start/finish/drop.
5. Add deterministic random seed support.
```

**Measure:**

```text
simulated time
wall-clock simulation speed
requests/sec simulated
event count
reproducibility with fixed seed
```

**Output:** `simlab run configs/basic_cpu_gpu.yaml`.

---

### 0.2 Unified metric schema

**Goal:** Every experiment produces comparable output.

**Technical detail:** One JSONL event stream plus one run summary.

**Build steps:**

```text
1. Define event types: request_submit, task_start, transfer_start, task_done, request_done.
2. Define run metadata: policy, seed, workload, devices, links.
3. Add p50/p95/p99 latency calculation.
4. Add throughput, utilization, queue depth, energy estimate.
```

**Measure:**

```text
p50/p95/p99 end-to-end latency
time-to-first-token equivalent
device utilization
queue wait
transfer wait
energy per request
deadline miss rate
```

**Output:** `metrics/run.json`, `metrics/events.jsonl`.

---

### 0.3 Timeline viewer

**Goal:** Make results inspectable without heavy tooling.

**Technical detail:** Convert JSONL into Chrome trace format or simple HTML Gantt chart.

**Build steps:**

```text
1. Parse event stream.
2. Group by request_id and device_id.
3. Render task bars: CPU, GPU, NPU, FPGA, link.
4. Color by stage: preprocess, transfer, infer, postprocess.
```

**Measure:**

```text
visual idle gaps
overlap efficiency
critical path per request
scheduler-induced stalls
```

**Output:** `timeline.html`.

---

## 1. Workload model projects

### 1.1 Synthetic inference request generator

**Goal:** Generate controlled fake inference workloads.

**Technical detail:** Requests have arrival time, input size, model type, deadline, priority, and DAG.

**Build steps:**

```text
1. Implement Poisson arrivals.
2. Implement burst arrivals.
3. Implement trace-file arrivals.
4. Add request classes: tiny, small, medium, long.
5. Add optional deadlines and priorities.
```

**Measure:**

```text
scheduler stability under burst
latency under load
drop/deadline miss rate
```

---

### 1.2 Token-streaming workload simulator

**Goal:** Simulate LLM-like streaming behavior without an LLM.

**Technical detail:** Split request into prefill and decode. Prefill is large parallel work; decode is many small sequential steps.

**Build steps:**

```text
1. Model prefill as one heavy task.
2. Model decode as N small dependent tasks.
3. Add first-token event.
4. Add per-token generation interval.
5. Add cancellation support.
```

**Measure:**

```text
time to first token
tokens/sec
tail latency
wasted work after cancellation
```

---

### 1.3 Multimodal pipeline workload

**Goal:** Simulate camera/audio/text pipelines.

**Technical detail:** Request DAG:

```text
capture -> preprocess -> encode -> infer -> decode -> postprocess
```

**Build steps:**

```text
1. Define DAG format in YAML.
2. Implement dependency scheduler.
3. Add per-stage device compatibility.
4. Allow stages to run on CPU, simulated GPU, NPU, or FPGA.
```

**Measure:**

```text
critical path
stage bottleneck
device idle time
pipeline throughput
```

---

### 1.4 Real trace importer

**Goal:** Replay logs from real applications later.

**Technical detail:** Start with CSV/JSON input; later map real CPU/GPU/M5Stack logs into the same format.

**Build steps:**

```text
1. Define trace input schema.
2. Import arrival_time, stage_name, duration, bytes_in, bytes_out.
3. Replay with exact or scaled timing.
4. Add trace validation.
```

**Measure:**

```text
replay determinism
fit to original trace
sensitivity to scaled durations
```

---

## 2. Device model projects

### 2.1 CPU model

**Goal:** Simulate a host CPU with cores and contention.

**Technical detail:** Model CPU as N workers with optional slowdown under oversubscription.

**Build steps:**

```text
1. Add CPUDevice(cores=N).
2. Add task duration = base_cycles / effective_freq.
3. Add cache-warm/cold multiplier.
4. Add context-switch overhead.
```

**Measure:**

```text
CPU utilization
queue wait
oversubscription penalty
preprocess/postprocess bottlenecks
```

---

### 2.2 Discrete GPU model

**Goal:** Simulate PCIe-attached GPU behavior.

**Technical detail:** Separate host memory, device memory, PCIe link, kernel launch overhead, compute throughput.

**Build steps:**

```text
1. Add DeviceMemory capacity.
2. Add Link CPU<->GPU with bandwidth and latency.
3. Add transfer tasks.
4. Add kernel launch overhead.
5. Add stream count.
```

**Measure:**

```text
copy bytes
copy/computation overlap
GPU utilization
launch overhead fraction
VRAM pressure
```

---

### 2.3 Unified-memory GPU model

**Goal:** Simulate Apple/Jetson/Grace-like shared-memory behavior at a high level.

**Technical detail:** No explicit copy required, but add page migration, contention, and lower remote-access bandwidth.

**Build steps:**

```text
1. Add MemoryRegion with residency: CPU, GPU, shared.
2. Add page fault cost.
3. Add migration policy.
4. Add shared-bandwidth contention model.
```

**Measure:**

```text
page migrations
remote access penalty
effective bandwidth
placement policy quality
```

---

### 2.4 Tiny edge accelerator model

**Goal:** Simulate M5Stack/Hailo/Coral-like constraints before using hardware.

**Technical detail:** Static graph, limited memory, limited op support, high setup overhead, low power.

**Build steps:**

```text
1. Add supported_ops list.
2. Add compile/load cost.
3. Add small memory limit.
4. Add low transfer bandwidth.
5. Add batch_size=1 default.
```

**Measure:**

```text
unsupported-op fallback rate
CPU fallback cost
end-to-end latency
energy estimate
setup overhead fraction
```

---

### 2.5 FPGA/spatial pipeline model

**Goal:** Simulate deterministic pipeline accelerators.

**Technical detail:** Model FPGA as pipeline stages with initiation interval, latency, and reconfiguration cost.

**Build steps:**

```text
1. Define PipelineStage(latency, initiation_interval).
2. Add stream input/output buffers.
3. Add bitstream/reconfiguration penalty.
4. Add fixed-point precision mode.
```

**Measure:**

```text
throughput after pipeline fill
latency jitter
buffer occupancy
reconfiguration amortization
```

---

### 2.6 Remote accelerator model

**Goal:** Simulate sending work to a networked inference device.

**Technical detail:** Device behind network link; include serialization, RTT, queueing, and service time.

**Build steps:**

```text
1. Add NetworkLink(latency, bandwidth, jitter).
2. Add remote device queue.
3. Add timeout and retry behavior.
4. Add failure injection.
```

**Measure:**

```text
network overhead
retry amplification
tail latency
local-vs-remote break-even point
```

---

## 3. Scheduler policy projects

### 3.1 Baseline policies

**Goal:** Establish reference policies.

**Policies to implement:**

```text
always_cpu
always_gpu
round_robin
shortest_queue
least_loaded
earliest_deadline_first
static_rule_table
```

**Build steps:**

```text
1. Implement Scheduler interface.
2. Add one policy per file.
3. Run all policies against the same workload seed.
4. Generate comparison table.
```

**Measure:**

```text
throughput
p95/p99 latency
deadline misses
device utilization
energy/request
```

---

### 3.2 Cost-model scheduler

**Goal:** Route tasks based on predicted completion time.

**Technical detail:**

```text
score(device) =
  queue_wait
+ transfer_time
+ compute_time
+ launch_overhead
+ penalty_for_memory_pressure
```

**Build steps:**

```text
1. Implement per-device latency estimator.
2. Add link cost estimator.
3. Add online calibration from observed completions.
4. Compare against baseline policies.
```

**Measure:**

```text
prediction error
regret versus oracle
latency improvement
bad-routing rate
```

---

### 3.3 Oracle scheduler

**Goal:** Compute the best possible assignment under perfect knowledge.

**Technical detail:** For small workloads, brute-force or dynamic-programming assignment.

**Build steps:**

```text
1. Restrict to small request windows.
2. Exhaustively evaluate device assignments.
3. Produce lower-bound latency/throughput.
4. Compare real policies to oracle.
```

**Measure:**

```text
policy regret
oracle gap
cases where heuristic fails
```

---

### 3.4 Deadline-aware scheduler

**Goal:** Optimize for real-time-ish workloads.

**Technical detail:** Tasks have deadlines and degradation options.

**Build steps:**

```text
1. Add deadlines to request generator.
2. Add estimated slack = deadline - predicted_finish.
3. Add degraded execution modes.
4. Drop or downgrade requests when hopeless.
```

**Measure:**

```text
deadline miss rate
useful work ratio
degradation rate
tail latency
```

---

### 3.5 Multi-tenant scheduler

**Goal:** Simulate multiple users/models competing for devices.

**Technical detail:** Add tenant\_id, priority, quota, and fairness objective.

**Build steps:**

```text
1. Add tenant metadata.
2. Implement weighted fair queueing.
3. Add quota enforcement.
4. Add noisy-neighbor workload.
```

**Measure:**

```text
per-tenant p95 latency
fairness index
quota violation count
throughput loss from isolation
```

---

### 3.6 Bandit scheduler

**Goal:** Test simple online learning without full RL.

**Technical detail:** Use epsilon-greedy or UCB to choose device/policy variant.

**Build steps:**

```text
1. Define reward = -latency - energy_penalty - miss_penalty.
2. Implement epsilon-greedy.
3. Implement UCB.
4. Run under changing workloads.
```

**Measure:**

```text
adaptation time
cumulative regret
stability under non-stationary load
```

---

## 4. Memory and transfer experiments

### 4.1 Copy-vs-compute break-even

**Goal:** Find when offload is worth it.

**Technical detail:** Sweep input size, output size, compute cost, and link bandwidth.

**Build steps:**

```text
1. Generate single-stage tasks.
2. Sweep bytes_in, bytes_out, flops.
3. Compare CPU-only vs GPU-offload.
4. Plot break-even boundary.
```

**Measure:**

```text
minimum arithmetic intensity for offload
copy overhead percentage
device choice boundary
```

---

### 4.2 Pinned-buffer pool simulator

**Goal:** Study memory pool sizing.

**Technical detail:** Simulate pinned buffers as scarce resources.

**Build steps:**

```text
1. Add BufferPool(size, chunk_size).
2. Require buffers for transfers.
3. Add allocation fallback penalty.
4. Sweep pool size.
```

**Measure:**

```text
buffer wait time
allocation fallback rate
throughput versus pool size
```

---

### 4.3 Cache residency simulator

**Goal:** Study keeping model chunks or KV cache on device.

**Technical detail:** Model device memory as LRU/LFU cache.

**Build steps:**

```text
1. Add model_id and working_set_size.
2. Add DeviceCache with capacity.
3. Penalize cache misses with transfer/load time.
4. Compare LRU, LFU, pinned hot set.
```

**Measure:**

```text
cache hit rate
eviction cost
latency by model popularity
VRAM pressure
```

---

### 4.4 KV-cache placement simulator

**Goal:** Simulate LLM serving memory placement.

**Technical detail:** Prefill creates KV state; decode repeatedly accesses it.

**Build steps:**

```text
1. Add per-request KV size.
2. Model KV in CPU memory, GPU memory, or paged memory.
3. Add decode penalty for remote KV.
4. Add eviction policy.
```

**Measure:**

```text
tokens/sec
time to first token
KV hit/miss
memory capacity failure
```

---

## 5. Batching and queueing experiments

### 5.1 Dynamic batching

**Goal:** Find latency/throughput tradeoffs.

**Technical detail:** Batch requests waiting for the same model/stage.

**Build steps:**

```text
1. Add max_batch_size.
2. Add max_wait_ms.
3. Model batch speedup curve.
4. Sweep batch parameters.
```

**Measure:**

```text
throughput
p95 latency
batch fill rate
latency added by waiting
```

---

### 5.2 Continuous batching for token decode

**Goal:** Simulate LLM serving scheduler behavior.

**Technical detail:** New decode requests can join active batch between token steps.

**Build steps:**

```text
1. Represent each request as prefill + decode loop.
2. Maintain active decode set.
3. Add max active sequences.
4. Support request completion and cancellation.
```

**Measure:**

```text
tokens/sec
inter-token latency
active sequence count
fairness across long/short requests
```

---

### 5.3 Microbatch pipeline simulator

**Goal:** Study splitting large work into pipeline chunks.

**Technical detail:** Break one request into chunks that flow through CPU/GPU/accelerator stages.

**Build steps:**

```text
1. Add chunking strategy.
2. Add pipeline stages.
3. Simulate overlap.
4. Sweep chunk size.
```

**Measure:**

```text
pipeline utilization
latency versus throughput
buffer memory
optimal chunk size
```

---

## 6. Edge and embedded-style experiments

### 6.1 Tiny accelerator fallback experiment

**Goal:** Model what happens when an edge accelerator cannot run all ops.

**Technical detail:** Unsupported ops fall back to CPU.

**Build steps:**

```text
1. Define model as op sequence.
2. Define accelerator supported_ops.
3. Partition graph CPU/accelerator.
4. Add transfer/setup cost between partitions.
```

**Measure:**

```text
accelerated percentage
fallback penalty
partition count
latency versus CPU-only
```

---

### 6.2 Sensor-to-action latency simulator

**Goal:** Simulate robotics/control workloads.

**Technical detail:**

```text
sensor_frame -> preprocess -> inference -> decision -> actuator
```

**Build steps:**

```text
1. Generate periodic sensor frames.
2. Add frame dropping policy.
3. Add actuator deadline.
4. Compare CPU, edge accelerator, remote accelerator.
```

**Measure:**

```text
sensor-to-action latency
missed control deadlines
frame drop rate
jitter
```

---

### 6.3 Always-on power budget simulator

**Goal:** Study duty cycling.

**Technical detail:** Device can sleep, wake, infer, cool down.

**Build steps:**

```text
1. Add power states: sleep, idle, active, thermal_throttle.
2. Add wake latency.
3. Add battery capacity.
4. Simulate 24-hour workload.
```

**Measure:**

```text
battery life
wake penalty
missed events
energy per useful inference
```

---

### 6.4 Wake-word cascade simulator

**Goal:** Simulate cheap trigger → expensive inference.

**Technical detail:** Low-power detector filters events before full model.

**Build steps:**

```text
1. Add detector with false positive/false negative rates.
2. Add expensive model behind detector.
3. Sweep detector threshold.
4. Add user-visible miss penalty.
```

**Measure:**

```text
expensive inference avoided
false wakeups
missed true events
energy/request
```

---

## 7. FPGA-style experiments

### 7.1 Streaming pipeline versus batch accelerator

**Goal:** Compare FPGA-like streaming against GPU-like batching.

**Technical detail:** FPGA has deterministic pipeline; GPU has launch overhead but high batch throughput.

**Build steps:**

```text
1. Implement FPGA pipeline model.
2. Implement GPU batch model.
3. Feed same workload.
4. Sweep frame size and arrival rate.
```

**Measure:**

```text
latency at batch_size=1
throughput at high load
jitter
buffer occupancy
```

---

### 7.2 Reconfiguration penalty experiment

**Goal:** Study when changing FPGA bitstreams is worth it.

**Technical detail:** Different models require different bitstreams.

**Build steps:**

```text
1. Add model_id to requests.
2. Add current_bitstream state.
3. Add reconfiguration_time.
4. Compare policies: switch immediately, batch by model, never switch.
```

**Measure:**

```text
reconfiguration overhead
latency per model
throughput loss
model starvation
```

---

### 7.3 Custom precision experiment

**Goal:** Simulate precision/accuracy/latency tradeoff.

**Technical detail:** Each task can run in fp32, fp16, int8, int4, or custom fixed point.

**Build steps:**

```text
1. Add precision modes.
2. Assign latency and energy multiplier per precision.
3. Add accuracy_loss estimate.
4. Scheduler chooses precision under deadline/accuracy constraints.
```

**Measure:**

```text
accuracy-latency Pareto curve
energy saved
deadline miss rate
precision selection frequency
```

---

## 8. Monitoring and scripting projects

### 8.1 eBPF-style simulated hooks

**Goal:** Prototype the monitoring API before real eBPF/USDT.

**Technical detail:** The simulator emits semantic probes equivalent to future runtime hooks.

**Build steps:**

```text
1. Define probe names: scheduler_decision, transfer_submit, kernel_submit, token_emit.
2. Add hook callback interface.
3. Write scripts that subscribe to hooks.
4. Aggregate counters/histograms in memory.
```

**Measure:**

```text
hook overhead in simulator wall time
event volume
aggregation correctness
lost-event simulation
```

---

### 8.2 Policy scripting engine

**Goal:** Allow teams to write scheduling policies quickly.

**Technical detail:** Policy plugins are Python files loaded dynamically.

**Build steps:**

```text
1. Define Policy.choose(task, state) API.
2. Load policies by module path.
3. Sandbox inputs to read-only state.
4. Save policy decisions to trace.
```

**Measure:**

```text
policy runtime overhead
decision quality
number of features used
repeatability
```

---

### 8.3 Online dashboard

**Goal:** Watch simulations while they run.

**Technical detail:** Stream metrics to a small web server.

**Build steps:**

```text
1. Emit metrics over local websocket or file tail.
2. Display queue depth, utilization, p95 latency.
3. Add run comparison view.
4. Add export to CSV.
```

**Measure:**

```text
dashboard update rate
metrics lag
operator ability to spot bottlenecks
```

---

### 8.4 Alerting experiment

**Goal:** Test automated detection of bad scheduler behavior.

**Technical detail:** Rules over metric streams.

**Build steps:**

```text
1. Define alerts: queue_exploding, gpu_idle_cpu_backlog, deadline_miss_spike.
2. Add alert manager.
3. Inject workload changes.
4. Verify alerts fire.
```

**Measure:**

```text
time to detect
false positives
false negatives
alert usefulness
```

---

## 9. Calibration and validation projects

### 9.1 Microbenchmark table generator

**Goal:** Produce fake-but-controlled device profiles now; replace with real measured values later.

**Technical detail:** YAML device profiles.

```yaml
device_profiles:
  cpu_8core:
    launch_us: 5
    bandwidth_gbps: 50
    memory_mb: 32768
  fake_rtx:
    launch_us: 25
    h2d_gbps: 24
    d2h_gbps: 24
    memory_mb: 12288
  fake_tiny_accel:
    launch_us: 300
    h2d_gbps: 0.05
    memory_mb: 512
```

**Build steps:**

```text
1. Define profile schema.
2. Add profile loader.
3. Add profile sweeper.
4. Generate synthetic profile families.
```

**Measure:**

```text
sensitivity of policies to profile errors
which hardware parameter dominates outcome
```

---

### 9.2 Sensitivity-analysis runner

**Goal:** Identify which assumptions matter.

**Technical detail:** Sweep one variable at a time and random combinations.

**Build steps:**

```text
1. Add parameter sweep config.
2. Run N seeds per config.
3. Compute confidence intervals.
4. Rank parameters by impact.
```

**Measure:**

```text
latency sensitivity
throughput sensitivity
policy ranking stability
```

---

### 9.3 Trace-to-sim fitter

**Goal:** Later, take real measurements and fit simulator parameters.

**Technical detail:** Optimize simulated durations to match observed traces.

**Build steps:**

```text
1. Accept measured trace file.
2. Define loss function between measured and simulated timings.
3. Fit launch/copy/compute parameters.
4. Report fit error.
```

**Measure:**

```text
mean absolute percentage error
p95 error
parameter stability across runs
```

---

## 10. “Study” projects for the team

These are useful if you want short research reports, not only code.

### 10.1 Policy failure catalog

**Deliverable:** A document with scenarios where each policy fails.

**Steps:**

```text
1. Run all baseline policies.
2. Identify worst 10 traces per policy.
3. Screenshot timelines.
4. Explain failure mode.
```

**Measure:**

```text
number of distinct failure modes
reproducible config for each
```

---

### 10.2 Offload decision boundary report

**Deliverable:** A chart showing when CPU, GPU, edge accelerator, or FPGA wins.

**Steps:**

```text
1. Sweep compute size and transfer size.
2. Run all device types.
3. Plot winning device region.
4. Summarize simple decision rules.
```

**Measure:**

```text
boundary stability
mistake rate of simple heuristic
```

---

### 10.3 Edge cascade report

**Deliverable:** Report on wake-word / trigger / expensive model cascades.

**Steps:**

```text
1. Simulate low-power trigger.
2. Sweep false positive and false negative rates.
3. Measure energy and missed events.
4. Recommend threshold policy.
```

**Measure:**

```text
energy saved
missed events
false activation rate
```

---

# Suggested team split

## Team A: Simulator core

Owns:

```text
0.1 simulator skeleton
0.2 metric schema
0.3 timeline viewer
1.1 workload generator
```

Success criterion: other teams can add devices and policies without changing core.

---

## Team B: Device models

Owns:

```text
2.1 CPU model
2.2 discrete GPU model
2.3 unified-memory GPU model
2.4 tiny edge accelerator model
2.5 FPGA model
2.6 remote accelerator model
```

Success criterion: all devices implement the same interface and can run the same workload.

---

## Team C: Scheduler policies

Owns:

```text
3.1 baseline policies
3.2 cost-model scheduler
3.3 oracle scheduler
3.4 deadline-aware scheduler
3.5 multi-tenant scheduler
3.6 bandit scheduler
```

Success criterion: one command compares all policies across all workloads.

---

## Team D: Memory, batching, LLM-like workloads

Owns:

```text
1.2 token-streaming workload
4.1 copy-vs-compute break-even
4.3 cache residency
4.4 KV-cache placement
5.1 dynamic batching
5.2 continuous batching
```

Success criterion: produces TTFT/tokens/sec-style metrics without requiring a real model.

---

## Team E: Observability and dashboard

Owns:

```text
8.1 simulated hooks
8.2 policy scripting engine
8.3 online dashboard
8.4 alerting experiment
```

Success criterion: every simulation emits useful trace/metric artifacts automatically.

---

## Team F: Reports and study harness

Owns:

```text
9.1 profile generator
9.2 sensitivity runner
9.3 trace-to-sim fitter
10.1 policy failure catalog
10.2 offload boundary report
10.3 edge cascade report
```

Success criterion: produces decision charts and summaries you can use to choose real hardware experiments.

# Minimum viable sprint outcome

By the end of this simulation sprint, you want this command to work:

```bash
simlab sweep \
  --workloads workloads/*.yaml \
  --devices profiles/*.yaml \
  --policies policies/*.py \
  --out runs/2026-06-sim-sprint
```

And produce:

```text
runs/
  summary.csv
  policy_comparison.html
  timelines/
  traces/
  charts/
  failure_cases/
```

# The most valuable first 12 projects

Prioritize these:

```text
1. Discrete-event simulator skeleton
2. Unified metric schema
3. Timeline viewer
4. Synthetic inference workload generator
5. CPU model
6. Discrete GPU model
7. Tiny edge accelerator model
8. FPGA pipeline model
9. Baseline scheduler policies
10. Cost-model scheduler
11. Copy-vs-compute break-even sweep
12. Dynamic batching simulator
```

That gives you a working laboratory before hardware. The M5Stack sprint then becomes calibration: measure real latency, power, supported ops, load times, and replace the fake tiny-accelerator profile with real numbers.


#### You:
<time datetime="2026-06-30T17:32:27.912Z" title="6/30/2026, 10:32:27 AM">10:32 AM</time>

Think of tools to assist the entire process too, the entire research process, think organizing and creating projects and managing results and also data science tools 

#### ChatGPT:
<time datetime="2026-06-30T17:32:29.358Z" title="6/30/2026, 10:32:29 AM">10:32 AM</time>

I’ll broaden this from simulation code to the operating system around the research: project intake, experiment registry, reproducible runs, result storage, dashboards, analysis notebooks, and handoff workflows.

Yes. Treat this as a **research factory**, not only a simulator. You want tooling that turns vague ideas into runnable experiments, captures every result, compares policies, and produces handoff artifacts.

Below is a tool/project backlog for the team.

# Recommended research stack

Use a small, boring core:

```text
GitHub / GitLab        project tracking, PRs, issues
Python + SimPy         simulation
Hydra                  configs and sweeps
MLflow or W&B          run tracking
DVC                    data/result versioning
Parquet + DuckDB       result lake
Polars                 fast dataframe analysis
Jupyter + Papermill    parameterized notebooks
Quarto                 reports, experiment writeups, docs
```

Hydra is useful because it supports multi-run sweeps from config/CLI. MLflow Tracking is designed around logging runs, parameters, metrics, and artifacts. W\&B Artifacts can version datasets and outputs from runs. DVC gives a Git-like workflow for data, models, and experiments. DuckDB works well as a lightweight analytics layer over Parquet files, and Polars gives fast lazy dataframe workflows over structured data. Papermill lets you parameterize and execute notebooks, while Quarto is a good publishing layer for technical reports and dashboards. ([hydra.cc](https://hydra.cc/docs/tutorials/basic/running_your_app/multi-run/?utm_source=chatgpt.com), [MLflow AI Platform](https://mlflow.org/docs/latest/ml/tracking/tracking-api/?utm_source=chatgpt.com), [Weights & Biases](https://docs.wandb.ai/models/artifacts?utm_source=chatgpt.com), [DVC](https://dvc.org/?utm_source=chatgpt.com), [DuckDB](https://duckdb.org/docs/current/data/parquet/overview.html?utm_source=chatgpt.com), [docs.pola.rs](https://docs.pola.rs/user-guide/io/parquet/?utm_source=chatgpt.com), [papermill.readthedocs.io](https://papermill.readthedocs.io/?utm_source=chatgpt.com), [Quarto](https://quarto.org/?utm_source=chatgpt.com))

---

# 1. Project creation and assignment tools

## 1.1 Experiment card generator

**Purpose:** Turn an idea into a standardized project brief.

**Build:**

```text
simlab new-experiment "copy-vs-compute-break-even"
```

It creates:

```text
experiments/023_copy_vs_compute/
  README.md
  config.yaml
  owner.md
  hypothesis.md
  run.sh
  analyze.ipynb
  report.qmd
```

**Experiment card fields:**

```yaml
title: Copy-vs-compute break-even
owner: Team B
hypothesis: GPU offload wins only above a compute/byte threshold.
devices:
  - cpu_8core
  - fake_pcie_gpu
metrics:
  - p95_latency
  - throughput
  - transfer_fraction
success_criteria:
  - produce boundary plot
  - compare at least 5 device profiles
```

**Measure the tool:**

```text
time from idea to runnable experiment
number of experiments created
number with owner, hypothesis, metrics, success criteria
```

---

## 1.2 Research backlog compiler

**Purpose:** Maintain one canonical backlog in YAML and generate GitHub/GitLab issues.

**Build:**

```text
researchctl sync-issues backlog.yaml
```

**Backlog item format:**

```yaml
- id: SIM-041
  title: Dynamic batching simulator
  team: Scheduler
  priority: P0
  inputs:
    - workload/token_streaming.yaml
  outputs:
    - charts/batch_latency_tradeoff.png
  tags:
    - batching
    - llm
    - simulation
```

**Useful features:**

```text
auto-create issue
auto-assign owner
link to experiment directory
status sync: planned / running / blocked / done
```

---

## 1.3 Hypothesis registry

**Purpose:** Prevent random experiments. Every run should test a named claim.

**Build:**

```text
hypotheses.yaml
```

Example:

```yaml
H-007:
  claim: Dynamic batching improves throughput by at least 2x before p95 latency doubles.
  related_experiments:
    - 034_dynamic_batching
  decision_needed: choose default batching policy
  status: open
```

**Measure:**

```text
hypotheses opened
hypotheses resolved
experiments per hypothesis
unattached experiments
```

---

## 1.4 Decision log / RFC generator

**Purpose:** Record why the team chose one simulator design, scheduler, or metric.

**Build:**

```text
researchctl new-rfc "Use Parquet+DuckDB for result lake"
```

Template:

```text
Context
Options considered
Decision
Consequences
Reversal condition
Links to runs
```

This is important because the sprint will generate many plausible but conflicting conclusions.

---

# 2. Experiment execution tools

## 2.1 Unified run CLI

**Purpose:** One command to run every experiment.

```bash
simlab run experiments/023_copy_vs_compute/config.yaml
```

Should automatically:

```text
validate config
create run_id
save git commit hash
save environment info
run simulation
write events.jsonl
write summary.json
write artifacts
register run
```

**Run metadata:**

```json
{
  "run_id": "2026-06-30_023_001",
  "experiment_id": "023_copy_vs_compute",
  "git_commit": "...",
  "seed": 1234,
  "policy": "cost_model_v1",
  "device_profile": "fake_pcie_gpu.yaml"
}
```

---

## 2.2 Sweep runner

**Purpose:** Run parameter grids.

Use Hydra for this layer, because it supports multirun sweeps over config parameters. ([hydra.cc](https://hydra.cc/docs/tutorials/basic/running_your_app/multi-run/?utm_source=chatgpt.com))

Example:

```bash
simlab sweep \
  workload=burst,poisson,token_stream \
  policy=always_cpu,cost_model,deadline_aware \
  device=fake_gpu,tiny_accel,fpga_pipeline \
  seed=1,2,3,4,5
```

**Outputs:**

```text
runs/
  2026-06-30_sweep_001/
    manifest.json
    summaries.parquet
    events/
    charts/
```

**Measure:**

```text
runs completed
runs failed
reproducibility rate
coverage of parameter space
```

---

## 2.3 Run manifest and artifact index

**Purpose:** Make every run findable.

**Build a local SQLite or DuckDB index:**

```sql
runs(
  run_id,
  experiment_id,
  policy,
  workload,
  device_profile,
  seed,
  status,
  started_at,
  duration_s,
  git_commit
)

metrics(
  run_id,
  metric_name,
  value
)

artifacts(
  run_id,
  artifact_type,
  path
)
```

DuckDB is a good fit because it can query Parquet directly and efficiently, including filter/projection pushdown. ([DuckDB](https://duckdb.org/docs/current/data/parquet/overview.html?utm_source=chatgpt.com))

---

## 2.4 Reproducibility checker

**Purpose:** Re-run an old experiment and verify results match within tolerance.

```bash
simlab reproduce runs/2026-06-30_023_001
```

Checks:

```text
same config
same git commit or known diff
same seed
same metrics within tolerance
same event count
same ordering where deterministic
```

**Measure:**

```text
reproducible runs %
metric drift
config drift
environment drift
```

---

# 3. Result storage and data science tools

## 3.1 Result lake

**Purpose:** Store simulation results as queryable data, not loose JSON blobs.

Recommended layout:

```text
results/
  runs.parquet
  metrics.parquet
  events/
    experiment_id=023/
      date=2026-06-30/
        events.parquet
  artifacts/
    timelines/
    charts/
    reports/
```

**Why:** Parquet gives compact columnar storage; DuckDB can query it directly, and Polars can scan Parquet lazily for analysis. ([DuckDB](https://duckdb.org/docs/current/data/parquet/overview.html?utm_source=chatgpt.com), [docs.pola.rs](https://docs.pola.rs/user-guide/io/parquet/?utm_source=chatgpt.com))

Example query:

```sql
SELECT
  policy,
  device_profile,
  percentile_cont(0.95) WITHIN GROUP (ORDER BY latency_ms) AS p95
FROM events
WHERE event_type = 'request_done'
GROUP BY policy, device_profile
ORDER BY p95;
```

---

## 3.2 Analysis dataframe library

**Purpose:** Fast post-processing.

Use **Polars** for large JSONL/Parquet result processing. Its docs expose lazy/eager dataframe APIs, and its Parquet scan mode delays execution through `LazyFrame`, which is useful for large sweeps. ([docs.pola.rs](https://docs.pola.rs/api/python/stable/reference/index.html?utm_source=chatgpt.com), [docs.pola.rs](https://docs.pola.rs/user-guide/io/parquet/?utm_source=chatgpt.com))

Useful analysis scripts:

```text
analyze_latency.py
analyze_utilization.py
analyze_queue_depth.py
analyze_policy_regret.py
analyze_sensitivity.py
```

---

## 3.3 Standard metric calculators

**Purpose:** Avoid each team computing p95 differently.

Build one library:

```python
metrics.latency(events)
metrics.utilization(events)
metrics.queue_depth(events)
metrics.energy(events)
metrics.regret(policy, oracle)
metrics.deadline_miss(events)
```

Include:

```text
p50 / p90 / p95 / p99
mean
standard deviation
confidence interval
seed-to-seed variance
throughput
simulated utilization
wall-clock simulator cost
```

---

## 3.4 Run comparison tool

**Purpose:** Compare two or more runs.

```bash
simlab compare run_a run_b
```

Outputs:

```text
metric delta table
latency CDF overlay
utilization comparison
timeline diff
changed config fields
changed code commit
```

This is one of the highest-leverage tools. It stops “looks faster” arguments.

---

## 3.5 Leaderboard generator

**Purpose:** Rank policies per workload/device.

Example:

```text
workload: token_streaming_burst
device: cpu + fake_pcie_gpu

Rank | Policy          | p95 latency | throughput | energy/request | misses
1    | cost_model_v2   | 83 ms       | 121 req/s   | 1.2 J          | 0.4%
2    | dynamic_batch   | 91 ms       | 180 req/s   | 0.9 J          | 3.2%
3    | always_gpu      | 120 ms      | 140 req/s   | 1.5 J          | 4.9%
```

Add filters:

```text
best p95
best throughput
best energy
best deadline miss rate
best under burst load
```

---

# 4. Tracking and experiment registry

## 4.1 MLflow or W\&B integration

**Purpose:** Give the team a web UI for runs.

Use **MLflow** if you want a self-hosted open-source default. MLflow Tracking is built for recording experiment runs, parameters, metrics, and artifacts. ([MLflow AI Platform](https://mlflow.org/docs/latest/ml/tracking/tracking-api/?utm_source=chatgpt.com))

Use **W\&B** if you want stronger hosted dashboards/reports/artifacts. W\&B Artifacts are designed to track and version datasets and outputs associated with runs. ([Weights & Biases](https://docs.wandb.ai/models/artifacts?utm_source=chatgpt.com))

Track:

```text
policy name
device profile
workload profile
seed
p95 latency
throughput
deadline miss rate
energy estimate
timeline artifact
report artifact
```

---

## 4.2 DVC for datasets and generated traces

**Purpose:** Version large workload traces and result sets without putting them directly in Git.

DVC is designed as a Git-like version-control system for data science and machine-learning projects. ([DVC](https://dvc.org/?utm_source=chatgpt.com))

Use it for:

```text
synthetic workload corpora
real traces later
large sweep outputs
calibration profiles
baseline result snapshots
```

Suggested commands:

```bash
dvc add workloads/generated/
dvc add results/baselines/
git add workloads/generated.dvc results/baselines.dvc
git commit -m "Add baseline workload traces"
```

---

# 5. Monitoring and dashboard tools

## 5.1 Live simulation dashboard

**Purpose:** Watch long sweeps in progress.

Show:

```text
runs completed / failed / pending
current best policy
latency histogram
queue depth
device utilization
estimated time remaining
failure logs
```

Implementation options:

```text
Streamlit for fastest build
FastAPI + websocket + simple frontend for more control
Grafana later if metrics become long-lived
```

---

## 5.2 Timeline browser

**Purpose:** Inspect individual request paths.

Features:

```text
select run
select request_id
show CPU/GPU/NPU/FPGA lanes
show transfer spans
show queue wait
show critical path
show scheduler decision reason
```

This should be built early. Timeline inspection is where scheduler bugs become obvious.

---

## 5.3 Failure-case miner

**Purpose:** Automatically find interesting bad cases.

```bash
simlab mine-failures --metric p99_latency --top 50
```

Find:

```text
highest latency requests
deadline misses
requests with excessive transfers
GPU idle while CPU queue grows
CPU idle while accelerator queue grows
repeated cache evictions
policy decisions with high regret
```

Output:

```text
failure_cases/
  case_001/
    request_trace.json
    timeline.html
    config.yaml
    explanation.md
```

---

## 5.4 Alert rules for research runs

**Purpose:** Catch broken experiments quickly.

Rules:

```yaml
- name: gpu_idle_cpu_backlog
  condition: gpu_util < 0.1 and cpu_queue_depth > 50
- name: event_explosion
  condition: event_count > expected_event_count * 5
- name: no_completed_requests
  condition: completed_requests == 0 after 10s wall time
- name: p99_regression
  condition: p99_latency > baseline_p99 * 1.25
```

---

# 6. Data science and analysis projects

## 6.1 Sensitivity-analysis tool

**Purpose:** Identify which assumptions matter.

```bash
simlab sensitivity \
  --base configs/cost_model.yaml \
  --vary gpu.launch_us=10:500 \
  --vary pcie.bandwidth_gbps=1:64 \
  --vary workload.arrival_rate=1:1000
```

Outputs:

```text
tornado chart
parameter impact ranking
policy ranking stability
break-even thresholds
```

---

## 6.2 Policy regret analyzer

**Purpose:** Compare heuristic policies to oracle.

Inputs:

```text
policy run
oracle run
same workload seed
```

Outputs:

```text
average regret
p95 regret
worst decisions
features associated with bad decisions
```

This gives the scheduler team concrete work.

---

## 6.3 Offload boundary plotter

**Purpose:** Produce clean decision maps.

Axes:

```text
x = input/output bytes
y = compute cost
color = winning device
```

Generate maps for:

```text
CPU vs discrete GPU
CPU vs tiny accelerator
CPU vs FPGA pipeline
discrete GPU vs unified-memory GPU
local accelerator vs remote accelerator
```

---

## 6.4 Pareto frontier tool

**Purpose:** Compare policies across latency, throughput, energy, and deadline misses.

```bash
simlab pareto --metrics p95_latency,throughput,energy_per_request,miss_rate
```

Outputs:

```text
Pareto-efficient policies
dominated policies
tradeoff chart
recommended policy per objective
```

---

## 6.5 Stability analyzer

**Purpose:** Detect policies that only work for one lucky seed.

For each policy:

```text
mean metric
standard deviation
worst seed
best seed
coefficient of variation
confidence interval
```

Decision rule:

```text
Do not accept a policy improvement unless it survives N seeds and at least 2 workloads.
```

---

## 6.6 Causal-ish ablation runner

**Purpose:** Test which feature helped.

Example:

```text
cost_model_v3
  - without transfer term
  - without queue term
  - without memory pressure term
  - without launch overhead term
```

Output:

```text
feature contribution table
failure mode introduced by removing feature
```

---

# 7. Reporting and knowledge tools

## 7.1 Auto-report generator

**Purpose:** Every experiment produces a report.

Use **Quarto** for this. It supports technical publishing from notebooks/markdown and can output HTML, PDF, Word, slides, and more. ([Quarto](https://quarto.org/?utm_source=chatgpt.com))

Report sections:

```text
Hypothesis
Setup
Config
Results
Plots
Failure cases
Decision
Next experiment
```

Command:

```bash
simlab report runs/2026-06-30_sweep_001
```

Output:

```text
reports/023_copy_vs_compute.html
reports/023_copy_vs_compute.pdf
```

---

## 7.2 Parameterized notebook runner

**Purpose:** Run the same notebook for many experiments.

Use **Papermill**, which parameterizes and executes Jupyter notebooks. ([papermill.readthedocs.io](https://papermill.readthedocs.io/?utm_source=chatgpt.com))

Example:

```bash
papermill analysis_template.ipynb \
  reports/run_023.ipynb \
  -p run_id 2026-06-30_023_001
```

Good templates:

```text
latency_analysis.ipynb
offload_boundary.ipynb
scheduler_regret.ipynb
batching_tradeoff.ipynb
failure_case_review.ipynb
```

---

## 7.3 Research wiki generator

**Purpose:** Maintain living documentation.

Generate pages from:

```text
experiments/*/README.md
reports/*.qmd
hypotheses.yaml
decisions/*.md
leaderboards/*.csv
```

Sections:

```text
Current best policies
Known failure modes
Open hypotheses
Hardware assumptions
Simulator assumptions
Calibration plan for next sprint
```

---

## 7.4 “One-page result” generator

**Purpose:** Give you executive summaries.

Template:

```text
Experiment: Dynamic batching
Question: When should we wait to batch?
Result: Max wait of 5-10 ms improved throughput 2.4x with p95 under 100 ms.
Evidence: 240 runs, 6 seeds, 4 workloads.
Failure mode: Burst traffic causes unfairness for short requests.
Decision: Keep dynamic batching, add fairness constraint.
Next: Continuous batching simulation.
```

---

# 8. Quality, CI, and reproducibility tools

## 8.1 Simulation unit tests

Test:

```text
event ordering
queue accounting
resource capacity
deterministic seeds
metric calculators
device model invariants
```

Example invariants:

```text
task_done cannot occur before task_start
request_done requires all dependent tasks done
utilization cannot exceed 100% unless explicitly modeled
memory usage cannot exceed device capacity without fallback
```

---

## 8.2 Golden run tests

**Purpose:** Catch accidental behavior changes.

```text
tests/golden/
  config.yaml
  expected_summary.json
```

CI runs:

```bash
simlab run tests/golden/config.yaml
simlab compare --tolerance 0.001 expected actual
```

---

## 8.3 Config validator

**Purpose:** Reject invalid experiments before they run.

Validate:

```text
device names exist
policy supports workload type
memory capacity non-negative
bandwidth non-negative
seed set
metrics requested exist
```

---

## 8.4 Schema migration tool

**Purpose:** Results will evolve. Do not break old runs.

```bash
simlab migrate-results --from v1 --to v2 results/
```

Maintain:

```text
metrics_schema_v1.json
metrics_schema_v2.json
event_schema_v1.json
event_schema_v2.json
```

---

# 9. Collaboration and management tools

## 9.1 Daily research digest

**Purpose:** Auto-generate status from commits and runs.

Sections:

```text
new experiments
completed sweeps
best new result
regressions
failed runs
blocked issues
decisions needed
```

Could be posted to Slack/email or saved as Markdown.

---

## 9.2 Team ownership board

Track:

```text
experiment owner
reviewer
status
expected artifact
deadline
dependency
```

Simple YAML:

```yaml
teams:
  scheduler:
    owns:
      - 031_cost_model
      - 032_oracle_scheduler
    blocked_by:
      - 004_device_profiles
```

Generate:

```text
board.html
backlog.md
owner_checklist.md
```

---

## 9.3 Review checklist bot

Every PR must answer:

```text
What hypothesis does this address?
What metrics changed?
What new artifact is produced?
Does it affect reproducibility?
Does it change result schema?
Does it include a golden run?
```

---

## 9.4 Artifact completeness checker

Before marking an experiment done, require:

```text
config committed
run manifest exists
summary metrics exist
timeline artifact exists
analysis notebook executed
report generated
decision recorded
```

Command:

```bash
researchctl check-done experiments/023_copy_vs_compute
```

---

# 10. Tools specifically for simulation research

## 10.1 Device profile editor

**Purpose:** Edit fake hardware profiles without touching code.

```yaml
name: fake_m5stack_like_accel
kind: tiny_accelerator
memory_mb: 512
load_model_ms: 800
launch_us: 500
bandwidth_mbps: 50
supported_ops:
  - conv2d_int8
  - matmul_int8
  - embedding
unsupported_op_policy: cpu_fallback
power:
  idle_w: 0.7
  active_w: 3.2
```

Add UI:

```text
clone profile
compare profiles
sweep one profile parameter
export calibration checklist
```

---

## 10.2 Workload designer

**Purpose:** Create workloads visually or via YAML.

Example:

```yaml
name: voice_assistant_like
arrival:
  type: bursty_poisson
  mean_rps: 5
stages:
  - name: audio_preprocess
    ops: cpu_scalar
    bytes_out: 64000
  - name: asr
    ops: tiny_accel_supported
  - name: llm_prefill
    ops: matmul
  - name: llm_decode
    repeat_distribution: lognormal
  - name: tts
    ops: tiny_accel_supported
```

---

## 10.3 Critical-path analyzer

**Purpose:** For each request, determine what actually limited latency.

Labels:

```text
CPU queue limited
GPU compute limited
transfer limited
memory limited
batch wait limited
scheduler mistake
deadline impossible
```

This makes failures actionable.

---

## 10.4 Scheduler explanation logger

**Purpose:** Every policy decision should explain itself.

Example:

```json
{
  "task_id": "r17_prefill",
  "chosen_device": "fake_gpu",
  "scores": {
    "cpu": 42.1,
    "gpu": 18.4,
    "tiny_accel": 90.0
  },
  "reason": "gpu predicted finish time lowest despite transfer cost"
}
```

Later, this maps cleanly to eBPF/USDT-style runtime probes.

---

## 10.5 Synthetic anomaly injector

**Purpose:** Test whether policies and alerts handle bad conditions.

Inject:

```text
device slowdown
link bandwidth collapse
queue burst
memory leak
accelerator unsupported op
thermal throttle
random failure
clock skew
metric loss
```

Measure:

```text
time to recover
policy adaptation
alert detection
graceful degradation
```

---

# 11. Minimum toolchain to build first

Do not build everything. Build this first:

```text
1. simlab run
2. simlab sweep
3. run manifest
4. unified metrics schema
5. Parquet result lake
6. DuckDB query layer
7. timeline viewer
8. leaderboard generator
9. failure-case miner
10. auto-report generator
```

That gives the team a real research loop:

```text
idea
→ experiment card
→ config
→ sweep
→ result lake
→ comparison
→ report
→ decision
→ next experiment
```

# 12. Concrete sprint work packages

## Tooling Team 1: Research CLI

Build:

```text
researchctl new-experiment
researchctl sync-issues
researchctl check-done
researchctl new-rfc
```

Deliverable:

```text
Can create and validate experiment directories.
```

---

## Tooling Team 2: Run infrastructure

Build:

```text
simlab run
simlab sweep
manifest writer
config validator
golden run tester
```

Deliverable:

```text
Can run 100 deterministic simulations and store metadata.
```

---

## Tooling Team 3: Result lake

Build:

```text
JSONL → Parquet converter
DuckDB index
summary.csv generator
query examples
```

Deliverable:

```text
Can query all runs by policy, workload, device, seed, metric.
```

---

## Tooling Team 4: Visualization

Build:

```text
timeline viewer
latency CDF plotter
utilization chart
offload boundary plot
leaderboard HTML
```

Deliverable:

```text
Can inspect why one policy beat another.
```

---

## Tooling Team 5: Analysis notebooks and reports

Build:

```text
Papermill notebook templates
Quarto report templates
one-page result generator
failure-case report generator
```

Deliverable:

```text
Every completed experiment produces a shareable report.
```

---

## Tooling Team 6: Research QA

Build:

```text
schema validator
artifact completeness checker
reproducibility checker
CI golden tests
anomaly injector
```

Deliverable:

```text
Results are reproducible and not silently broken by code changes.
```

# 13. The core data model

Use this everywhere.

```text
Experiment
  id
  hypothesis
  owner
  status
  configs

Run
  run_id
  experiment_id
  git_commit
  seed
  config_hash
  started_at
  status

Event
  run_id
  request_id
  task_id
  timestamp_sim
  event_type
  device
  queue
  bytes
  metadata

Metric
  run_id
  name
  value
  unit
  aggregation

Artifact
  run_id
  type
  path
  description

Decision
  id
  experiment_id
  conclusion
  evidence_runs
  next_action
```

This is the main point: **make the research process itself observable**. The simulator is only one component. The durable asset is the run corpus, comparison tools, failure-case library, and decision log.


#### You:
<time datetime="2026-06-30T17:35:03.163Z" title="6/30/2026, 10:35:03 AM">10:35 AM</time>

They can use the tools above, and could potentially iterate on running / creating / refining / optimizing the experiments above, but also do research in the sources and online, write reports, etc…

#### ChatGPT:
<time datetime="2026-06-30T17:35:05.833Z" title="6/30/2026, 10:35:05 AM">10:35 AM</time>

I’ll add the “research assistant layer”: tools and workflows for agents/people to run experiments, read papers/docs, revise configs, generate reports, and feed results back into the backlog.

Build this as a **closed-loop research system**:

```text
idea
→ hypothesis
→ experiment card
→ implementation
→ sweep
→ result lake
→ analysis
→ report
→ decision
→ next experiment
```

The team can operate in parallel: some people build simulator features, some run sweeps, some mine results, some read papers/docs, some write reports, and some convert conclusions into the next batch of experiments.

## 1. The “research operating system”

Use these core components:

| Layer                  | Tooling                                 | Purpose                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| ---------------------- | --------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Project control        | GitHub/GitLab issues, `researchctl` CLI | Assign work, track hypotheses, enforce done criteria                                                                                                                                                                                                                                                                                                                                                                                                           |
| Configs/sweeps         | Hydra                                   | Run large parameter sweeps from config/CLI; Hydra supports multirun sweeps. ([Hydra](https://hydra.cc/docs/tutorials/basic/running_your_app/multi-run/?utm_source=chatgpt.com))                                                                                                                                                                                                                                                                                |
| Run tracking           | MLflow or W\&B                          | Track run params, metrics, artifacts, comparisons; MLflow Tracking is built around experiments, runs, parameters, metrics, and artifacts. ([MLflow AI Platform](https://mlflow.org/docs/latest/ml/tracking/?utm_source=chatgpt.com), [MLflow AI Platform](https://mlflow.org/docs/latest/ml/tracking/tracking-api/?utm_source=chatgpt.com))                                                                                                                    |
| Data versioning        | DVC                                     | Version generated workloads, traces, baselines, and datasets using a Git-like workflow. ([Data Version Control · DVC](https://doc.dvc.org/?utm_source=chatgpt.com))                                                                                                                                                                                                                                                                                            |
| Result lake            | Parquet + DuckDB + Polars               | Store all runs as queryable data; DuckDB can query Parquet directly, and Polars supports lazy Parquet scans. ([DuckDB](https://duckdb.org/docs/current/data/parquet/overview.html?utm_source=chatgpt.com), [Polars User Guide](https://docs.pola.rs/user-guide/io/parquet/?utm_source=chatgpt.com))                                                                                                                                                            |
| Notebooks              | Jupyter + Papermill                     | Execute the same notebook against many runs; Papermill parameterizes and executes notebooks. ([Papermill](https://papermill.readthedocs.io/?utm_source=chatgpt.com))                                                                                                                                                                                                                                                                                           |
| Reports                | Quarto                                  | Produce reproducible HTML/PDF/Word reports from notebooks/markdown/code. ([Quarto](https://quarto.org/?utm_source=chatgpt.com))                                                                                                                                                                                                                                                                                                                                |
| Literature/source work | Zotero + OpenAlex + Semantic Scholar    | Manage references, discover papers, build annotated source cards. Zotero supports collections/tags, OpenAlex exposes scholarly metadata, and Semantic Scholar exposes paper/citation/search APIs. ([Zotero](https://www.zotero.org/support/collections_and_tags?utm_source=chatgpt.com), [OpenAlex Developers](https://developers.openalex.org/?utm_source=chatgpt.com), [Semantic Scholar](https://api.semanticscholar.org/api-docs/?utm_source=chatgpt.com)) |

---

# 2. New tools to build around the simulator

## A. Research-control tools

### 1. `researchctl new`

Creates a new experiment package.

```bash
researchctl new "gpu-offload-break-even"
```

Creates:

```text
experiments/042_gpu_offload_break_even/
  README.md
  hypothesis.yaml
  config.yaml
  owner.yaml
  run.sh
  analyze.ipynb
  report.qmd
  decision.md
```

Each experiment starts with:

```yaml
id: EXP-042
title: GPU offload break-even
owner: team-scheduler
hypothesis: >
  GPU offload beats CPU only above a compute-per-byte threshold.
success_criteria:
  - produce offload boundary plot
  - compare at least 3 scheduler policies
  - report p50/p95/p99 latency
inputs:
  - profiles/cpu_8core.yaml
  - profiles/fake_pcie_gpu.yaml
outputs:
  - charts/offload_boundary.png
  - reports/EXP-042.html
```

**Measure the tool:** number of experiments with hypothesis, owner, config, metrics, report, decision.

---

### 2. Hypothesis registry

One file:

```yaml
H-001:
  claim: Dynamic batching improves throughput by 2x before p95 latency doubles.
  status: open
  experiments:
    - EXP-031
    - EXP-044
  decision_needed: choose batching default

H-002:
  claim: Tiny accelerators lose to CPU when unsupported-op fallback exceeds 20%.
  status: open
  experiments:
    - EXP-052
```

Build:

```bash
researchctl hypotheses list
researchctl hypotheses unresolved
researchctl hypotheses evidence H-001
```

**Measure:** hypotheses resolved per week, experiments per hypothesis, claims without evidence.

---

### 3. Decision log

Every meaningful result should end in a decision.

```bash
researchctl decide EXP-042
```

Template:

```text
Decision:
Evidence:
Runs:
Failure cases:
Confidence:
What would reverse this decision:
Next experiment:
```

This stops the team from producing charts without conclusions.

---

### 4. Done-checker

```bash
researchctl check-done EXP-042
```

Requires:

```text
hypothesis exists
config exists
runs completed
metrics exported
analysis notebook executed
report rendered
decision recorded
artifacts linked
```

---

## B. Experiment-running tools

### 5. Unified run command

```bash
simlab run experiments/042_gpu_offload_break_even/config.yaml
```

It should automatically record:

```text
run_id
experiment_id
git commit
config hash
random seed
policy
device profile
workload profile
wall-clock runtime
simulated runtime
result path
```

Output:

```text
runs/2026-06-30_EXP-042_001/
  manifest.json
  config.resolved.yaml
  events.jsonl
  summary.json
  timeline.html
  metrics.parquet
```

---

### 6. Sweep runner

```bash
simlab sweep \
  experiment=EXP-042 \
  policy=always_cpu,always_gpu,cost_model,deadline_aware \
  device=fake_gpu,tiny_accel,fpga_pipeline \
  workload=poisson,burst,llm_stream \
  seed=1,2,3,4,5
```

Output:

```text
sweeps/SWEEP-009/
  manifest.json
  runs.parquet
  metrics.parquet
  failures.parquet
  leaderboard.html
```

Use Hydra under the hood for config expansion.

---

### 7. Auto-refinement loop

This is the loop that lets the team iterate.

```bash
simlab optimize EXP-042 --objective p95_latency --budget 200-runs
```

Modes:

```text
grid search
random search
coordinate sweep
Bayesian optimization later
ablation sweep
stress sweep
```

Use it to refine:

```text
batch size
max wait time
device-choice threshold
queue-depth threshold
memory cache size
fallback threshold
deadline slack margin
```

Output:

```text
best_config.yaml
pareto_frontier.csv
optimization_trace.html
```

---

### 8. Regression guard

```bash
simlab regression-check --against baselines/main
```

Flags:

```text
p95 latency > baseline by 10%
deadline misses increased
event schema changed
determinism broken
run failed
artifact missing
```

This keeps the team from improving one experiment while breaking five others.

---

## C. Result-management tools

### 9. Result lake builder

Convert all runs into queryable tables:

```bash
simlab ingest runs/ --out result_lake/
```

Tables:

```text
runs.parquet
events.parquet
metrics.parquet
decisions.parquet
artifacts.parquet
failures.parquet
```

Then query with DuckDB:

```sql
SELECT
  policy,
  workload,
  AVG(p95_latency_ms) AS avg_p95,
  AVG(throughput_rps) AS avg_throughput
FROM metrics
GROUP BY policy, workload
ORDER BY avg_p95;
```

---

### 10. Run comparison

```bash
simlab compare RUN-A RUN-B
```

Output:

```text
changed config fields
metric deltas
latency CDF overlay
utilization comparison
timeline diff
new failure cases
removed failure cases
```

This is critical for refinement. Every optimization should produce a comparison, not just a new number.

---

### 11. Leaderboard

```bash
simlab leaderboard --workload llm_stream --device fake_gpu
```

Ranks policies by:

```text
lowest p95
highest throughput
lowest energy
lowest deadline miss rate
best Pareto position
most stable across seeds
```

---

### 12. Failure-case miner

```bash
simlab mine-failures SWEEP-009
```

Find:

```text
worst p99 requests
deadline misses
GPU idle while CPU queue grows
excessive transfers
cache thrash
unsupported-op fallback storms
batch starvation
policy regret spikes
```

Output per failure:

```text
failure_cases/FC-017/
  timeline.html
  request_trace.json
  policy_decisions.json
  explanation.md
  repro_config.yaml
```

---

## D. Data science tools

### 13. Metric library

One canonical package:

```python
metrics.latency(events)
metrics.throughput(events)
metrics.utilization(events)
metrics.deadline_miss(events)
metrics.energy(events)
metrics.policy_regret(events, oracle_events)
metrics.cache_hit_rate(events)
metrics.transfer_fraction(events)
```

Do not let teams implement their own p95 or utilization logic.

---

### 14. Sensitivity analyzer

```bash
simlab sensitivity EXP-042 \
  --vary gpu.launch_us=5,10,25,50,100,250 \
  --vary pcie.bandwidth_gbps=4,8,16,32,64 \
  --vary workload.arrival_rate=1,5,10,20,50
```

Output:

```text
tornado chart
parameter impact ranking
policy ranking stability
break-even movement
```

This identifies which hardware assumptions actually matter.

---

### 15. Pareto analyzer

```bash
simlab pareto SWEEP-009 \
  --metrics p95_latency,throughput,energy_per_request,deadline_miss_rate
```

Output:

```text
Pareto-efficient policies
dominated policies
tradeoff charts
recommended default per objective
```

---

### 16. Oracle/regret analyzer

For small workloads, run the oracle scheduler and compare heuristics.

```bash
simlab regret --policy cost_model_v2 --oracle oracle_small_window
```

Output:

```text
average regret
p95 regret
worst decisions
features correlated with mistakes
```

This gives the scheduler team concrete fixes.

---

### 17. Ablation runner

```bash
simlab ablate policy=cost_model_v3 \
  -remove transfer_cost \
  -remove queue_wait \
  -remove memory_pressure \
  -remove launch_overhead
```

Output:

```text
feature contribution table
which term mattered most
which workload breaks without each term
```

---

## E. Report-generation tools

### 18. Auto-report generator

```bash
researchctl report EXP-042
```

Produces:

```text
reports/EXP-042.html
reports/EXP-042.pdf
reports/EXP-042.md
```

Report sections:

```text
Question
Hypothesis
Simulator setup
Device profiles
Workloads
Policies compared
Results
Failure cases
Decision
Next experiments
```

Use Quarto for this layer.

---

### 19. One-page result generator

```bash
researchctl onepager EXP-042
```

Example output:

```text
Experiment: GPU offload break-even

Question:
When does simulated GPU offload beat CPU execution?

Result:
Offload wins when compute cost exceeds X and transfer fraction stays below Y.

Evidence:
300 runs, 5 seeds, 3 workloads, 4 policies.

Failure mode:
The cost-model scheduler over-offloads small tasks during burst load.

Decision:
Keep GPU offload for medium/large tasks; add burst-aware queue penalty.

Next:
Run dynamic batching + offload interaction sweep.
```

---

### 20. Weekly synthesis report

```bash
researchctl weekly
```

Sections:

```text
best new result
regressions
resolved hypotheses
unresolved hypotheses
top failure modes
recommended next sprint
open source/paper findings
hardware implications
```

This is useful for you as manager/research lead.

---

# 3. Online/source research workflow

Split online research into structured mini-projects. Do not ask people to “research GPUs” vaguely.

## A. Source card format

Every paper, repo, doc page, or vendor benchmark gets a card:

```yaml
source_id: SRC-018
title: "CUDA Graphs documentation"
type: vendor_doc
url: ...
date_accessed: 2026-06-30
topics:
  - cuda-graphs
  - launch-overhead
claims:
  - CUDA Graphs reduce repeated launch overhead for fixed workloads.
relevance:
  - informs fake_gpu.launch_us model
  - informs graph_execution experiment
confidence: medium
action:
  - add cuda_graph_mode parameter to simulator
```

Store in:

```text
sources/cards/SRC-018.yaml
sources/notes/SRC-018.md
```

---

## B. Literature scout projects

### 21. Scheduler literature scout

**Question:** What routing/scheduling policies exist for heterogeneous inference?

Deliverables:

```text
20 source cards
taxonomy of policies
3 policies to implement
gaps in our simulator
```

Topics:

```text
heterogeneous scheduling
model routing
deadline-aware inference
multi-tenant serving
continuous batching
LLM routing
```

---

### 22. Hardware-model scout

**Question:** What hardware properties must the simulator include?

Deliverables:

```text
device parameter taxonomy
minimum profile schema
recommended fake profiles
source-backed parameter ranges
```

Topics:

```text
PCIe bandwidth
GPU launch overhead
unified memory
edge accelerators
FPGA pipelines
NPU static graph constraints
```

---

### 23. Observability scout

**Question:** What should be measured in real systems later?

Deliverables:

```text
measurement taxonomy
eBPF/USDT probe list
CUPTI/NVML/DCGM metric list
simulated event schema revisions
```

Topics:

```text
queue depth
kernel launch
transfer events
CPU utilization
GPU utilization
memory pressure
power/thermal
```

---

### 24. Edge accelerator scout

**Question:** What failure modes should tiny accelerators simulate?

Deliverables:

```text
supported-op/fallback model
memory limit model
static graph compile/load model
power model
future M5Stack calibration checklist
```

---

## C. Source search tooling

Build:

```bash
researchctl source search "heterogeneous inference scheduling"
researchctl source add URL --experiment EXP-042
researchctl source summarize SRC-018
researchctl source claims SRC-018
researchctl source link SRC-018 H-007
```

Possible backends:

```text
OpenAlex for scholarly metadata
Semantic Scholar for paper/citation search
Zotero for bibliography and collections
manual URL cards for vendor docs/repos/blogs
```

OpenAlex is useful for broad scholarly discovery; Semantic Scholar is useful for paper/citation-oriented workflows; Zotero is useful for organizing, tagging, and sharing the resulting reference library. ([OpenAlex Developers](https://developers.openalex.org/?utm_source=chatgpt.com), [Semantic Scholar](https://api.semanticscholar.org/api-docs/?utm_source=chatgpt.com), [Zotero](https://www.zotero.org/support/collections_and_tags?utm_source=chatgpt.com))

---

# 4. Human/agent roles for the sprint

## 1. Experiment implementer

Takes an experiment card and produces runnable code.

Inputs:

```text
hypothesis.yaml
config.yaml
simulator API
device profiles
```

Outputs:

```text
working experiment
unit tests
golden run
initial results
```

---

## 2. Sweep operator

Runs and monitors sweeps.

Inputs:

```text
experiment configs
parameter ranges
run budget
```

Outputs:

```text
sweep manifest
leaderboard
failed-run list
artifact completeness report
```

---

## 3. Result miner

Finds interesting patterns and failures.

Outputs:

```text
failure cases
regression reports
top charts
recommended next sweeps
```

---

## 4. Literature scout

Searches papers, vendor docs, repos, blogs.

Outputs:

```text
source cards
claim cards
parameter updates
new experiment proposals
```

---

## 5. Report writer

Turns results into decisions.

Outputs:

```text
one-pagers
Quarto reports
decision log entries
weekly synthesis
```

---

## 6. Research lead / reviewer

Approves:

```text
hypotheses
success criteria
policy conclusions
hardware implications
next experiments
```

---

# 5. Closed-loop iteration workflows

## Workflow 1: Experiment refinement loop

```text
1. Pick hypothesis.
2. Run baseline sweep.
3. Mine failure cases.
4. Modify policy or device model.
5. Run focused sweep.
6. Compare old vs new.
7. Report decision.
8. Generate next hypothesis.
```

Command sequence:

```bash
researchctl pick H-007
simlab sweep experiment=EXP-042
simlab mine-failures SWEEP-009
simlab compare RUN-old RUN-new
researchctl report EXP-042
researchctl decide EXP-042
```

---

## Workflow 2: Literature-to-experiment loop

```text
1. Scout finds a paper/doc claim.
2. Source card captures claim.
3. Claim becomes hypothesis.
4. Hypothesis becomes experiment card.
5. Experiment validates or rejects simplified claim in simulator.
6. Result updates simulator model or policy.
```

Example:

```text
Source claim:
Launch overhead dominates small GPU tasks.

Hypothesis:
For small tasks, batching beats immediate offload.

Experiment:
Sweep launch overhead and task size.

Decision:
Add launch-overhead term to cost-model scheduler.
```

---

## Workflow 3: Result-to-hardware loop

```text
1. Simulator identifies sensitive hardware parameter.
2. Team creates calibration checklist.
3. Later hardware sprint measures that parameter.
4. Real value updates device profile.
5. Rerun simulator with calibrated profile.
```

Example:

```text
Sensitive parameter:
tiny_accel.load_model_ms

Future M5Stack task:
measure model load time, first-token latency, steady token/s, power.
```

---

# 6. Concrete project list for teams

## Tooling project 1: Research CLI

Build:

```text
researchctl new
researchctl check-done
researchctl report
researchctl decide
researchctl weekly
```

Measure:

```text
experiments created
experiments completed
missing artifact rate
time from result to report
```

---

## Tooling project 2: Run database

Build:

```text
run manifest writer
Parquet ingester
DuckDB query layer
run search CLI
```

Measure:

```text
query latency
number of runs indexed
schema validation failures
missing metadata rate
```

---

## Tooling project 3: Sweep orchestrator

Build:

```text
config expansion
parallel local execution
failed-run retry
budget limiter
seed management
```

Measure:

```text
runs/hour
failure rate
reproducibility rate
coverage of parameter grid
```

---

## Tooling project 4: Notebook/report automation

Build:

```text
Papermill templates
Quarto templates
one-page report generator
artifact linker
```

Measure:

```text
reports generated
manual edits needed
broken report rate
time from sweep finish to report
```

---

## Tooling project 5: Literature/source manager

Build:

```text
source card schema
Zotero collection mapping
OpenAlex/Semantic Scholar search importer
claim extractor template
source-to-hypothesis linker
```

Measure:

```text
source cards created
claims extracted
claims linked to experiments
duplicate source rate
```

---

## Tooling project 6: Failure-case library

Build:

```text
failure miner
failure taxonomy
timeline export
repro config generator
failure browser
```

Measure:

```text
failure cases mined
failure cases reproduced
failure modes resolved
new tests created from failures
```

---

## Tooling project 7: Policy optimizer

Build:

```text
parameter search
policy ablations
Pareto frontier
regret analyzer
best-config exporter
```

Measure:

```text
best p95 found
throughput improvement
regret reduction
policy stability across seeds
```

---

## Tooling project 8: Research dashboard

Build:

```text
experiment board
sweep status
leaderboards
hypothesis status
report index
source-card index
```

Measure:

```text
runs visible
stale experiments
blocked tasks
open decisions
```

---

# 7. Minimum management cadence

Use a simple daily loop.

## Morning

```text
review unresolved hypotheses
assign experiment cards
assign source research cards
start sweeps
```

## Midday

```text
check failed runs
mine early failure cases
adjust configs if needed
```

## End of day

```text
generate leaderboard
generate one-pagers
update decision log
create next-day experiment cards
```

## Weekly

```text
freeze baseline
publish synthesis report
archive result lake snapshot
promote best policies
define next sprint calibration targets
```

---

# 8. The important rule

Every team output must be one of these:

```text
experiment
run
metric
chart
failure case
source card
hypothesis
decision
report
code change
```

No unstructured “research notes” as final output. Notes are allowed, but they should be converted into **source cards**, **hypotheses**, **experiment cards**, or **decisions**.

That gives you a process where people can independently research, build, run, analyze, and write, but all work lands in the same system.


#### You:
<time datetime="2026-06-30T17:45:04.865Z" title="6/30/2026, 10:45:04 AM">10:45 AM</time>

ok, in which order should we build thse things, and we can parallelize things to, o it's like order of dependency mixed with order of importance mixed with parallelizing things. 

output as canvas with mermaid diagram 

#### ChatGPT:
<time datetime="2026-06-30T17:45:06.699Z" title="6/30/2026, 10:45:06 AM">10:45 AM</time>

Below is a dependency/parallelization canvas. The principle: build the **research spine first**, then let teams work in parallel on simulator, devices, policies, analysis, reports, and source research.

```mermaid
flowchart TB
  %% =========================
  %% LEGEND
  %% =========================
  L0["Legend:<br/>P0 = unblock everything<br/>P1 = minimum useful lab<br/>P2 = parallel expansion<br/>P3 = research/report loop<br/>P4 = optimization/QA<br/>P5 = hardware calibration prep"]

  %% =========================
  %% P0 FOUNDATION
  %% =========================
  subgraph P0["P0 — First 1–2 days: research spine"]
    RCLI["researchctl skeleton<br/>new experiment / check-done / decision log"]
    SCHEMA["Metric + event schema<br/>run_id, experiment_id, task events, summary metrics"]
    CONFIG["Config format<br/>experiments, workloads, devices, policies, seeds"]
    REPO["Repo layout + ownership<br/>experiments/, simlab/, profiles/, reports/, sources/"]
  end

  %% =========================
  %% P1 CORE
  %% =========================
  subgraph P1["P1 — Minimum useful simulation lab"]
    SIMCORE["Discrete-event sim core<br/>Request, Task, Device, Link, Scheduler"]
    RUNNER["simlab run<br/>single config → manifest + events + summary"]
    MANIFEST["Run manifest<br/>git commit, seed, config hash, owner"]
    METRICS["Canonical metric library<br/>p50/p95/p99, throughput, utilization, misses"]
    TIMELINE["Timeline viewer<br/>HTML / Chrome trace style request lanes"]
  end

  %% =========================
  %% P2 PARALLEL EXPANSION
  %% =========================
  subgraph P2["P2 — Parallel feature buildout"]
    subgraph W["Workload team"]
      W1["Synthetic request generator<br/>Poisson, burst, trace replay"]
      W2["LLM-like workload<br/>prefill + decode + TTFT + tokens/sec"]
      W3["Pipeline DAG workload<br/>sensor/audio/text multi-stage tasks"]
    end

    subgraph D["Device-model team"]
      D1["CPU model<br/>cores, queues, oversubscription"]
      D2["PCIe GPU model<br/>copies, launch overhead, streams, VRAM"]
      D3["Tiny accelerator model<br/>static graph, op support, fallback"]
      D4["FPGA pipeline model<br/>II, latency, buffers, reconfig cost"]
      D5["Unified-memory model<br/>migration, shared bandwidth, residency"]
    end

    subgraph S["Scheduler team"]
      S1["Baseline policies<br/>CPU, GPU, round-robin, shortest-queue"]
      S2["Cost-model scheduler<br/>queue + transfer + compute + launch"]
      S3["Deadline-aware scheduler<br/>slack, downgrade, drop"]
      S4["Oracle scheduler<br/>small-window lower bound"]
    end

    subgraph O["Observability team"]
      O1["Simulated hooks<br/>scheduler_decision, transfer, kernel, token"]
      O2["Policy explanation logs<br/>scores + chosen device + reason"]
      O3["Alert rules<br/>queue explosion, idle device, regression"]
    end
  end

  %% =========================
  %% P3 RESULTS + REPORT LOOP
  %% =========================
  subgraph P3["P3 — Result system and research loop"]
    SWEEP["simlab sweep<br/>Hydra-style parameter expansion"]
    LAKE["Result lake<br/>JSONL → Parquet + DuckDB index"]
    LEADER["Leaderboards<br/>best policy by latency / throughput / energy"]
    COMPARE["Run comparison<br/>config diff + metric delta + timeline diff"]
    FAILS["Failure-case miner<br/>worst p99, deadline misses, bad routing"]
    REPORT["Auto reports<br/>Quarto / one-pagers / decision summaries"]
    SOURCES["Source research cards<br/>papers, docs, repos, claims, actions"]
    HYP["Hypothesis registry<br/>claims linked to experiments and evidence"]
  end

  %% =========================
  %% P4 OPTIMIZATION + QUALITY
  %% =========================
  subgraph P4["P4 — Optimization, reproducibility, QA"]
    OPT["Policy optimizer<br/>grid/random/Bayesian later, best config export"]
    SENS["Sensitivity analyzer<br/>which hardware assumptions matter"]
    REGRET["Regret + ablation analyzer<br/>oracle gap, remove cost terms"]
    GOLDEN["Golden run tests<br/>determinism and metric drift checks"]
    REPRO["Repro checker<br/>rerun old run, compare within tolerance"]
    DASH["Research dashboard<br/>sweeps, hypotheses, leaderboards, reports"]
  end

  %% =========================
  %% P5 NEXT SPRINT PREP
  %% =========================
  subgraph P5["P5 — Hardware calibration prep"]
    CAL["Calibration checklist generator<br/>what to measure on M5Stack/GPU later"]
    PROFILES["Device profile fitter<br/>real trace → fitted profile params"]
    HWPLAN["Hardware experiment cards<br/>M5Stack / CPU / GPU calibration sprint"]
  end

  %% =========================
  %% DEPENDENCIES
  %% =========================
  L0 --> RCLI
  RCLI --> REPO
  SCHEMA --> SIMCORE
  CONFIG --> SIMCORE
  REPO --> SIMCORE

  SIMCORE --> RUNNER
  SCHEMA --> RUNNER
  RUNNER --> MANIFEST
  RUNNER --> METRICS
  RUNNER --> TIMELINE

  SIMCORE --> W1
  SIMCORE --> D1
  SIMCORE --> S1
  SCHEMA --> O1

  W1 --> W2
  W1 --> W3

  D1 --> D2
  D1 --> D3
  D1 --> D4
  D1 --> D5

  S1 --> S2
  S1 --> S3
  S1 --> S4

  RUNNER --> SWEEP
  MANIFEST --> LAKE
  METRICS --> LAKE
  TIMELINE --> FAILS
  O1 --> O2
  O2 --> FAILS

  SWEEP --> LEADER
  SWEEP --> COMPARE
  SWEEP --> FAILS
  LAKE --> LEADER
  LAKE --> COMPARE
  LAKE --> REPORT
  FAILS --> REPORT
  SOURCES --> HYP
  HYP --> RCLI
  REPORT --> HYP

  LEADER --> OPT
  COMPARE --> OPT
  S4 --> REGRET
  LAKE --> SENS
  RUNNER --> GOLDEN
  MANIFEST --> REPRO
  LEADER --> DASH
  REPORT --> DASH
  HYP --> DASH

  SENS --> CAL
  FAILS --> CAL
  SOURCES --> CAL
  CAL --> PROFILES
  PROFILES --> HWPLAN
```

## Build order by dependency and importance

### Phase 0 — Start immediately

Build these first, even if rough:

1. `researchctl new`
2. repo layout
3. config schema
4. event/metric schema
5. experiment card template
6. hypothesis registry
7. decision log template

This creates the coordination layer. Without it, the team will produce disconnected code and notes.

---

### Phase 1 — Minimum runnable lab

Build next:

1. discrete-event simulator core
2. `simlab run`
3. run manifest
4. canonical metrics
5. basic timeline viewer

Exit criterion:

```bash
simlab run experiments/001_basic_cpu/config.yaml
```

produces:

```text
manifest.json
events.jsonl
summary.json
timeline.html
```

No broad sweeps before this exists.

---

### Phase 2 — Parallelize hard

Once Phase 1 works, split the team.

| Team          | First deliverables                                  | Dependency            |
| ------------- | --------------------------------------------------- | --------------------- |
| Workload      | synthetic arrivals, burst load, LLM prefill/decode  | sim core              |
| Devices       | CPU, PCIe GPU, tiny accelerator, FPGA               | sim core              |
| Schedulers    | baseline policies, cost model, deadline-aware       | sim core + device API |
| Observability | simulated hooks, policy explanation logs            | event schema          |
| Tooling       | sweep runner, result lake, comparison tool          | run manifest          |
| Research      | source cards, claim cards, hardware parameter notes | experiment template   |

This is where most headcount can be used.

---

### Phase 3 — Make results durable

Build once there are several runnable experiments:

1. `simlab sweep`
2. JSONL → Parquet ingester
3. DuckDB result index
4. leaderboards
5. run comparison
6. failure-case miner
7. auto-report generator

Exit criterion:

```bash
simlab sweep experiment=EXP-010 policy=all device=all workload=all seed=1,2,3
researchctl report EXP-010
```

produces a report with charts, failures, and a decision.

---

### Phase 4 — Improve the research quality

Build after the first 100–500 runs:

1. golden run tests
2. reproducibility checker
3. sensitivity analyzer
4. regret analyzer
5. ablation runner
6. policy optimizer
7. research dashboard

These are not day-one requirements. They matter once the result corpus is large enough to compare.

---

### Phase 5 — Prepare hardware sprint

Only after simulation identifies sensitive parameters:

1. calibration checklist generator
2. device profile fitter
3. M5Stack/GPU/CPU hardware experiment cards
4. real-trace importer

Do not calibrate hardware randomly. Let sensitivity analysis tell you which parameters matter. Example: if policy rankings barely change with transfer bandwidth, do not spend a sprint measuring transfer bandwidth precisely.

## The critical path

The shortest path to useful research is:

```text
schema
→ sim core
→ simlab run
→ metrics
→ timeline
→ CPU/GPU/tiny device models
→ baseline + cost-model schedulers
→ sweep
→ result lake
→ leaderboard
→ failure miner
→ report
→ decision
```

Everything else can run in parallel or wait.

## First 10 work packages to assign

1. **Research CLI + experiment template**
2. **Event and metric schema**
3. **Discrete-event simulator core**
4. **`simlab run` + manifest writer**
5. **CPU model + synthetic workload**
6. **PCIe GPU model**
7. **Tiny accelerator model**
8. **Baseline + cost-model schedulers**
9. **Timeline viewer**
10. **Sweep runner + result lake**

That set gives you a working research machine. After that, add FPGA, unified memory, dashboards, source cards, reports, optimizers, and calibration prep.


#### You:
<time datetime="2026-06-30T17:48:35.599Z" title="6/30/2026, 10:48:35 AM">10:48 AM</time>

Write Full specs for 1-4, one doc each

#### ChatGPT:
<time datetime="2026-06-30T17:48:38.341Z" title="6/30/2026, 10:48:38 AM">10:48 AM</time>

I’ll produce four standalone specs as Markdown docs: CLI/template, schema, simulator core, and run/manifest. Each will be implementation-ready for assignment.

Done.

Files:

1. [Spec 01 — Research CLI + Experiment Template](sandbox:/mnt/data/research_factory_specs/01_research_cli_and_experiment_template_spec.md)
2. [Spec 02 — Event and Metric Schema](sandbox:/mnt/data/research_factory_specs/02_event_and_metric_schema_spec.md)
3. [Spec 03 — Discrete-Event Simulator Core](sandbox:/mnt/data/research_factory_specs/03_discrete_event_simulator_core_spec.md)
4. [Spec 04 — simlab run + Manifest Writer](sandbox:/mnt/data/research_factory_specs/04_simlab_run_and_manifest_writer_spec.md)

Bundle:

[Download all four specs as ZIP](sandbox:/mnt/data/research_factory_specs_01_04.zip)


#### You:
<time datetime="2026-06-30T18:02:15.497Z" title="6/30/2026, 11:02:15 AM">11:02 AM</time>

how could we extract some core components out of all of this to offer a scripting API to allow external developers to develop their own plugins and metrics analyzers and also script whole applications out oft hese primitives, etc...

Think of a core set of components and then an algebra/grammar of composition (like grammar of graphics for statistics, or fluent elegant JS API builder pattern that can take lambdas so that composition operators / grammar can be extended with concrete use cases).

#### ChatGPT:
<time datetime="2026-06-30T18:02:18.950Z" title="6/30/2026, 11:02:18 AM">11:02 AM</time>

I’ll frame this as a small “research runtime SDK”: stable primitives, plugin interfaces, and a compositional DSL that can target simulation first, then real hardware traces later.

The clean extraction is:

```text
Research system
= small stable core
+ plugin registry
+ compositional experiment DSL
+ event/metric algebra
+ multiple interpreters

Interpreters:
  simulation
  trace replay
  real hardware trace ingestion
  report generation
  dashboard
  optimizer
```

The mistake would be exposing the simulator internals as the scripting API. Expose a **stable research IR** instead.

# 1. Core idea: make everything an evented graph

Almost every part can reduce to five primitives:

```text
1. Entity       device, link, request, task, policy, run, artifact
2. Event        timestamped fact about an entity
3. Stream       ordered event sequence
4. Transform    event stream → table / metric / artifact / new stream
5. Interpreter  executes or analyzes a declared graph
```

Then the simulator, metrics, dashboards, reports, and future hardware traces all become different ways of producing or consuming the same event stream.

The core API should not say “GPU simulator.” It should say:

```text
Define a workload graph.
Define a resource graph.
Define policies.
Observe events.
Transform events into metrics.
Compare runs.
Render artifacts.
```

# 2. Minimal stable kernel

Keep the stable core small.

```text
core/
  ids
  config
  event schema
  run manifest
  artifact schema
  plugin registry
  event stream API
  table/metric API
  component graph API
```

Everything else should be a plugin:

```text
plugins/
  simpy_runner
  cpu_device
  pcie_gpu_device
  fpga_device
  tiny_accelerator_device
  cost_model_policy
  batching_policy
  latency_metrics
  timeline_renderer
  quarto_reporter
  duckdb_backend
```

## Stable interfaces

```text
Component
  name
  version
  type
  config_schema
  dependencies

Workload
  emits requests/tasks

Device
  can_run(task)
  estimate(task, state)
  execute(task, context)

Policy
  choose(task, candidates, state)

Metric
  compute(events | tables | runs)

Analyzer
  produce artifacts from runs

Reporter
  produce documents from analysis artifacts

Interpreter
  run declared application graph
```

# 3. Composition model

Use a grammar similar to grammar-of-graphics:

```text
data         = event streams, run tables, source cards
mapping      = how events map to metrics/dimensions
stat         = aggregation or derived statistic
facet        = compare across policies/devices/workloads/seeds
render       = table, chart, report, timeline, dashboard
```

For experiments:

```text
workload     = what arrives
topology     = what resources exist
policy       = how tasks are assigned
observers    = what events/metrics are recorded
sweep        = which parameters vary
analysis     = how runs are compared
report       = what is published
```

Formal shape:

```text
Experiment =
  Workload
  × Topology
  × Policy
  × Observers
  × Metrics
  × Analysis
  × Report
```

A run is just an interpretation:

```text
Run = interpret(Experiment, Simulator)
Trace = events(Run)
Metrics = analyze(Trace)
Report = render(Metrics, Artifacts)
```

# 4. The algebra of composition

Define a small set of operators.

## Workload/task operators

```text
then(a, b)          sequence
parallel(a, b)      fork/join
choice(p, a, b)     conditional branch
repeat(n, a)        loop
batch(k, wait, a)   batching
stream(a)           token/frame streaming
fallback(a, b)      try accelerator, fall back to CPU
```

Example:

```text
request =
  audio_in
  |> preprocess
  |> choice(has_wake_word, asr, drop)
  |> llm_prefill
  |> repeat(tokens, llm_decode)
  |> tts
```

## Resource/topology operators

```text
device(...)
link(a, b, ...)
memory(...)
capacity(...)
shares(...)
remote(...)
```

Example:

```text
topology =
  cpu(cores=8)
  + gpu(kind="pcie", vram="12GB")
  + tiny_accel(memory="512MB")
  + link(cpu, gpu, bandwidth="24GB/s", latency="5us")
```

## Policy operators

```text
score(...)
rank(...)
route(...)
fallback(...)
deadline(...)
budget(...)
learn(...)
```

Example:

```text
policy =
  score(queue_wait + transfer + compute + launch)
  |> route(min_score)
  |> fallback(cpu)
```

## Metric operators

```text
filter
map
window
group_by
reduce
percentile
histogram
join_runs
compare
facet
```

Example:

```text
events
  |> filter(event_type == "request_completed")
  |> group_by(policy, workload, device_profile)
  |> percentile("latency_ms", [50, 95, 99])
```

## Report operators

```text
section
table
chart
timeline
failure_cases
decision
appendix
```

Example:

```text
report =
  section("Question")
  + section("Setup")
  + chart("Latency CDF")
  + table("Leaderboard")
  + failure_cases(top=10)
  + decision()
```

# 5. Proposed DSL shape

Make the API fluent and lambda-friendly.

## TypeScript-style API

```ts
const app = research
  .app("gpu-offload-break-even")

  .use(cpuPlugin())
  .use(pcieGpuPlugin())
  .use(defaultMetrics())
  .use(timelineRenderer())

  .topology(t =>
    t.device("cpu0", "cpu", {
        cores: 8,
        computeUnitsPerSec: 1e9,
        memoryMB: 32768
      })
     .device("gpu0", "pcie_gpu", {
        streams: 4,
        vramMB: 12288,
        launchOverheadUs: 25
      })
     .link("cpu0", "gpu0", {
        bandwidthGBps: 24,
        latencyUs: 5
      })
  )

  .workload(w =>
    w.poisson("burst-small", { rateRps: 25, count: 10_000 })
     .request(r =>
        r.stage("preprocess")
          .compute({ units: 10_000, bytesOut: 64_000 })
          .then("infer")
          .compute({ units: 5_000_000, bytesIn: 64_000, bytesOut: 4_096 })
          .then("postprocess")
          .compute({ units: 5_000 })
      )
  )

  .policy(p =>
    p.score("cost-model-v1", ({ task, candidates, state }) =>
      candidates.map(device => ({
        device,
        score:
          p.est.queueWait(task, device, state) +
          p.est.transfer(task, device, state) +
          p.est.compute(task, device, state) +
          p.est.launch(task, device, state)
      }))
    ).routeMin()
  )

  .observe(o =>
    o.metric("latency.p95", m =>
      m.events("request_completed")
       .value(e => e.metadata.latency_ns / 1e6)
       .percentile(95)
    )
    .metric("transfer.fraction", m =>
      m.ratio(
        m.sum("transfer_completed", e => e.metadata.duration_ns),
        m.duration("run")
      )
    )
    .timeline()
  )

  .sweep(s =>
    s.param("workload.rateRps", [1, 5, 10, 25, 50])
     .param("policy", ["always_cpu", "always_gpu", "cost-model-v1"])
     .seeds([1, 2, 3, 4, 5])
  )

  .report(r =>
    r.title("GPU offload break-even")
     .leaderboard()
     .latencyCdf()
     .failureCases({ top: 10 })
     .decision()
  );
```

Then:

```ts
await app.run();
await app.sweep();
await app.report();
```

# 6. Python plugin API

Python is the practical plugin language for metrics, analyzers, and policies.

## Plugin declaration

```python
from research_sdk import plugin, MetricContext, PolicyContext

p = plugin("custom_metrics", version="0.1.0")
```

## Metric plugin

```python
@p.metric("transfer_fraction")
def transfer_fraction(ctx: MetricContext) -> float:
    transfers = ctx.events.where(event_type="transfer_completed")
    transfer_time = transfers.sum(lambda e: e.metadata["duration_ns"])

    run_duration = ctx.summary["simulated_duration_ns"]
    if run_duration == 0:
        return 0.0

    return transfer_time / run_duration
```

## Analyzer plugin

```python
@p.analyzer("bad_routing_cases")
def bad_routing_cases(ctx):
    decisions = ctx.events.where(event_type="scheduler_decision")

    bad = decisions.filter(
        lambda e: e.metadata["chosen_device"] == "gpu0"
        and e.metadata["features"]["transfer_time_ns"]
            > e.metadata["features"]["compute_time_ns"]
    )

    return ctx.artifact.table(
        name="bad_routing_cases",
        rows=bad.take(100)
    )
```

## Policy plugin

```python
@p.policy("queue_transfer_cost")
class QueueTransferCostPolicy:
    def choose(self, task, candidates, state):
        scores = {}

        for device in candidates:
            est = device.estimate(task, state)
            scores[device.id] = (
                est.queue_wait_ns
                + est.transfer_ns
                + est.compute_ns
                + est.setup_ns
            )

        chosen = min(scores, key=scores.get)

        return {
            "chosen_device_id": chosen,
            "candidate_scores": scores,
            "reason": "min queue + transfer + compute + setup"
        }
```

## Device plugin

```python
@p.device("toy_npu")
class ToyNPU:
    def can_run(self, task):
        return all(op in {"matmul_int8", "conv2d_int8"} for op in task.ops)

    def estimate(self, task, state):
        if not self.can_run(task):
            return self.reject("unsupported_op")

        return {
            "setup_ns": 300_000,
            "compute_ns": int(task.compute_units / self.compute_units_per_ns),
            "transfer_ns": self.estimate_transfer(task),
            "total_ns": ...
        }

    async def execute(self, task, ctx):
        await ctx.timeout_ns(self.estimate(task, ctx.state()).total_ns)
```

# 7. Plugin package format

External developers should be able to ship a normal package plus a manifest.

```text
research_plugin_tinyaccel/
  pyproject.toml
  research_plugin.yaml
  tinyaccel/
    __init__.py
    device.py
    metrics.py
    analyzers.py
```

`research_plugin.yaml`:

```yaml
schema_version: 1
name: tinyaccel
version: 0.1.0
entrypoint: tinyaccel:plugin
components:
  devices:
    - toy_npu
  metrics:
    - unsupported_op_rate
    - fallback_penalty
  analyzers:
    - fallback_failure_cases
config_schema:
  device.toy_npu:
    memory_mb: int
    supported_ops: list[string]
    setup_us: number
```

Registry:

```bash
researchctl plugins install ./research_plugin_tinyaccel
researchctl plugins list
researchctl plugins inspect tinyaccel
```

# 8. The “grammar” as EBNF

A simple grammar helps keep the DSL coherent.

```ebnf
Application     := "app" Name Use* Topology Workload Policy? Observe* Sweep? Analyze* Report?

Use             := "use" PluginName

Topology        := "topology" "{" ResourceDecl* LinkDecl* MemoryDecl* "}"
ResourceDecl    := "device" Name Kind Config
LinkDecl        := "link" Source Target Config
MemoryDecl      := "memory" Owner Config

Workload        := "workload" WorkloadSource RequestGraph
WorkloadSource  := Fixed | Poisson | Burst | TraceReplay
RequestGraph    := Stage (Then Stage | Parallel Stage | Choice | Repeat | Batch)*

Stage           := "stage" Name StageKind Config
StageKind       := "compute" | "transfer" | "sleep" | "control" | "stream"

Policy          := "policy" PolicyExpr
PolicyExpr      := ScoreExpr RouteExpr FallbackExpr?
ScoreExpr       := "score" "(" FeatureExpr ")"
FeatureExpr     := Feature | Feature "+" FeatureExpr | Weight "*" Feature
Feature         := "queue_wait" | "transfer" | "compute" | "launch" | CustomFeature

Observe         := "observe" "{" MetricDecl* ArtifactDecl* HookDecl* "}"
MetricDecl      := "metric" Name MetricExpr
MetricExpr      := EventStream Transform*
Transform       := Filter | Map | GroupBy | Window | Reduce | Percentile

Sweep           := "sweep" "{" ParamDecl* SeedDecl? BudgetDecl? "}"
Analyze         := "analyze" AnalyzerName Config?
Report          := "report" "{" ReportBlock* "}"
```

The syntax can be represented in YAML, Python, or TypeScript. The important part is the IR.

# 9. Internal IR: the thing all APIs compile to

Do not make the fluent API the source of truth. Compile it to a JSON/YAML IR.

```yaml
schema_version: 1
kind: ResearchApplication
name: gpu-offload-break-even

plugins:
  - cpu
  - pcie_gpu
  - default_metrics

topology:
  devices:
    - id: cpu0
      type: cpu
      config:
        cores: 8
    - id: gpu0
      type: pcie_gpu
      config:
        streams: 4
        vram_mb: 12288
  links:
    - id: cpu0-gpu0
      src: cpu0
      dst: gpu0
      config:
        bandwidth_gbps: 24
        latency_us: 5

workload:
  type: poisson
  config:
    rate_rps: 25
    count: 10000
  request_graph:
    - id: preprocess
      type: compute
      next: infer
    - id: infer
      type: compute
      next: postprocess
    - id: postprocess
      type: compute

policy:
  type: cost_model
  expression:
    minimize:
      - queue_wait
      - transfer
      - compute
      - launch

metrics:
  - id: latency.p95
    source: request_completed
    transform:
      - value: metadata.latency_ns
      - scale: 0.000001
      - percentile: 95

reports:
  - type: one_pager
  - type: leaderboard
```

Benefits:

```text
fluent JS API → IR
Python builder → IR
YAML config → IR
visual editor → IR
notebook API → IR
```

Then all interpreters consume the same IR.

# 10. Event-stream algebra for metrics

Expose a lazy dataframe-like API.

```python
latency = (
    events
    .where(type="request_completed")
    .with_column("latency_ms", lambda e: e.metadata["latency_ns"] / 1e6)
    .group_by("policy_id", "device_profile_id", "workload_id")
    .percentile("latency_ms", [50, 95, 99])
)
```

For JS:

```ts
const latency = events
  .where(e => e.type === "request_completed")
  .derive("latencyMs", e => e.metadata.latency_ns / 1e6)
  .groupBy(["policy_id", "device_profile_id", "workload_id"])
  .percentile("latencyMs", [50, 95, 99]);
```

Core transforms:

```text
where
select
derive
groupBy
join
window
percentile
histogram
count
sum
mean
max
min
ratio
cdf
compareTo
facetBy
```

This gives external developers a simple way to write metrics without understanding the simulator.

# 11. Application scripting primitives

Let users script whole applications from primitives.

## Example: simulated voice assistant

```ts
const voiceAssistant = research.app("voice-assistant-sim")
  .topology(t =>
    t.cpu("host", { cores: 8 })
     .accelerator("tiny0", "tiny_accel", {
       memoryMB: 512,
       supportedOps: ["asr_int8", "tts_int8"]
     })
  )
  .workflow(w =>
    w.source("audio_frames")
     .stage("wake_word", s => s.compute({ ops: ["kws_int8"] }).prefer("tiny0"))
     .branch("wake_word_detected", {
       true: b => b
         .stage("asr", s => s.compute({ ops: ["asr_int8"] }).prefer("tiny0"))
         .stage("llm", s => s.stream({ prefill: true, decode: true }).prefer("host"))
         .stage("tts", s => s.compute({ ops: ["tts_int8"] }).prefer("tiny0")),
       false: b => b.drop()
     })
  )
  .observe(o =>
    o.metric("sensor_to_first_token")
     .from("audio_frame")
     .to("first_token_emitted")
     .percentiles([50, 95, 99])
  );
```

## Example: policy optimization script

```python
app = load_app("experiments/EXP-042/app.yaml")

result = (
    app.sweep()
       .param("policy.cost.queue_weight", [0.5, 1.0, 2.0])
       .param("policy.cost.transfer_weight", [0.5, 1.0, 2.0])
       .seeds(range(1, 6))
       .objective("latency.p95", minimize=True)
       .constraint("deadline.miss_rate", max=0.01)
       .run()
)

result.best().write("best_config.yaml")
```

# 12. Extension points

External developers should be able to extend at these levels:

## Low-level extensions

```text
device model
link model
memory model
workload source
scheduler policy
event type
```

## Analysis extensions

```text
metric
analyzer
failure miner
comparison method
statistical test
visualization
report block
```

## Workflow extensions

```text
sweep strategy
optimizer
artifact store
result backend
source researcher
notifier
dashboard panel
```

# 13. Component capability contracts

Each component should declare capabilities. That allows composition validation.

Example device capability:

```yaml
component_type: device
name: tiny_accel
capabilities:
  task_kinds:
    - compute
  ops:
    - matmul_int8
    - conv2d_int8
    - asr_int8
  batching:
    supported: false
  streaming:
    supported: true
  memory:
    explicit_capacity: true
    unified: false
```

Example policy capability:

```yaml
component_type: policy
name: deadline_cost_model
requires:
  task_fields:
    - deadline_ns
    - compute_units
  device_estimates:
    - queue_wait_ns
    - compute_ns
    - transfer_ns
supports:
  task_kinds:
    - compute
    - transfer
```

Before running:

```text
validate(app):
  workload stages compatible with devices
  policy requirements met by devices
  metrics refer to existing events
  report blocks have required artifacts
```

# 14. Algebraic “laws” to keep it sane

Define a few composition laws so plugins behave predictably.

## Determinism law

Same app IR + same seed + same plugin versions must produce same trace.

## Event law

All interpreters must emit canonical events for standard operations.

## Metric purity law

Metrics are pure functions of run data. They cannot mutate runs.

## Analyzer artifact law

Analyzers produce artifacts and metadata. They do not alter source events.

## Policy explainability law

Every policy decision must be explainable as structured data.

```json
{
  "chosen_device": "gpu0",
  "candidate_scores": {
    "cpu0": 41.2,
    "gpu0": 18.7
  },
  "reason": "min_score"
}
```

## Plugin isolation law

Plugins must register components. They should not patch core internals.

# 15. Suggested SDK package split

```text
research-core
  IDs, schema, plugin registry, IR, validation

research-runtime
  interpreter API, event stream, artifact store

research-sim
  discrete-event simulator interpreter

research-analysis
  metrics, analyzers, dataframe/event APIs

research-report
  reports, one-pagers, Quarto integration

research-js
  TypeScript fluent API compiling to IR

research-python
  Python decorators and scripting API

research-plugins
  standard devices, workloads, policies, metrics
```

# 16. Minimal external developer experience

A developer should be able to do this:

```bash
researchctl plugin new my_metrics
```

Generated:

```text
my_metrics/
  pyproject.toml
  research_plugin.yaml
  my_metrics/
    __init__.py
    metrics.py
    analyzers.py
  tests/
```

Then implement:

```python
@plugin.metric("queue_buildup_score")
def queue_buildup_score(ctx):
    samples = ctx.events.where(event_type="queue_sample")
    return samples.group_by("queue_id").max("metadata.depth")
```

Install:

```bash
researchctl plugins install ./my_metrics
```

Use:

```yaml
plugins:
  - my_metrics

metrics:
  - queue_buildup_score
```

Run:

```bash
simlab run experiments/EXP-050/config.yaml
```

# 17. Minimal first version of the scripting API

Do not build all of this at once. Build the smallest useful version:

## V0 core

```text
Plugin registry
Component registration
Metric plugin API
Analyzer plugin API
Policy plugin API
Device plugin API
IR schema
Validator
```

## V0 operators

```text
where
derive
group_by
percentile
sum
mean
count
ratio
compare_runs
```

## V0 builder

Support either Python or TypeScript first, not both.

I would start with **Python decorators + YAML IR**, then add TypeScript fluent API after the IR stabilizes.

# 18. Practical build order

## Step 1 — Extract IR

Create:

```text
ResearchApplication
ExperimentSpec
TopologySpec
WorkloadSpec
PolicySpec
MetricSpec
ReportSpec
PluginSpec
```

All existing configs should compile into this.

## Step 2 — Build plugin registry

```python
registry.register_device(...)
registry.register_policy(...)
registry.register_metric(...)
registry.register_analyzer(...)
```

## Step 3 — Convert built-in components into plugins

Move these out of core:

```text
simple CPU device
shortest queue policy
latency metrics
timeline renderer
```

Core should call them through the registry.

## Step 4 — Add event-stream metric API

Give metric authors a small query API over events.

## Step 5 — Add application builder

Implement fluent Python or JS API that compiles to IR.

## Step 6 — Add validation

Validate compatibility before running.

## Step 7 — Add package scaffolding

```bash
researchctl plugin new
researchctl plugins install
researchctl plugins inspect
```

# 19. What the core should not include

Keep this out of the stable core:

```text
specific GPU assumptions
specific M5Stack assumptions
specific plotting library
specific report format
specific optimizer
specific cloud runner
specific database backend
```

Those should be interpreters or plugins.

# 20. Final architecture

```mermaid
flowchart TB
  A[Fluent JS API] --> IR[Research IR]
  B[Python builder API] --> IR
  C[YAML configs] --> IR
  D[Visual editor later] --> IR

  IR --> V[Validator]
  V --> R[Plugin Registry]

  R --> SIM[Simulation Interpreter]
  R --> TRACE[Trace Replay Interpreter]
  R --> HW[Real Hardware Trace Importer later]
  R --> ANALYSIS[Analysis Interpreter]
  R --> REPORT[Report Interpreter]

  SIM --> EVENTS[Canonical Event Stream]
  TRACE --> EVENTS
  HW --> EVENTS

  EVENTS --> METRICS[Metric Algebra]
  METRICS --> TABLES[Tables / Parquet / DuckDB]
  EVENTS --> ARTIFACTS[Timelines / Failure Cases]
  TABLES --> REPORTS[Reports / Dashboards]
  ARTIFACTS --> REPORTS
```

The key extraction is this:

```text
Stable core:
  IR + events + plugin registry + validation + event-stream algebra

Everything else:
  plugins and interpreters
```

That gives external developers enough power to add devices, policies, metrics, analyzers, reports, and full scripted applications without coupling themselves to the simulator internals.
