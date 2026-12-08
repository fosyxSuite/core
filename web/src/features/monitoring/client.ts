import { getToken } from "../../gen/http";
import type { HostMonitor } from "./types";

/** Haalt de monitoringgegevens op; bij 401 volgt het event "auth:required". */
export async function fetchMonitoring(): Promise<HostMonitor[]> {
  const headers: Record<string, string> = { Accept: "application/json" };
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  const res = await fetch("/api/v1/monitoring", { headers });
  if (res.status === 401) window.dispatchEvent(new CustomEvent("auth:required"));
  if (!res.ok) throw new Error(`Monitoring ophalen mislukt (${res.status})`);
  return (await res.json()) as HostMonitor[];
}
