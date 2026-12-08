import "./dbmon.css";
import { fetchMonitoring } from "./client";
import { fetchTrend } from "./db_client";
import {
  SPARK_H, SPARK_W, TREND_REFRESH_MS, aggregateTrend, clusterStatusLabel, nodeStatusLabel, sparkPoints, statusLevel,
} from "./db_logic";
import { REFRESH_MS, formatPercent } from "./logic";
import type { DbCluster, TrendSeries } from "./db_types";

const SVG = "http://www.w3.org/2000/svg";

function node<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function badge(text: string, level: "ok" | "bad" | "neutral"): HTMLElement {
  const b = node("span", "mon-badge", text);
  b.dataset.level = level;
  return b;
}

function spark(title: string, values: number[], series: string): HTMLElement {
  const box = node("figure", "mdb-spark");
  const last = values.length > 0 ? values[values.length - 1]! : null;
  const label = last === null ? "geen metingen" : `nu ${formatPercent(last)}`;
  box.append(node("figcaption", "", `${title} · ${label}`));
  if (values.length === 0) {
    box.append(node("p", "mon-note", "Nog geen metingen in de laatste 24 uur."));
    return box;
  }
  const svg = document.createElementNS(SVG, "svg");
  svg.setAttribute("viewBox", `0 0 ${SPARK_W} ${SPARK_H}`);
  svg.setAttribute("role", "img");
  svg.setAttribute("aria-label", `${title} over de laatste 24 uur, ${label}`);
  svg.setAttribute("preserveAspectRatio", "none");
  const line = document.createElementNS(SVG, "polyline");
  line.setAttribute("points", sparkPoints(values, SPARK_W, SPARK_H));
  line.setAttribute("class", `mdb-line mdb-${series}`);
  line.setAttribute("fill", "none");
  line.setAttribute("vector-effect", "non-scaling-stroke");
  svg.append(line);
  box.append(svg);
  return box;
}

function nodeChips(c: DbCluster): HTMLElement {
  const row = node("ul", "mdb-nodes");
  for (const n of c.nodes) {
    const li = node("li", "mdb-node");
    li.append(node("span", "mdb-node-name", `Node ${n.seq}`), badge(nodeStatusLabel(n.status), statusLevel(n.status)));
    row.append(li);
  }
  if (c.nodes.length === 0) row.append(node("li", "mon-note", "Dit cluster heeft nog geen nodes."));
  return row;
}

function clusterCard(c: DbCluster, trend: TrendSeries | null | "error"): HTMLElement {
  const card = node("section", "mon-card");
  const head = node("div", "mon-head");
  head.append(node("h3", "mdb-title", c.name), badge(clusterStatusLabel(c.status), statusLevel(c.status)));
  card.append(head, nodeChips(c));
  const charts = node("div", "mdb-charts");
  if (trend === "error") charts.append(node("p", "mon-note", "De 24-uurstrend kon niet worden geladen."));
  else if (trend === null) charts.append(node("p", "mon-note", "Trend laden…"));
  else charts.append(spark("CPU", trend.cpu, "cpu"), spark("Geheugen", trend.mem, "mem"), spark("Schijf", trend.disk, "disk"));
  card.append(charts);
  return card;
}

/** Hangt het paneel 'Databaseclusters' (status per node en 24-uurstrend) onder de monitoringpagina; ververst zichzelf. */
export function attachDbPanel(root: HTMLElement): void {
  const page = root.querySelector(".mon-page");
  if (!page) return;
  const section = node("section", "mdb-section");
  section.setAttribute("aria-label", "Databaseclusters");
  section.append(node("h2", "mdb-heading", "Databaseclusters"));
  const body = node("div", "mdb-body");
  body.append(node("p", "mon-note", "Gegevens laden…"));
  section.append(body);
  page.append(section);

  const trends = new Map<number, { at: number; series: TrendSeries | "error" }>();
  let clusters: DbCluster[] = [];
  let busy = false;

  const paint = (): void => {
    if (clusters.length === 0) {
      const empty = node("div", "mon-empty");
      empty.append(node("p", "", "Nog geen databaseclusters"), node("p", "mon-note", "Installeer een cluster om de status hier te zien."));
      body.replaceChildren(empty);
      return;
    }
    body.replaceChildren(...clusters.map((c) => clusterCard(c, trends.get(c.id)?.series ?? null)));
  };

  const loadTrends = async (): Promise<void> => {
    for (const c of clusters) {
      const known = trends.get(c.id);
      if (known && known.series !== "error" && Date.now() - known.at < TREND_REFRESH_MS) continue;
      try {
        trends.set(c.id, { at: Date.now(), series: aggregateTrend(await fetchTrend(c.id)) });
      } catch {
        trends.set(c.id, { at: Date.now(), series: "error" });
      }
    }
  };

  const refresh = async (): Promise<void> => {
    if (busy) return;
    busy = true;
    try {
      const hosts = await fetchMonitoring();
      clusters = hosts.flatMap((h) => h.databases ?? []).filter((c, i, all) => all.findIndex((x) => x.id === c.id) === i);
      paint();
      await loadTrends();
      paint();
    } catch {
      if (clusters.length === 0) body.replaceChildren(node("p", "mon-note", "De databasestatus kon niet worden geladen."));
    } finally {
      busy = false;
    }
  };

  const timer = window.setInterval(() => {
    if (!section.isConnected) { window.clearInterval(timer); return; }
    void refresh();
  }, REFRESH_MS);
  void refresh();
}
