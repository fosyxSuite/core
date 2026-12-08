import "./hosts.css";
import "./overview.css";
import type { FxNotice } from "../huisstijl/lib/index";
import { fetchMonitoring } from "../monitoring/client";
import type { HostMonitor } from "../monitoring/types";
import { hostsApi } from "./client";
import { mountHostsShell } from "./hosts_view";
import { formatBytes, statusLabel, usagePercent } from "./logic";
import { chartPoints, hostIdFromHash, hostUsage } from "./overview_logic";
import { mountPermsPanel } from "./perms_view";
import type { ContainerInfo, HistoryPoint, HostDetail } from "./types";

const W = 300;
const H = 80;

function node<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function card(title: string, ...kids: Node[]): HTMLElement {
  const c = node("section", "hosts-card");
  c.append(node("h2", "", title), ...kids);
  return c;
}

function chart(title: string, now: number, values: number[]): HTMLElement {
  const box = node("div", "hosts-chart");
  box.dataset.high = String(now >= 90);
  const head = node("div", "hosts-chart-title");
  head.append(node("strong", "", title), node("span", "", `${now}% nu`));
  const ns = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(ns, "svg");
  svg.setAttribute("viewBox", `0 0 ${W} ${H}`);
  svg.setAttribute("preserveAspectRatio", "none");
  svg.setAttribute("role", "img");
  svg.setAttribute("aria-label", `${title}: verloop van het laatste uur, nu ${now}%`);
  const line = document.createElementNS(ns, "polyline");
  line.setAttribute("points", chartPoints(values, W, H));
  svg.append(line);
  box.append(head, svg);
  return box;
}

function charts(d: HostDetail, pts: HistoryPoint[]): HTMLElement {
  const u = hostUsage(d);
  const wrap = node("div", "hosts-charts");
  wrap.append(
    chart("CPU", u.cpu, pts.map((p) => p.cpu)),
    chart("Geheugen", u.mem, pts.map((p) => p.geheugen)),
    chart("Schijf", u.disk, pts.map((p) => p.schijf)),
  );
  return wrap;
}

function containerTable(list: ContainerInfo[]): HTMLElement {
  if (list.length === 0) return node("p", "hosts-note", "Geen containers");
  const t = node("table", "hosts-net");
  const head = node("tr");
  for (const h of ["ID", "Naam", "Status", "CPU", "Geheugen"]) head.append(node("th", "", h));
  const thead = node("thead");
  thead.append(head);
  const body = node("tbody");
  for (const c of list) {
    const tr = node("tr");
    const mem = `${formatBytes(c.mem_used)} (${usagePercent(c.mem_used, c.mem_total)}%)`;
    for (const v of [String(c.id), c.name, c.status === "running" ? "Draait" : "Gestopt", `${c.cpu_pct.toFixed(1).replace(".", ",")}%`, mem]) tr.append(node("td", "", v));
    body.append(tr);
  }
  t.append(thead, body);
  const scroll = node("div", "hosts-scroll");
  scroll.append(t);
  return scroll;
}

function modulesCard(m: HostMonitor | undefined): HTMLElement {
  const kids: HTMLElement[] = [];
  const apps = m?.applicaties ?? [];
  const dbs = m?.databases ?? [];
  if (apps.length > 0) {
    const ul = node("ul", "hosts-list");
    for (const a of apps) ul.append(node("li", "", `${a.naam} (${a.niet_gezond ? "niet gezond" : a.containerstatus})`));
    kids.push(node("h3", "", "Fosyx-modules"), ul);
  }
  if (dbs.length > 0) {
    const ul = node("ul", "hosts-list");
    for (const c of dbs) ul.append(node("li", "", `${c.name} (${c.status}, ${c.nodes.length} nodes)`));
    kids.push(node("h3", "", "Databaseclusters"), ul);
  }
  if (kids.length === 0) kids.push(node("p", "hosts-note", "Geen Fosyx-modules of databaseclusters gevonden op deze host."));
  return card("Draait op deze host", ...kids);
}

async function optional<T>(p: Promise<T>): Promise<T | null> {
  try { return await p; } catch { return null; }
}

/** Monitoringpagina van één host (#/host-monitoring?id=N, alleen admin). */
export async function renderHostMonitor(target: HTMLElement): Promise<void> {
  const { content } = mountHostsShell(target);
  const notice = document.createElement("fx-notice") as FxNotice;
  const page = node("div", "hosts-page");
  const back = node("a", "hosts-link", "← Alle hosts");
  back.href = "#/hosts";
  page.append(back, notice);
  content.replaceChildren(page);
  const id = hostIdFromHash(window.location.hash);
  if (id === null) { notice.show("error", "Geen host gekozen."); return; }
  try {
    const d = await hostsApi.get(id);
    const [hist, conts, mon] = await Promise.all([
      optional(hostsApi.history(id)), optional(hostsApi.containers(id)), optional(fetchMonitoring()),
    ]);
    const head = node("div", "hosts-card hosts-head");
    head.dataset.status = d.status;
    const left = node("div");
    const badge = node("span", "hosts-badge", statusLabel(d.status));
    badge.dataset.status = d.status;
    left.append(node("h1", "", d.naam), node("p", "hosts-meta", d.label ? `${d.label} · ${d.adres}` : d.adres), badge);
    head.append(left, node("p", "hosts-note", `${conts ? conts.length : "–"} containers`));
    page.append(head);
    if (d.status === "offline") {
      const alert = node("div", "hosts-alert", "Deze host is offline. Hieronder staan de laatst bekende gegevens.");
      alert.setAttribute("role", "alert");
      page.append(alert);
    }
    const pts = hist && hist.status === "online" ? hist.punten : [];
    page.append(card("Gebruik (laatste uur)", pts.length > 0 || d.status === "online" ? charts(d, pts) : node("p", "hosts-note", "Geen verloop beschikbaar zolang de host offline is.")));
    page.append(card("Containers", conts ? containerTable(conts) : node("p", "hosts-note", "Containers zijn niet beschikbaar zolang de host offline is.")));
    page.append(modulesCard(mon?.find((m) => m.id === id)));
    const slot = node("div");
    page.append(slot);
    mountPermsPanel(slot, id);
  } catch (e) {
    notice.show("error", e instanceof Error ? e.message : "De host kon niet worden geladen.");
  }
}
