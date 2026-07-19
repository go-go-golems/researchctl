import { create, fromJson, toJson, type JsonValue } from "@bufbuild/protobuf";
import {
  BindingsResponseSchema,
  CreateSessionResponseSchema,
  DocsResponseSchema,
  EvaluateRequestSchema,
  EvaluateResponseSchema,
  ExportSessionResponseSchema,
  GetSessionResponseSchema,
  HistoryResponseSchema,
  ListSessionsResponseSchema,
  RestoreSessionResponseSchema,
  type BindingsResponse,
  type CreateSessionResponse,
  type DocsResponse,
  type EvaluateResponse,
  type ExportSessionResponse,
  type GetSessionResponse,
  type HistoryResponse,
  type ListSessionsResponse,
  type RestoreSessionResponse,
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

export async function getSession(sessionId: string): Promise<GetSessionResponse> {
  const response = await fetch(`/api/sessions/${encodeURIComponent(sessionId)}`);
  const body = await expectJson(response);
  return fromJson(GetSessionResponseSchema, body as JsonValue);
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

export async function restoreSession(sessionId: string): Promise<RestoreSessionResponse> {
  const response = await fetch(`/api/sessions/${encodeURIComponent(sessionId)}/restore`, { method: "POST" });
  const body = await expectJson(response);
  return fromJson(RestoreSessionResponseSchema, body as JsonValue);
}

export async function getHistory(sessionId: string): Promise<HistoryResponse> {
  const response = await fetch(`/api/sessions/${encodeURIComponent(sessionId)}/history`);
  const body = await expectJson(response);
  return fromJson(HistoryResponseSchema, body as JsonValue);
}

export async function getBindings(sessionId: string): Promise<BindingsResponse> {
  const response = await fetch(`/api/sessions/${encodeURIComponent(sessionId)}/bindings`);
  const body = await expectJson(response);
  return fromJson(BindingsResponseSchema, body as JsonValue);
}

export async function getDocs(sessionId: string): Promise<DocsResponse> {
  const response = await fetch(`/api/sessions/${encodeURIComponent(sessionId)}/docs`);
  const body = await expectJson(response);
  return fromJson(DocsResponseSchema, body as JsonValue);
}

export async function exportSession(sessionId: string): Promise<ExportSessionResponse> {
  const response = await fetch(`/api/sessions/${encodeURIComponent(sessionId)}/export`);
  const body = await expectJson(response);
  return fromJson(ExportSessionResponseSchema, body as JsonValue);
}
