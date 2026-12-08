// Gegenereerd door DevTeam2 uit de Go-typen en spec.yaml. NIET MET DE HAND WIJZIGEN.

const KEY = "dt2_token";

/** Neemt #dt_token=<jwt> uit de URL over als sessie (direct-inloglinks) en haalt het uit de adresbalk. */
function consumeFragmentToken(): void {
  const m = /(?:^|[#&])dt_token=([^&]+)/.exec(window.location.hash || "");
  if (!m) return;
  setToken(decodeURIComponent(m[1]));
  const rest = window.location.hash.replace(/(?:^|[#&])dt_token=[^&]+/, "").replace(/^#&?/, "");
  history.replaceState(null, "", window.location.pathname + window.location.search + (rest ? "#" + rest : ""));
}

const store: { getItem(k: string): string | null; setItem(k: string, v: string): void; removeItem(k: string): void } =
  typeof localStorage !== "undefined" ? localStorage : (() => { const m = new Map<string, string>();
    return { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => { m.set(k, v); }, removeItem: (k: string) => { m.delete(k); } }; })();

export function getToken(): string | null { return store.getItem(KEY); }
export function setToken(t: string): void { store.setItem(KEY, t); }
export function clearToken(): void { store.removeItem(KEY); }

export class ApiError extends Error {
  constructor(public status: number, message: string) { super(message); this.name = "ApiError"; }
}

export type Query = Record<string, string | number | boolean | undefined | null>;

export async function request<T>(method: string, path: string, query?: Query, body?: unknown): Promise<T> {
  const qs = new URLSearchParams();
  for (const [k, v] of Object.entries(query || {})) if (v !== undefined && v !== null && v !== "") qs.set(k, String(v));
  const headers: Record<string, string> = { Accept: "application/json" };
  const tok = getToken();
  if (tok) headers.Authorization = "Bearer " + tok;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(path + (qs.toString() ? "?" + qs : ""), { method, headers, body: body === undefined ? undefined : JSON.stringify(body) });
  if (res.status === 401 && typeof window !== "undefined") window.dispatchEvent(new CustomEvent("auth:required"));
  if (!res.ok) {
    let msg = res.statusText;
    try { const j = await res.json(); msg = (j && (j.error || j.message)) || msg; } catch { /* geen JSON */ }
    throw new ApiError(res.status, msg);
  }
  if (res.status === 204) return undefined as T;
  const ct = res.headers.get("Content-Type") || "";
  return (ct.includes("json") ? await res.json() : await res.text()) as T;
}

if (typeof window !== "undefined") consumeFragmentToken();
