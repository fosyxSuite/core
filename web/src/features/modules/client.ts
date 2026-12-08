import { getToken } from "../../gen/http";
import type { ApiErrorBody, HostOption, InstallStarted, InstallView, ModulePage } from "./types";

/** Fout van de module-API met statuscode en body. */
export class ModuleApiError extends Error {
  constructor(public status: number, public body: ApiErrorBody) {
    super(body.error ?? "Fout");
    this.name = "ModuleApiError";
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
    let parsed: ApiErrorBody = { error: res.statusText };
    try { parsed = (await res.json()) as ApiErrorBody; } catch { /* geen JSON */ }
    throw new ModuleApiError(res.status, parsed);
  }
  return (await res.json()) as T;
}

const enc = encodeURIComponent;

export const modulesApi = {
  list: (): Promise<ModulePage> => call("GET", "/api/v1/modules"),
  hosts: async (): Promise<HostOption[]> => {
    const hs = await call<Array<{ id: number; naam: string }>>("GET", "/api/v1/hosts");
    return hs.map((h) => ({ id: h.id, naam: h.naam }));
  },
  install: (naam: string, host: number, versie: string): Promise<InstallStarted> =>
    call("POST", `/api/v1/modules/${enc(naam)}/install`, { host, versie }),
  status: (naam: string): Promise<InstallView | null> => call("GET", `/api/v1/modules/${enc(naam)}/install`),
};
