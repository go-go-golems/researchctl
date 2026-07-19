export type JsonObject = Record<string, unknown>;

export type CodesignEvent = {
  runId?: string;
  eventId?: string;
  eventType: string;
  tsNs: number;
  requestId?: string;
  taskId?: string;
  deviceId?: string;
  metadata?: JsonObject;
};

export type MetricResult = {
  id: string;
  value: unknown;
  unit?: string;
};

export type RunResult = {
  runId: string;
  events: CodesignEvent[];
  metrics: MetricResult[];
};

export type SweepCase = {
  caseId: string;
  runId: string;
  values?: JsonObject;
  manifest?: JsonObject;
  metrics: MetricResult[];
};

export type SweepResult = {
  sweepId: string;
  cases: SweepCase[];
};

export type MetricComparisonRow = {
  caseId: string;
  runId?: string;
  values?: JsonObject;
  metricValue: number;
  delta?: number;
  ratio?: number;
  improvement?: number;
};

export type MetricComparison = {
  metricId: string;
  baselineCase: string;
  rows: MetricComparisonRow[];
  reductions?: Record<string, number>;
};

export type TimelineRow = {
  label: string;
  start: number;
  duration: number;
  tone?: "accent" | "warn" | "blue";
  requestId?: string;
  taskId?: string;
  deviceId?: string;
};

export type EventFilter = Partial<Pick<CodesignEvent, "eventType" | "requestId" | "taskId" | "deviceId">>;

export type SchedulerDecisionRow = {
  tsNs: number;
  request: string;
  task: string;
  chosen: string;
  reason: string;
  scores: string;
};

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isEvent(value: unknown): value is CodesignEvent {
  return isRecord(value) && typeof value.eventType === "string" && typeof value.tsNs === "number";
}

function isMetric(value: unknown): value is MetricResult {
  return isRecord(value) && typeof value.id === "string" && Object.prototype.hasOwnProperty.call(value, "value");
}

export function isRunResult(value: unknown): value is RunResult {
  return isRecord(value)
    && typeof value.runId === "string"
    && Array.isArray(value.events)
    && value.events.every(isEvent)
    && Array.isArray(value.metrics)
    && value.metrics.every(isMetric);
}

export function isSweepResult(value: unknown): value is SweepResult {
  return isRecord(value)
    && typeof value.sweepId === "string"
    && Array.isArray(value.cases)
    && value.cases.every((item) => isRecord(item)
      && typeof item.caseId === "string"
      && typeof item.runId === "string"
      && Array.isArray(item.metrics)
      && item.metrics.every(isMetric));
}

export function isMetricComparison(value: unknown): value is MetricComparison {
  return isRecord(value)
    && typeof value.metricId === "string"
    && typeof value.baselineCase === "string"
    && Array.isArray(value.rows)
    && value.rows.every((row) => isRecord(row) && typeof row.caseId === "string" && typeof row.metricValue === "number");
}

export function extractRunResult(value: unknown): RunResult | undefined {
  if (isRunResult(value)) return value;
  if (!isRecord(value)) return undefined;
  for (const key of ["result", "runResult", "run", "codesignRun"] as const) {
    const found = extractRunResult(value[key]);
    if (found) return found;
  }
  return undefined;
}

export function extractSweepResult(value: unknown): SweepResult | undefined {
  if (isSweepResult(value)) return value;
  if (!isRecord(value)) return undefined;
  for (const key of ["result", "sweepResult", "sweep"] as const) {
    const candidate = value[key];
    if (isSweepResult(candidate)) return candidate;
    if (isRecord(candidate)) {
      const nested = extractSweepResult(candidate);
      if (nested) return nested;
    }
  }
  return undefined;
}

export function extractMetricComparison(value: unknown): MetricComparison | undefined {
  if (isMetricComparison(value)) return value;
  if (!isRecord(value)) return undefined;
  for (const key of ["result", "comparison", "metricComparison"] as const) {
    const candidate = value[key];
    if (isMetricComparison(candidate)) return candidate;
    if (isRecord(candidate)) {
      const nested = extractMetricComparison(candidate);
      if (nested) return nested;
    }
  }
  return undefined;
}

export function metricCards(metrics: MetricResult[]): Array<{ label: string; value: string | number | undefined }> {
  return metrics.flatMap((metric) => {
    if (typeof metric.value === "number" || typeof metric.value === "string") {
      return [{ label: withUnit(metric.id, metric.unit), value: metric.value }];
    }
    if (isRecord(metric.value)) {
      return Object.entries(metric.value).map(([key, value]) => ({
        label: withUnit(`${metric.id}.${key}`, metric.unit),
        value: typeof value === "number" || typeof value === "string" ? value : compact(value),
      }));
    }
    return [{ label: withUnit(metric.id, metric.unit), value: compact(metric.value) }];
  });
}

function withUnit(label: string, unit: string | undefined): string {
  return unit ? `${label} (${unit})` : label;
}

