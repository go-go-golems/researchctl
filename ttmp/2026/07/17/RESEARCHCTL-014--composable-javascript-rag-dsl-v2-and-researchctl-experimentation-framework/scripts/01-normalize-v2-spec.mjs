#!/usr/bin/env node
// Design probe for RESEARCHCTL-014. This is not a production schema implementation.
// It tests three proposed v2 properties: recipe expansion, matrix expansion, and
// separation of semantic identity from display metadata.
import { createHash } from "node:crypto";

function canonical(value) {
  if (value === null || typeof value === "boolean" || typeof value === "string") return JSON.stringify(value);
  if (typeof value === "number") {
    if (!Number.isFinite(value)) throw new Error("non-finite number");
    return JSON.stringify(Object.is(value, -0) ? 0 : value);
  }
  if (Array.isArray(value)) return `[${value.map(canonical).join(",")}]`;
  if (typeof value === "object") {
    return `{${Object.keys(value).filter(k => value[k] !== undefined).sort().map(k => `${JSON.stringify(k)}:${canonical(value[k])}`).join(",")}}`;
  }
  throw new Error(`unsupported canonical value: ${typeof value}`);
}

function digest(value) {
  return `sha256:${createHash("sha256").update(canonical(value)).digest("hex")}`;
}

const variants = {
  raw: ["raw"],
  summary: ["summary"],
  rawSummary: ["raw", "summary"],
  rawQuestion: ["raw", "question"],
  all: ["raw", "summary", "question"],
};

const channelModes = ["lexical", "vector"];
const representationOrder = ["raw", "summary", "question"];

function compileVariant(name, representations, collapse) {
  const selected = representationOrder.filter(kind => representations.includes(kind));
  const channels = selected.flatMap(kind => channelModes.map(mode => ({
    id: `${kind}.${mode}`,
    operator: mode === "lexical" ? "retrieve.bm25/v1" : "retrieve.vector/v1",
    representation: kind,
    topK: 30,
  })));
  return {
    schemaVersion: "rag-pipeline-spec/v2",
    inputs: {
      corpus: { role: "corpus-snapshot", ref: "catalog:sol2/corpus-v1" },
      judgments: { role: "evaluation-dataset", ref: "catalog:sol2/judgments-v1" },
    },
    preparation: {
      units: { operator: "units.agents-view-runs/v1" },
      chunks: { operator: "chunks.recursive/v1", config: { maxRunes: 1200, overlapSpans: 0 } },
      representations: selected.map(kind => ({ kind, materializer: kind === "raw" ? "source/v1" : "generated/summary-v1" })),
      embedding: { operator: "embed.model/v1", model: "catalog:models/nomic-embed-v1" },
    },
    query: {
      channels,
      channelCollapse: { scope: collapse, representative: "score-then-id/v1" },
      fusion: { operator: "fuse.weighted-rrf/v1", rankConstant: 60 },
      hydration: { operator: "hydrate.source-evidence/v1", selection: "best-contribution-then-id/v1" },
      results: 5,
    },
    evaluation: {
      relevanceAt: "unit",
      measures: ["mrr", "recall@5", "ndcg@5"].sort(),
    },
  };
}

const executions = [];
for (const [variant, kinds] of Object.entries(variants)) {
  for (const collapse of ["chunk", "unit"]) {
    const semantic = compileVariant(variant, kinds, collapse);
    executions.push({
      variant,
      collapse,
      specificationId: digest(semantic),
      semantic,
      display: { name: `SOL2 ${variant} (${collapse})`, note: "display metadata is not semantic identity" },
    });
  }
}

if (executions.length !== 10) throw new Error(`expected 10 executions, got ${executions.length}`);
if (new Set(executions.map(x => x.specificationId)).size !== 10) throw new Error("matrix produced duplicate identities");
const first = executions[0];
const renamed = { ...first, display: { name: "Renamed", note: "changed" } };
if (digest(first.semantic) !== digest(renamed.semantic)) throw new Error("display metadata changed semantic identity");

process.stdout.write(`${JSON.stringify({
  schema: "researchctl-014-normalization-probe/v1",
  warning: "Design probe only; not the normative v2 schema.",
  executionCount: executions.length,
  uniqueSpecificationCount: new Set(executions.map(x => x.specificationId)).size,
  displayMetadataExcludedFromIdentity: true,
  executions: executions.map(({ variant, collapse, specificationId, semantic }) => ({
    variant,
    collapse,
    specificationId,
    representationKinds: semantic.preparation.representations.map(x => x.kind),
    channels: semantic.query.channels.map(x => x.id),
  })),
}, null, 2)}\n`);
