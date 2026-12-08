import { getToken } from "../../gen/http";
import type { ApiErrorBody, KeyCreated, KeyRow, NewUserInput, UserPage, UserPatch, UserRow } from "./types";

/** Fout van de gebruikers-API met statuscode en foutbody. */
export class UsersApiError extends Error {
  constructor(public status: number, public body: ApiErrorBody) {
    super(body.error ?? "Fout");
    this.name = "UsersApiError";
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
    throw new UsersApiError(res.status, parsed);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

export const usersApi = {
  list: (query: string): Promise<UserPage> => call("GET", `/api/v1/users?${query}`),
  create: (input: NewUserInput): Promise<UserRow> => call("POST", "/api/v1/users", input),
  patch: (id: number, input: UserPatch): Promise<UserRow> => call("PATCH", `/api/v1/users/${id}`, input),
  remove: (id: number): Promise<void> => call("DELETE", `/api/v1/users/${id}`),
  keys: (id: number): Promise<KeyRow[]> => call("GET", `/api/v1/users/${id}/api-keys`),
  createKey: (id: number, name: string): Promise<KeyCreated> => call("POST", `/api/v1/users/${id}/api-keys`, { name }),
  revokeKey: (id: number, keyId: number): Promise<void> => call("DELETE", `/api/v1/users/${id}/api-keys/${keyId}`),
};
