import { databasesApi } from "./client";
import { badge, button, card, link, mountDbPage, node, pageHead, setBusy, showError, type Ctx } from "./dom";
import { clusterActions, clusterHostLabel, clusterStatusLabel } from "./logic";
import type { ClusterView } from "./types";

type Row = { c: ClusterView; host: string };

const WIZARD_LABEL = "Installatiewizard openen";

async function loadRows(): Promise<Row[]> {
  const page = await databasesApi.listClusters();
  return Promise.all(page.items.map(async (c) => {
    try { return { c, host: clusterHostLabel((await databasesApi.getCluster(c.id)).nodes) }; } catch { return { c, host: "—" }; }
  }));
}

async function run(ctx: Ctx, root: HTMLElement, id: number, ok: string, fn: () => Promise<unknown>): Promise<void> {
  setBusy(root, true);
  try {
    await fn();
    ctx.notice.show("success", ok);
  } catch (e) {
    showError(ctx, e);
  }
  await paint(ctx);
}

function confirmCell(ctx: Ctx, root: HTMLElement, cell: HTMLElement, r: Row, back: Node[]): void {
  cell.replaceChildren(
    node("span", "db-note", `${r.c.name} definitief verwijderen?`),
    button("Ja, verwijderen", "danger", () => void run(ctx, root, r.c.id, "Cluster verwijderd.", () => databasesApi.removeCluster(r.c.id))),
    button("Annuleren", "secondary", () => cell.replaceChildren(...back)),
  );
}

function actionCell(ctx: Ctx, root: HTMLElement, r: Row): HTMLElement {
  const cell = node("td", "db-row-actions");
  cell.dataset.label = "Acties";
  const a = clusterActions(r.c.status);
  const start = button("Start", "secondary", () => void run(ctx, root, r.c.id, "Cluster wordt gestart.", () => databasesApi.startCluster(r.c.id)));
  const stop = button("Stop", "secondary", () => void run(ctx, root, r.c.id, "Cluster wordt gestopt.", () => databasesApi.stopCluster(r.c.id)));
  const del = button("Verwijderen", "danger", () => confirmCell(ctx, root, cell, r, [start, stop, del]));
  for (const [b, on] of [[start, a.start], [stop, a.stop], [del, a.remove]] as const) if (!on) b.setAttribute("disabled", "");
  cell.append(start, stop, del);
  return cell;
}

function rowEl(ctx: Ctx, root: HTMLElement, r: Row): HTMLElement {
  const tr = node("tr");
  const name = node("td");
  name.dataset.label = "Naam";
  name.append(link(r.c.name, `#/databases/cluster?id=${r.c.id}`));
  const status = node("td");
  status.dataset.label = "Status";
  status.append(badge(clusterStatusLabel(r.c.status), r.c.status));
  const nodes = node("td", "", String(r.c.nodeCount));
  nodes.dataset.label = "Nodes";
  const host = node("td", "", r.host);
  host.dataset.label = "Host";
  tr.append(name, status, nodes, host, actionCell(ctx, root, r));
  return tr;
}

function table(ctx: Ctx, root: HTMLElement, rows: Row[]): HTMLElement {
  const t = node("table", "db-table");
  const head = node("tr");
  for (const h of ["Naam", "Status", "Nodes", "Host", "Acties"]) head.append(node("th", "", h));
  const thead = node("thead");
  thead.append(head);
  const body = node("tbody");
  body.append(...rows.map((r) => rowEl(ctx, root, r)));
  t.append(thead, body);
  const scroll = node("div", "db-scroll");
  scroll.append(t);
  return scroll;
}

function empty(): HTMLElement {
  const e = node("div", "db-empty");
  e.append(node("h2", "", "Nog geen clusters"), node("p", "db-lead", "Installeer je eerste YugabyteDB-cluster op een Core-host."),
    link(WIZARD_LABEL, "#/databases/new", "db-btn db-btn-primary"));
  return e;
}

async function paint(ctx: Ctx): Promise<void> {
  const rows = await loadRows();
  const body = rows.length === 0 ? empty() : card("Clusters", table(ctx, ctx.content, rows));
  ctx.content.replaceChildren(
    pageHead("Databases", "Clusters van je Fosyx-platform.", link(WIZARD_LABEL, "#/databases/new", "db-btn db-btn-primary")),
    ctx.notice,
    body,
  );
}

/** Clusteroverzicht (alleen admin). */
export async function renderOverview(target: HTMLElement): Promise<void> {
  await mountDbPage(target, paint);
}
