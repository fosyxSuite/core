import { getToken } from "../../gen/http";
import type { ClusterDetail, ClusterInput, ClusterPage, HostCapacity, InstallStarted, Proposal, ProposalInput } from "./types";

/** Fout van de databases-API: statuscode en de reden uit het antwoord. */
export class DbApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
    this.name = "DbApiError";
  }
}

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" };
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) });
  if (res.status === 401) window.dispatchEvent(new CustomEvent("auth:required"));
  if (!res.ok) {
    let msg = res.statusText;
    try { msg = ((await res.json()) as { error?: string }).error ?? msg; } catch { /* geen JSON */ }
    throw new DbApiError(res.status, msg);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

const base = "/api/v1/databases";

export const databasesApi = {
  listClusters: (): Promise<ClusterPage> => call("GET", `${base}/clusters`),
  getCluster: (id: number): Promise<ClusterDetail> => call("GET", `${base}/clusters/${id}`),
  startCluster: (id: number): Promise<unknown> => call("POST", `${base}/clusters/${id}/start`),
  stopCluster: (id: number): Promise<unknown> => call("POST", `${base}/clusters/${id}/stop`),
  removeCluster: (id: number): Promise<void> => call("DELETE", `${base}/clusters/${id}`),
  nodeAction: (id: number, node: number, action: "start" | "stop"): Promise<unknown> =>
    call("POST", `${base}/clusters/${id}/nodes/${node}/${action}`),
  versions: (): Promise<string[]> => call("GET", `${base}/sizing/versions`),
  hostCapacity: (host: number): Promise<HostCapacity | null> => call("GET", `${base}/sizing/host?host=${host}`),
  proposal: (input: ProposalInput): Promise<Proposal> => call("POST", `${base}/sizing/proposal`, input),
  create: (input: ClusterInput): Promise<InstallStarted> => call("POST", `${base}/clusters`, input),
  cleanup: (opId: string): Promise<unknown> => call("POST", `${base}/operations/${encodeURIComponent(opId)}/cleanup`),
  keep: (opId: string): Promise<unknown> => call("POST", `${base}/operations/${encodeURIComponent(opId)}/keep`),
};
