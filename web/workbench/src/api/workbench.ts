export type HealthResponse = {
  ok: boolean;
  workspace: string;
  artifactsDir: string;
  sessionDbPath: string;
};

export type StatusSummary = {
  name: string;
  counts: Record<string, number>;
  statuses: Record<string, number>;
};

export type ValidationIssue = {
  severity: "error" | "warning" | "info" | string;
  code: string;
  path: string;
  entityId?: string;
  message: string;
};

export type ValidateResponse = {
  issues?: ValidationIssue[] | null;
};

export function validationIsOK(validation: ValidateResponse): boolean {
  return !(validation.issues ?? []).some((issue) => issue.severity === "error");
}

export type ProjectRequest = {
  path?: string;
  source?: string;
  sourceKind?: string;
};

async function postJson<T>(path: string, payload: unknown): Promise<T> {
  const response = await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  const body = (await response.json()) as unknown;
  if (!response.ok) {
    throw new Error(`HTTP ${response.status}: ${JSON.stringify(body)}`);
  }
  return body as T;
}

export async function getHealth(): Promise<HealthResponse> {
  const response = await fetch("/api/workbench/health");
  const body = (await response.json()) as unknown;
  if (!response.ok) {
    throw new Error(`HTTP ${response.status}: ${JSON.stringify(body)}`);
  }
  return body as HealthResponse;
}

export function validateProject(request: ProjectRequest): Promise<ValidateResponse> {
  return postJson<ValidateResponse>("/api/workbench/projects/validate", request);
}

export function getProjectStatus(request: ProjectRequest): Promise<StatusSummary> {
  return postJson<StatusSummary>("/api/workbench/projects/status", request);
}
