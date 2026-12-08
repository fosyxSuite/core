import { getToken } from "../../gen/http";
import type { ApiErrorBody, CurrentUser, LogPage, OperationDetail } from "./types";

/** Fout van de operaties-API met statuscode. */
export class OperationsApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
    this.name = "OperationsApiError";
  }
}

async function call<T>(method: string, path: string): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" };
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  const res = await fetch(path, { method, headers });
  if (res.status === 401) window.dispatchEvent(new CustomEvent("auth:required"));
  if (!res.ok) {
    let msg = res.statusText;
    try { msg = ((await res.json()) as ApiErrorBody).error ?? msg; } catch { /* geen JSON */ }
    throw new OperationsApiError(res.status, msg);
  }
  return (await res.json()) as T;
}

export const operationsApi = {
  me: (): Promise<CurrentUser> => call("GET", "/api/v1/auth/me"),
  get: (id: string): Promise<OperationDetail> => call("GET", `/api/v1/operations/${encodeURIComponent(id)}`),
  logs: (id: string, step: number, after: string): Promise<LogPage> => {
    const q = new URLSearchParams({ limit: "50" });
    if (step > 0) q.set("step", String(step));
    if (after) q.set("after", after);
    return call("GET", `/api/v1/operations/${encodeURIComponent(id)}/logs?${q.toString()}`);
  },
  retry: (id: string): Promise<OperationDetail> => call("POST", `/api/v1/operations/${encodeURIComponent(id)}/retry`),
};
