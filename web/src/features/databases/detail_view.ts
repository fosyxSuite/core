import { databasesApi } from "./client";
import { badge, button, card, link, mountDbPage, node, pageHead, setBusy, showError, type Ctx } from "./dom";
import { clusterActions, clusterStatusLabel, connectionInfo, formatMb, nodeActions, totalResources } from "./logic";
import type { ClusterDetail } from "./types";

function clusterId(): number {
  const m = /[?&]id=(\d+)/.exec(window.location.hash);
  return m ? Number(m[1]) : 0;
}

async function act(ctx: Ctx, fn: () => Promise<unknown>, ok: string): Promise<void> {
  setBusy(ctx.content, true);
  try { await fn(); ctx.notice.show("success", ok); } catch (e) { showError(ctx, e); }
  await paint(ctx);
}

function resources(d: ClusterDetail): HTMLElement {
  const t = totalResources(d.nodes);
  const grid = node("div", "db-stats");
  const items: Array<[string, string]> = [["vCPU", String(t.vcpu)], ["Geheugen", formatMb(t.memoryMb)], ["Schijf", `${t.diskGb} GB`], ["Replicatiefactor", String(d.replicationFactor)]];
  for (const [k, v] of items) { const s = node("div", "db-stat"); s.append(node("strong", "", v), node("span", "db-note", k)); grid.append(s); }
  return card("Resources", grid);
}

function nodesCard(ctx: Ctx, d: ClusterDetail): HTMLElement {
  const t = node("table", "db-table");
  const head = node("tr");
  for (const h of ["Node", "Status", "Host", "IP", "Acties"]) head.append(node("th", "", h));
  const thead = node("thead");
  thead.append(head);
  const body = node("tbody");
  for (const n of d.nodes) {
    const tr = node("tr");
    const cells: Array<[string, HTMLElement | string]> = [["Node", `#${n.seq}`], ["Status", badge(clusterStatusLabel(n.status), n.status)], ["Host", n.proxmoxNode || "—"], ["IP", n.ip || "—"]];
    for (const [label, v] of cells) { const td = node("td"); td.dataset.label = label; td.append(v); tr.append(td); }
    const a = nodeActions(n.status);
    const acts = node("td", "db-row-actions");
    acts.dataset.label = "Acties";
    const start = button("Start", "secondary", () => void act(ctx, () => databasesApi.nodeAction(d.id, n.id, "start"), `Node #${n.seq} wordt gestart.`));
    const stop = button("Stop", "secondary", () => void act(ctx, () => databasesApi.nodeAction(d.id, n.id, "stop"), `Node #${n.seq} wordt gestopt.`));
    if (!a.start) start.setAttribute("disabled", "");
    if (!a.stop) stop.setAttribute("disabled", "");
    acts.append(start, stop);
    tr.append(acts);
    body.append(tr);
  }
  t.append(thead, body);
  const scroll = node("div", "db-scroll");
  scroll.append(t);
  return card("Nodes", scroll);
}

function connectionCard(d: ClusterDetail): HTMLElement {
  const dl = node("dl", "db-dl");
  for (const r of connectionInfo(d)) { const row = node("div"); row.append(node("dt", "", r.label), node("dd", "db-mono", r.value)); dl.append(row); }
  return card("Verbinding", dl, node("p", "db-note", "Het wachtwoord wordt niet bewaard; het is eenmalig zichtbaar bij het aanmaken van een database."));
}

async function paint(ctx: Ctx): Promise<void> {
  const id = clusterId();
  const d = await databasesApi.getCluster(id);
  const a = clusterActions(d.status);
  const start = button("Start cluster", "secondary", () => void act(ctx, () => databasesApi.startCluster(id), "Cluster wordt gestart."));
  const stop = button("Stop cluster", "secondary", () => void act(ctx, () => databasesApi.stopCluster(id), "Cluster wordt gestopt."));
  if (!a.start) start.setAttribute("disabled", "");
  if (!a.stop) stop.setAttribute("disabled", "");
  const head = pageHead(d.name, `YugabyteDB ${d.version} · ${d.nodeCount} node(s)`, badge(clusterStatusLabel(d.status), d.status), start, stop, link("Overzicht", "#/databases", "db-btn"));
  ctx.content.replaceChildren(head, ctx.notice, resources(d), nodesCard(ctx, d), connectionCard(d));
}

/** Clusterdetails (alleen admin): #/databases/cluster?id=N. */
export async function renderDetail(target: HTMLElement): Promise<void> {
  await mountDbPage(target, paint);
}
