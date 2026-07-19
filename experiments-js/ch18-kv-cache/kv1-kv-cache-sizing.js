/**
 * ============================================================================
 * EXPERIMENT: ch18-kv1-kv-cache-sizing — KV cache size by precision/architecture
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 18.
 * CATALOG ID: KV1 (RESEARCHCTL-005, doc 02, "Chapter 18 — KV cache sizing").
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * The KV cache size per token is:
 *     bytes_per_token = 2 × n_layers × n_kv_heads × head_dim × bytes_per_element
 * where the factor 2 accounts for both K and V caches. GQA (grouped-query
 * attention, fewer kv_heads) reduces the cache proportionally to the head
 * reduction ratio. FP8 (1 byte/element) halves the cache vs FP16 (2 bytes).
 * MQA (1 kv_head) achieves the maximum reduction.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does the formula produce the expected absolute sizes for MHA, GQA, MQA
 *    at FP16 and FP8?
 * 2. Does GQA reduce the cache by n_kv_heads_mha / n_kv_heads_gqa?
 * 3. Does FP8 halve the cache vs FP16 for every architecture?
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * This is a pure analytic computation — no codesign simulation is needed. The
 * script computes the formula for several configurations and prints a table.
 *
 * Configurations tested (based on the book's examples):
 *   - MHA: n_kv_heads = 32 (same as attention heads), head_dim = 128,
 *     n_layers = 80 (LLM-class model)
 *   - GQA-8: n_kv_heads = 8, head_dim = 128, n_layers = 80
 *   - GQA-4: n_kv_heads = 4, head_dim = 128, n_layers = 80
 *   - MQA: n_kv_heads = 1, head_dim = 128, n_layers = 80
 *   - Precisions: FP16 (2 bytes), FP8 (1 byte), INT4 (0.5 bytes)
 *   - Sequence lengths: 1024, 4096, 8192
 *
 * The output is a table with per-token and per-sequence KV cache sizes.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * At 4096 tokens, FP16:
 *   MHA  = 2 × 80 × 32 × 128 × 2 × 4096 = ~84 GB
 *   GQA8 = 2 × 80 × 8  × 128 × 2 × 4096 = ~21 GB  (4× reduction)
 *   MQA  = 2 × 80 × 1  × 128 × 2 × 4096 = ~2.6 GB (32× reduction)
 * FP8 halves each. INT4 quarters each.
 *
 * NOTE: The book cites GQA ≈ 0.67 GB vs MHA ≈ 3.36 GB at 4096 tokens for a
 * smaller model. The exact numbers depend on n_layers, head_dim, and n_heads.
 * Our formula is general; the ratios are what matter.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * This table is the input that sizes the bytesIn/bytesOut of the KV-transfer
 * stage in the disaggregated prefill/decode experiments (D1/D2/C2). It shows
 * why GQA/MQA and FP8 are critical for fitting KV caches in GPU memory, and
 * why KV offloading to CPU/SSD tiers (C1) becomes necessary at long sequences.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch18-kv-cache/kv1-kv-cache-sizing.js
 * (No artifacts — this is a pure computation that prints a table.)
 * ============================================================================
 */

function kvCacheBytesPerToken(nLayers, nKvHeads, headDim, bytesPerElement) {
  // factor 2 for K and V
  return 2 * nLayers * nKvHeads * headDim * bytesPerElement;
}

function kvCacheBytesForSeq(nLayers, nKvHeads, headDim, bytesPerElement, seqLen) {
  return kvCacheBytesPerToken(nLayers, nKvHeads, headDim, bytesPerElement) * seqLen;
}

function formatBytes(bytes) {
  if (bytes >= 1e9) return (bytes / 1e9).toFixed(2) + " GB";
  if (bytes >= 1e6) return (bytes / 1e6).toFixed(2) + " MB";
  if (bytes >= 1e3) return (bytes / 1e3).toFixed(2) + " KB";
  return bytes + " B";
}

