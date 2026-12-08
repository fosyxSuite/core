import { getToken } from "../../gen/http";
import { MAX_TREND_PAGES } from "./db_logic";
import type { TrendPage, TrendPoint } from "./db_types";

async function getJson<T>(path: string): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" };
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  const res = await fetch(path, { headers });
  if (res.status === 401) window.dispatchEvent(new CustomEvent("auth:required"));
  if (!res.ok) throw new Error(`Trend ophalen mislukt (${res.status})`);
  return (await res.json()) as T;
}

/** Haalt de metingen van de laatste 24 uur van een cluster op, pagina voor pagina (één uurbucket per pagina). */
export async function fetchTrend(clusterId: number): Promise<TrendPoint[]> {
  const all: TrendPoint[] = [];
  let after = "";
  for (let i = 0; i < MAX_TREND_PAGES; i++) {
    const q = after ? `?after=${encodeURIComponent(after)}` : "";
    const page = await getJson<TrendPage>(`/api/v1/databases/clusters/${clusterId}/health/trend${q}`);
    all.push(...page.items);
    if (!page.next) break;
    after = page.next;
  }
  return all;
}
