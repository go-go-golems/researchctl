export type StatusTone = "idle" | "running" | "ok" | "error";

export function statusTone(status: string | undefined): StatusTone {
  switch ((status ?? "").toLowerCase()) {
    case "ok":
    case "valid":
    case "success":
    case "ready":
      return "ok";
    case "running":
    case "loading":
    case "pending":
      return "running";
    case "error":
    case "invalid":
    case "failed":
      return "error";
    default:
      return "idle";
  }
}

export function formatMetric(value: number | string | undefined): string {
  if (typeof value === "undefined") {
    return "—";
  }
  if (typeof value === "string") {
    return value;
  }
  return new Intl.NumberFormat("en-US", { maximumFractionDigits: 2 }).format(value);
}

export function parseJsonResult(resultJson: string | undefined): unknown {
  if (!resultJson) {
    return undefined;
  }
  try {
    return JSON.parse(resultJson) as unknown;
  } catch {
    return resultJson;
  }
}