export function timelineRowsFromEvents(events: CodesignEvent[]): TimelineRow[] {
  const starts = new Map<string, CodesignEvent>();
  const rows: TimelineRow[] = [];
  for (const event of [...events].sort((a, b) => a.tsNs - b.tsNs)) {
    const key = eventKey(event);
    if (event.eventType === "task_started") {
      starts.set(key, event);
      continue;
    }
    if (event.eventType !== "task_completed") continue;
    const started = starts.get(key);
    const metadataDuration = numericMetadata(event, "durationNs");
    const start = started?.tsNs ?? Math.max(0, event.tsNs - metadataDuration);
    const duration = Math.max(1, event.tsNs - start || metadataDuration || 1);
    rows.push({
      label: `${event.deviceId || "device"} · ${event.taskId || event.requestId || "task"}`,
      start,
      duration,
      tone: toneForDevice(event.deviceId),
      requestId: event.requestId,
      taskId: event.taskId,
      deviceId: event.deviceId,
    });
  }
  return rows;
}

function eventKey(event: CodesignEvent): string {
  return `${event.requestId ?? ""}/${event.taskId ?? ""}/${event.deviceId ?? ""}`;
}

function numericMetadata(event: CodesignEvent, key: string): number {
  const value = event.metadata?.[key];
  return typeof value === "number" ? value : 0;
}

function toneForDevice(deviceId: string | undefined): "accent" | "warn" | "blue" {
  const id = (deviceId ?? "").toLowerCase();
  if (id.includes("gpu") || id.includes("accel")) return "blue";
  if (id.includes("mem") || id.includes("io")) return "warn";
  return "accent";
}

export function eventFilterOptions(events: CodesignEvent[], key: keyof EventFilter): string[] {
  return Array.from(new Set(events.map((event) => event[key]).filter((value): value is string => Boolean(value)))).sort();
}

export function filterEvents(events: CodesignEvent[], filter: EventFilter): CodesignEvent[] {
  return events.filter((event) => {
    if (filter.eventType && event.eventType !== filter.eventType) return false;
    if (filter.requestId && event.requestId !== filter.requestId) return false;
    if (filter.taskId && event.taskId !== filter.taskId) return false;
    if (filter.deviceId && event.deviceId !== filter.deviceId) return false;
    return true;
  });
}

export function eventRows(events: CodesignEvent[], limit = 100): Array<Record<string, string | number>> {
  return events.slice(0, limit).map((event) => ({
    tsNs: event.tsNs,
    type: event.eventType,
    request: event.requestId ?? "",
    task: event.taskId ?? "",
    device: event.deviceId ?? "",
    metadata: compact(event.metadata),
  }));
}

export function schedulerDecisionRows(events: CodesignEvent[]): SchedulerDecisionRow[] {
  return events.filter((event) => event.eventType === "scheduler_decision").map((event) => {
    const metadata = event.metadata ?? {};
    return {
      tsNs: event.tsNs,
      request: event.requestId ?? "",
      task: event.taskId ?? "",
      chosen: stringValue(metadata.chosenDevice) || event.deviceId || "",
      reason: stringValue(metadata.reason),
      scores: compactScores(metadata.candidateScores),
    };
  });
}

export function sweepRows(sweep: SweepResult): Array<Record<string, string | number>> {
  return sweep.cases.map((item) => ({
    case: item.caseId,
    run: item.runId,
    values: compact(item.values),
    metrics: item.metrics.map((metric) => `${metric.id}=${metricValue(metric.value)}${metric.unit ? ` ${metric.unit}` : ""}`).join(" · "),
  }));
}

export function comparisonRows(comparison: MetricComparison): Array<Record<string, string | number>> {
  return comparison.rows.map((row) => ({
    case: row.caseId,
    run: row.runId ?? "",
    value: row.metricValue,
    delta: row.delta ?? 0,
    ratio: row.ratio ?? 0,
    improvement: row.improvement ?? 0,
  }));
}

export function comparisonBars(comparison: MetricComparison): Array<{ label: string; value: number; tone?: "accent" | "warn" | "blue" }> {
  return comparison.rows.map((row, index) => ({
    label: row.caseId,
    value: row.metricValue,
    tone: row.caseId === comparison.baselineCase ? "warn" : index % 2 === 0 ? "accent" : "blue",
  }));
}

function metricValue(value: unknown): string {
  if (typeof value === "number") return String(Number(value.toFixed(3)));
  if (typeof value === "string") return value;
  return compact(value);
}

function stringValue(value: unknown): string {
  return typeof value === "string" ? value : value == null ? "" : String(value);
}

function compactScores(value: unknown): string {
  if (!isRecord(value)) return compact(value);
  return Object.entries(value)
    .map(([key, nested]) => `${key}:${typeof nested === "number" ? Number(nested.toFixed(2)) : String(nested)}`)
    .join(" · ");
}

function compact(value: unknown): string {
  if (value == null) return "";
  if (typeof value === "string") return value;
  if (typeof value === "number" || typeof value === "boolean") return String(value);
  try {
    return JSON.stringify(value);
  } catch {
    return String(value);
  }
}
