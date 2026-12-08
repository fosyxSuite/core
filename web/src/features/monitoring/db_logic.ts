import type { TrendPoint, TrendSeries } from "./db_types";

export const TREND_REFRESH_MS = 300000;
export const MAX_TREND_PAGES = 26;
export const SPARK_W = 240;
export const SPARK_H = 48;

/** Nederlands label van een nodestatus: UP "Actief", DOWN "Gestopt", UNHEALTHY "Niet gezond", anders "Onbekend". */
export function nodeStatusLabel(status: string): string {
  switch (status) {
    case "UP": return "Actief";
    case "DOWN": return "Gestopt";
    case "UNHEALTHY": return "Niet gezond";
    default: return "Onbekend";
  }
}

/** Label van een clusterstatus: RUNNING "Actief", DEGRADED "Verminderd", STOPPED "Gestopt", PROVISIONING "Wordt aangemaakt", FAILED "Mislukt", DELETING "Wordt verwijderd", anders "Onbekend". */
export function clusterStatusLabel(status: string): string {
  const labels: Record<string, string> = {
    RUNNING: "Actief", DEGRADED: "Verminderd", STOPPED: "Gestopt",
    PROVISIONING: "Wordt aangemaakt", FAILED: "Mislukt", DELETING: "Wordt verwijderd",
  };
  return labels[status] ?? "Onbekend";
}

/** Niveau voor de badgekleur: UP/RUNNING "ok"; DOWN/UNHEALTHY/DEGRADED/FAILED "bad"; al het andere "neutral". */
export function statusLevel(status: string): "ok" | "bad" | "neutral" {
  if (status === "UP" || status === "RUNNING") return "ok";
  if (["DOWN", "UNHEALTHY", "DEGRADED", "FAILED"].includes(status)) return "bad";
  return "neutral";
}

/**
 * Maakt van trendpunten (alle nodes door elkaar) één reeks per meettijdstip: groepeer op `at` (zelfde tekst),
 * sorteer oplopend op tijd. Per groep: cpu = gemiddelde van cpuPercent; mem = som(memUsed) / som(memTotal) * 100;
 * disk = som(diskUsed) / som(diskTotal) * 100 (totaal 0 geeft 0). Alle waarden begrensd op 0..100 en op één decimaal afgerond.
 * Geen punten: { times: [], cpu: [], mem: [], disk: [] }.
 */
export function aggregateTrend(points: TrendPoint[]): TrendSeries {
  type Acc = { cpuSum: number; count: number; memUsed: number; memTotal: number; diskUsed: number; diskTotal: number };
  const groups = new Map<string, Acc>();

  for (const p of points) {
    let g = groups.get(p.at);
    if (!g) {
      g = { cpuSum: 0, count: 0, memUsed: 0, memTotal: 0, diskUsed: 0, diskTotal: 0 };
      groups.set(p.at, g);
    }
    g.cpuSum += p.cpuPercent;
    g.count += 1;
    g.memUsed += p.memUsed;
    g.memTotal += p.memTotal;
    g.diskUsed += p.diskUsed;
    g.diskTotal += p.diskTotal;
  }

  const times = [...groups.keys()].sort((a, b) => {
    const ta = Date.parse(a);
    const tb = Date.parse(b);
    if (Number.isFinite(ta) && Number.isFinite(tb) && ta !== tb) return ta - tb;
    return a < b ? -1 : a > b ? 1 : 0;
  });

  const clamp = (v: number): number => Math.round(Math.min(100, Math.max(0, v)) * 10) / 10;
  const ratio = (used: number, total: number): number => (total === 0 ? 0 : clamp((used / total) * 100));

  const cpu: number[] = [];
  const mem: number[] = [];
  const disk: number[] = [];

  for (const t of times) {
    const g = groups.get(t) as Acc;
    cpu.push(clamp(g.cpuSum / g.count));
    mem.push(ratio(g.memUsed, g.memTotal));
    disk.push(ratio(g.diskUsed, g.diskTotal));
  }

  return { times, cpu, mem, disk };
}

/**
 * Punten voor een SVG-polyline van `values` (procenten 0..100) in een vlak van width x height: x verdeeld gelijkmatig van
 * 0 tot width (één waarde: x = width / 2), y = height - value / 100 * height (waarden buiten 0..100 begrenzen).
 * Formaat "x,y x,y" met hooguit 1 decimaal, bv. [0, 100] bij 100x50 geeft "0,50 100,0". Geen waarden: "".
 */
export function sparkPoints(values: number[], width: number, height: number): string {
  const n = values.length;
  if (n === 0) return "";
  const round1 = (v: number): number => Math.round(v * 10) / 10;
  const parts: string[] = [];
  for (let i = 0; i < n; i++) {
    const x = n === 1 ? width / 2 : (i * width) / (n - 1);
    const pct = Math.min(100, Math.max(0, values[i]));
    const y = height - (pct / 100) * height;
    parts.push(`${round1(x)},${round1(y)}`);
  }
  return parts.join(" ");
}
