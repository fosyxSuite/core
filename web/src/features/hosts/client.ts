import { getToken } from "../../gen/http";
import { isAdminLoginFailure } from "./cert_logic";
import type {
  ApiErrorBody, ContainerInfo, FixInput, HostCheckResult, HostDetail, HostHistory, HostInput, HostOverview, HostView, PermStatus,
  TokenSetupInput, TokenSetupResult,
} from "./types";

/** Fout van de host-API met statuscode en de volledige foutbody (code en fields). */
export class HostApiError extends Error {
  constructor(public status: number, public body: ApiErrorBody) {
    super(body.error ?? "Fout");
    this.name = "HostApiError";
  }
}

// Codes waarbij de uitleg 'Hoe maak ik een API-token aan?' helpt; de precieze meldingen (adres, certificaat, rechten) staan al in het formulier.
const HINT_CODES = [undefined, "token_ongeldig", "host_onbereikbaar", "max_een_host"];

const TOKEN_SETUP = "/api/v1/hosts/token-setup";

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" };
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) });
  // Token-setup geeft 401 bij een verkeerd Proxmox-wachtwoord: dat is geen verlopen sessie.
  if (res.status === 401 && path !== TOKEN_SETUP) window.dispatchEvent(new CustomEvent("auth:required"));
  if (!res.ok) {
    let parsed: ApiErrorBody = { error: res.statusText };
    try { parsed = (await res.json()) as ApiErrorBody; } catch { /* geen JSON */ }
    if (res.status === 401 && path === TOKEN_SETUP && !isAdminLoginFailure(parsed)) {
      window.dispatchEvent(new CustomEvent("auth:required"));
    }
    if (method === "POST" && path === "/api/v1/hosts" && HINT_CODES.includes(parsed.code)) {
      // Alleen code en status: nooit invoer of geheimen meesturen.
      window.dispatchEvent(new CustomEvent("hosts:connect-failed", { detail: { code: parsed.code, status: res.status } }));
    }
    throw new HostApiError(res.status, parsed);
  }
  if (res.status === 204) return undefined as T;
  const data = (await res.json()) as T;
  if (method === "POST" && path === "/api/v1/hosts") {
    const id = (data as { id?: number }).id;
    if (typeof id === "number") window.dispatchEvent(new CustomEvent("hosts:created", { detail: { id } }));
  }
  return data;
}

export const hostsApi = {
  list: (): Promise<HostView[]> => call("GET", "/api/v1/hosts"),
  overview: (): Promise<HostOverview> => call("GET", "/api/v1/hosts/overview"),
  get: (id: number): Promise<HostDetail> => call("GET", `/api/v1/hosts/${id}`),
  history: (id: number): Promise<HostHistory> => call("GET", `/api/v1/hosts/${id}/history`),
  check: (input: HostInput): Promise<HostCheckResult> => call("POST", "/api/v1/hosts/check", input),
  create: (input: HostInput): Promise<HostView> => call("POST", "/api/v1/hosts", input),
  remove: (id: number): Promise<void> => call("DELETE", `/api/v1/hosts/${id}`),
  containers: (id: number): Promise<ContainerInfo[]> => call("GET", `/api/v1/hosts/${id}/containers`),
  permissions: (id: number): Promise<PermStatus> => call("GET", `/api/v1/hosts/${id}/permissions`),
  fixPermissions: (id: number, input: FixInput): Promise<PermStatus> => call("POST", `/api/v1/hosts/${id}/permissions/fix`, input),
  tokenSetup: (input: TokenSetupInput): Promise<TokenSetupResult> => call("POST", TOKEN_SETUP, input),
};
