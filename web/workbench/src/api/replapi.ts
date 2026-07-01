import { create, fromJson, toJson, type JsonValue } from "@bufbuild/protobuf";
import {
  CreateSessionResponseSchema,
  EvaluateRequestSchema,
  EvaluateResponseSchema,
  ListSessionsResponseSchema,
  type CreateSessionResponse,
  type EvaluateResponse,
  type ListSessionsResponse,
} from "replapi-types";

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly body: unknown,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

async function readJson(response: Response): Promise<unknown> {
  const text = await response.text();
  if (text.length === 0) {
    return undefined;
  }
  return JSON.parse(text) as unknown;
}

async function expectJson(response: Response): Promise<unknown> {
  const body = await readJson(response);
  if (!response.ok) {
    throw new ApiError(`HTTP ${response.status}`, response.status, body);
  }
  return body;
}

export async function listSessions(): Promise<ListSessionsResponse> {
  const response = await fetch("/api/sessions");
  const body = await expectJson(response);
  return fromJson(ListSessionsResponseSchema, body as JsonValue);
}

export async function createSession(): Promise<CreateSessionResponse> {
  const response = await fetch("/api/sessions", { method: "POST" });
  const body = await expectJson(response);
  return fromJson(CreateSessionResponseSchema, body as JsonValue);
}

export async function evaluateSource(sessionId: string, source: string): Promise<EvaluateResponse> {
  const request = create(EvaluateRequestSchema, { schemaVersion: 1, source });
  const response = await fetch(`/api/sessions/${encodeURIComponent(sessionId)}/evaluate`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(toJson(EvaluateRequestSchema, request)),
  });
  const body = await expectJson(response);
  return fromJson(EvaluateResponseSchema, body as JsonValue);
}
