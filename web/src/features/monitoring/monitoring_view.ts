import "./monitoring.css";
import { mountShell } from "../huisstijl/shell";
import { clearToken } from "../../gen/http";
import { formatBytes, usagePercent } from "../hosts/logic";
import { fetchMonitoring } from "./client";
import { REFRESH_MS, alertText, containerLabel, countUnhealthy, formatPercent, healthLabel, hostStatusLabel } from "./logic";
import type { AppStatus, HostMonitor } from "./types";

function node<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function usage(used: number, total: number): string {
  if (total <= 0) return "–";
  return `${formatBytes(used)} van ${formatBytes(total)} (${usagePercent(used, total)}%)`;
}

function badge(text: string, level: "ok" | "bad" | "neutral"): HTMLElement {
  const b = node("span", "mon-badge", text);
  b.dataset.level = level;
  return b;
}

function nameCell(app: AppStatus): HTMLElement {
  const td = node("td");
  td.append(node("strong", "", app.naam));
  if (app.niet_gezond) td.append(document.createTextNode(" "), badge("⚠ Niet gezond", "bad"));
  return td;
}

function appRow(app: AppStatus): HTMLElement {
  const tr = node("tr");
  if (app.niet_gezond) tr.dataset.bad = "true";
  const health = badge(healthLabel(app.gezondheid), app.gezondheid === "healthy" ? "ok" : app.gezondheid === "unhealthy" ? "bad" : "neutral");
  const cont = badge(containerLabel(app.containerstatus), app.containerstatus === "running" ? "ok" : app.containerstatus === "stopped" ? "bad" : "neutral");
  const cells: Array<Node | string> = [cont, health, formatPercent(app.cpu_procent),
    usage(app.geheugen_gebruikt, app.geheugen_totaal), usage(app.schijf_gebruikt, app.schijf_totaal), app.versie || "–"];
  tr.append(nameCell(app));
  for (const c of cells) {
    const td = node("td");
    td.append(c);
    tr.append(td);
  }
  return tr;
}

function appTable(apps: AppStatus[]): HTMLElement {
  if (apps.length === 0) return node("p", "mon-note", "Geen applicaties gevonden op deze host.");
  const table = node("table", "mon-table");
  const head = node("tr");
  for (const h of ["Applicatie", "Container", "Gezondheid", "CPU", "Geheugen", "Schijf", "Versie"]) head.append(node("th", "", h));
  const thead = node("thead");
  thead.append(head);
  const body = node("tbody");
  body.append(...apps.map(appRow));
  table.append(thead, body);
  const scroll = node("div", "mon-scroll");
  scroll.append(table);
  return scroll;
}

function hostCard(h: HostMonitor): HTMLElement {
  const card = node("section", "mon-card");
  const head = node("div", "mon-head");
  head.append(node("h2", "", h.naam), badge(hostStatusLabel(h.status), h.status === "online" ? "ok" : "bad"));
  card.append(head);
  if (h.status !== "online") {
    card.append(node("p", "mon-note", "Deze host is onbereikbaar; de applicaties zijn nu niet te meten."));
  } else {
    card.append(appTable(h.applicaties));
  }
  return card;
}

function paint(panel: HTMLElement, hosts: HostMonitor[]): void {
  panel.setAttribute("aria-busy", "false");
  if (hosts.length === 0) {
    const empty = node("div", "mon-empty");
    empty.append(node("p", "", "Nog geen hosts"), node("p", "mon-note", "Koppel eerst een Proxmox-host onder Hosts."));
    panel.replaceChildren(empty);
    return;
  }
  const kids: HTMLElement[] = [];
  const text = alertText(countUnhealthy(hosts));
  if (text) {
    const alert = node("div", "mon-alert", `⚠ ${text}`);
    alert.setAttribute("role", "alert");
    kids.push(alert);
  }
  panel.replaceChildren(...kids, ...hosts.map(hostCard));
}

/** Monitoringscherm van de Core-GUI (alleen admin): ververst elke 15 s alleen het paneel. */
export async function renderMonitoring(target: HTMLElement): Promise<void> {
  const shell = mountShell(target, {
    apps: { registry: [{ id: "core", name: "Core", href: "#/monitoring" }], allowedIds: ["core"] },
    userName: "Beheerder",
    appName: "Core",
    homeHref: "#/hosts",
    sideLabel: "Core",
    sideItems: [
      { id: "hosts", label: "Hosts", href: "#/hosts" },
      { id: "monitoring", label: "Monitoring", href: "#/monitoring", current: true },
    ],
    userActions: { logout: () => { clearToken(); window.location.hash = "#/login"; } },
  });
  const panel = node("div", "mon-panel");
  panel.setAttribute("aria-busy", "true");
  panel.append(node("p", "mon-note", "Gegevens laden…"));
  const status = node("p", "mon-note mon-status");
  status.setAttribute("role", "status");
  const page = node("div", "mon-page");
  page.append(node("h1", "", "Monitoring"), status, panel);
  shell.content.replaceChildren(page);

  let busy = false;
  const refresh = async (): Promise<void> => {
    if (busy) return;
    busy = true;
    try {
      paint(panel, await fetchMonitoring());
      status.textContent = `Bijgewerkt om ${new Date().toLocaleTimeString("nl-NL")} · ververst elke 15 seconden`;
    } catch {
      panel.setAttribute("aria-busy", "false");
      status.textContent = "Verversen mislukt; nieuwe poging over 15 seconden.";
      if (panel.querySelector(".mon-card, .mon-empty") === null) panel.replaceChildren();
    } finally {
      busy = false;
    }
  };
  const timer = window.setInterval(() => {
    if (!shell.root.isConnected) { window.clearInterval(timer); return; }
    void refresh();
  }, REFRESH_MS);
  await refresh();
}