function main() {
  const N_LAYERS = 80;
  const HEAD_DIM = 128;
  const SEQ_LENS = [1024, 4096, 8192];

  const configs = [
    { name: "MHA",   nKvHeads: 32, bytesPerElement: 2,   precision: "FP16" },
    { name: "MHA",   nKvHeads: 32, bytesPerElement: 1,   precision: "FP8"  },
    { name: "MHA",   nKvHeads: 32, bytesPerElement: 0.5, precision: "INT4" },
    { name: "GQA-8", nKvHeads: 8,  bytesPerElement: 2,   precision: "FP16" },
    { name: "GQA-8", nKvHeads: 8,  bytesPerElement: 1,   precision: "FP8"  },
    { name: "GQA-4", nKvHeads: 4,  bytesPerElement: 2,   precision: "FP16" },
    { name: "GQA-4", nKvHeads: 4,  bytesPerElement: 1,   precision: "FP8"  },
    { name: "MQA",   nKvHeads: 1,  bytesPerElement: 2,   precision: "FP16" },
    { name: "MQA",   nKvHeads: 1,  bytesPerElement: 1,   precision: "FP8"  },
  ];

  const rows = [];
  for (const cfg of configs) {
    const bytesPerToken = kvCacheBytesPerToken(N_LAYERS, cfg.nKvHeads, HEAD_DIM, cfg.bytesPerElement);
    const seqSizes = {};
    for (const seqLen of SEQ_LENS) {
      seqSizes[seqLen] = kvCacheBytesForSeq(N_LAYERS, cfg.nKvHeads, HEAD_DIM, cfg.bytesPerElement, seqLen);
    }
    rows.push({
      architecture: cfg.name,
      precision: cfg.precision,
      nKvHeads: cfg.nKvHeads,
      bytesPerElement: cfg.bytesPerElement,
      bytesPerToken: bytesPerToken,
      bytesPerTokenHuman: formatBytes(bytesPerToken),
      seqLen_1024: formatBytes(seqSizes[1024]),
      seqLen_4096: formatBytes(seqSizes[4096]),
      seqLen_8192: formatBytes(seqSizes[8192]),
    });
  }

  // Compute reduction ratios vs MHA FP16 baseline
  const mhaFp16PerToken = kvCacheBytesPerToken(N_LAYERS, 32, HEAD_DIM, 2);
  const ratios = {};
  for (const cfg of configs) {
    const key = `${cfg.name}-${cfg.precision}`;
    const perToken = kvCacheBytesPerToken(N_LAYERS, cfg.nKvHeads, HEAD_DIM, cfg.bytesPerElement);
    ratios[key] = Number((perToken / mhaFp16PerToken).toFixed(4));
  }

  // Verify FP8 = half of FP16 for each architecture
  const fp8HalvesCorrect = {};
  for (const arch of ["MHA", "GQA-8", "GQA-4", "MQA"]) {
    const fp16 = kvCacheBytesPerToken(N_LAYERS, configs.find(c => c.name === arch && c.precision === "FP16").nKvHeads, HEAD_DIM, 2);
    const fp8  = kvCacheBytesPerToken(N_LAYERS, configs.find(c => c.name === arch && c.precision === "FP8").nKvHeads, HEAD_DIM, 1);
    fp8HalvesCorrect[arch] = Math.abs(fp8 - fp16 / 2) < 0.001;
  }

  // Verify GQA-8 = 1/4 of MHA (8/32 heads)
  const gqa8Fp16 = kvCacheBytesPerToken(N_LAYERS, 8, HEAD_DIM, 2);
  const gqa8RatioVsMha = gqa8Fp16 / mhaFp16PerToken;

  const summary = {
    experiment: "ch18-kv1-kv-cache-sizing",
    catalogId: "KV1",
    hypothesis: "KV cache = 2 × n_layers × n_kv_heads × head_dim × bytes_per_element × seq_len; GQA and FP8 reduce proportionally",
    params: { nLayers: N_LAYERS, headDim: HEAD_DIM, seqLens: SEQ_LENS },
    rows,
    reductionRatiosVsMhaFp16: ratios,
    verification: {
      fp8HalvesCorrectly: fp8HalvesCorrect,
      gqa8RatioVsMha: Number(gqa8RatioVsMha.toFixed(4)),
      gqa8RatioExpected: 8 / 32,
      gqa8RatioCorrect: Math.abs(gqa8RatioVsMha - 8 / 32) < 0.001,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
