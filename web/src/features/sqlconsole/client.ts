import { getToken } from "../../gen/http";
import type { ApiErrorBody, ClusterPageDto, HistoryPage, OpenInput, QueryInput, QueryResult, SessionView } from "./types";

const BASE = "/api/v1/databases/sqlconsole";

/** Fout van de console-API met statuscode en de melding van de server. */
export class ConsoleApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
    this.name = "ConsoleApiError";
  }
}

function authHeaders(json: boolean): Record<string, string> {
  const headers: Record<string, string> = { Accept: "application/json" };
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  if (json) headers["Content-Type"] = "application/json";
  return headers;
}

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, { method, headers: authHeaders(body !== undefined), body: body === undefined ? undefined : JSON.stringify(body) });
  if (res.status === 401) window.dispatchEvent(new CustomEvent("auth:required"));
  if (!res.ok) {
    let msg = res.statusText;
    try { msg = ((await res.json()) as ApiErrorBody).error ?? msg; } catch { /* geen JSON */ }
    throw new ConsoleApiError(res.status, msg);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

export const consoleApi = {
  clusters: (): Promise<ClusterPageDto> => call("GET", "/api/v1/databases/clusters?limit=200"),
  open: (input: OpenInput): Promise<SessionView> => call("POST", `${BASE}/sessions`, input),
  run: (id: string, input: QueryInput): Promise<QueryResult> => call("POST", `${BASE}/sessions/${encodeURIComponent(id)}/query`, input),
  close: (id: string): Promise<void> => call("DELETE", `${BASE}/sessions/${encodeURIComponent(id)}`),
  history: (cluster: number, limit: number): Promise<HistoryPage> => call("GET", `${BASE}/history?cluster=${cluster}&limit=${limit}`),
};

/** Sluit een sessie ook als het venster net sluit (keepalive overleeft het verlaten van de pagina). */
export function closeBeacon(id: string): void {
  try {
    void fetch(`${BASE}/sessions/${encodeURIComponent(id)}`, { method: "DELETE", headers: authHeaders(false), keepalive: true }).catch(() => undefined);
  } catch { /* venster sluit: niets meer te melden */ }
}
