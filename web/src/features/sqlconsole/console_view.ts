import "./console.css";
import { mountShell } from "../huisstijl/shell";
import type { FxNotice } from "../huisstijl/lib/index";
import { clearToken } from "../../gen/http";
import { closeBeacon, ConsoleApiError, consoleApi } from "./client";
import {
  canRun, clusterLabel, consoleErrorText, DEFAULT_TIMEOUT, formatCell, historyLabel, historyStep, isConnectable,
  parseTimeout, resultSummary, ROW_LIMIT, truncationNotice,
} from "./logic";
import type { ClusterOption, HistoryItem, QueryResult, SessionView } from "./types";

function node<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function button(label: string, variant: string, onClick: () => void): HTMLElement {
  const b = document.createElement("fx-button");
  b.setAttribute("label", label);
  b.setAttribute("variant", variant);
  b.addEventListener("click", onClick);
  return b;
}

function field(label: string, input: HTMLElement): HTMLElement {
  const l = node("label", "sc-field");
  l.append(node("span", "", label), input);
  return l;
}

function input(placeholder: string): HTMLInputElement {
  const i = node("input");
  i.type = "text";
  i.autocomplete = "off";
  i.spellcheck = false;
  i.placeholder = placeholder;
  return i;
}

function errText(e: unknown): string {
  return e instanceof ConsoleApiError ? consoleErrorText(e.status, e.message) : "Er ging iets mis. Probeer het opnieuw.";
}

function resultTable(r: QueryResult): HTMLElement {
  const head = node("tr");
  for (const c of r.columns) { const th = node("th", "", c); th.scope = "col"; head.append(th); }
  const body = node("tbody");
  for (const row of r.rows) {
    const tr = node("tr");
    for (const v of row) tr.append(node("td", v === null || v === undefined ? "sc-null" : "", formatCell(v)));
    body.append(tr);
  }
  const table = node("table", "sc-table");
  const thead = node("thead");
  thead.append(head);
  table.append(thead, body);
  const scroll = node("div", "sc-scroll");
  scroll.tabIndex = 0;
  scroll.setAttribute("role", "region");
  scroll.setAttribute("aria-label", "Resultaat");
  scroll.append(table);
  return scroll;
}

/** Console-venster van de Core-GUI (alleen admin): cluster kiezen, verbinden, SQL uitvoeren, geschiedenis. */
export function renderConsole(target: HTMLElement): void {
  const notice = document.createElement("fx-notice") as FxNotice;
  const shell = mountShell(target, {
    apps: { registry: [{ id: "core", name: "Core", href: "#/sql" }], allowedIds: ["core"] },
    userName: "Beheerder",
    appName: "Core",
    homeHref: "#/hosts",
    sideLabel: "Core",
    sideItems: [
      { id: "hosts", label: "Hosts", href: "#/hosts" },
      { id: "monitoring", label: "Monitoring", href: "#/monitoring" },
      { id: "sqlconsole", label: "SQL-console", href: "#/sql", current: true },
    ],
    userActions: { logout: () => { clearToken(); window.location.hash = "#/login"; } },
  });

  let clusters: ClusterOption[] = [];
  let session: SessionView | null = null;
  let busy = false;
  let items: HistoryItem[] = [];
  let cursor = -1;
  let draft = "";

  const clusterSel = node("select");
  clusterSel.setAttribute("aria-label", "Cluster");
  const dbIn = input("standaard van het cluster");
  const userIn = input("standaard van het cluster");
  const timeoutIn = node("input");
  timeoutIn.type = "number"; timeoutIn.min = "1"; timeoutIn.max = "300"; timeoutIn.value = String(DEFAULT_TIMEOUT);
  const status = node("p", "sc-status", "Kies een cluster en verbind.");
  status.setAttribute("aria-live", "polite");
  const editor = node("textarea", "sc-editor");
  editor.spellcheck = false;
  editor.placeholder = "SELECT version();";
  editor.setAttribute("aria-label", "SQL-editor");
  const out = node("div", "sc-out");
  out.setAttribute("aria-live", "polite");
  const histList = node("ul", "sc-hist-list");
  const clusterId = (): number => Number(clusterSel.value);

  const showError = (text: string): void => { out.replaceChildren(node("p", "sc-error", text)); };

  async function closeCurrent(): Promise<void> {
    const s = session;
    session = null;
    if (!s) return;
    try { await consoleApi.close(s.id); } catch { closeBeacon(s.id); }
  }

  function drawHistory(): void {
    if (items.length === 0) { histList.replaceChildren(node("li", "sc-muted", "Nog geen opdrachten uitgevoerd.")); return; }
    histList.replaceChildren(...items.map((it, i) => {
      const li = node("li", "sc-hist-item");
      const pick = node("button", "sc-hist-pick" + (i === cursor ? " on" : ""));
      pick.type = "button";
      pick.title = it.sql;
      pick.append(document.createTextNode(historyLabel(it)),
        node("small", "", `${new Date(it.created_at).toLocaleString("nl-NL")} · ${it.database} · ${it.user} · ${it.duration_ms} ms`));
      pick.addEventListener("click", () => { cursor = i; editor.value = it.sql; drawHistory(); editor.focus(); });
      const again = node("button", "sc-again", "Opnieuw");
      again.type = "button";
      again.addEventListener("click", () => { editor.value = it.sql; void runSql(); });
      li.append(pick, again);
      return li;
    }));
  }

  async function loadHistory(): Promise<void> {
    if (!clusterId()) return;
    try { items = (await consoleApi.history(clusterId(), 50)).items; cursor = -1; drawHistory(); } catch { /* hulpmiddel: console blijft werken */ }
  }

  async function connect(): Promise<boolean> {
    if (!clusterId()) { showError("Kies eerst een cluster."); return false; }
    busy = true;
    status.textContent = "Verbinden…";
    await closeCurrent();
    try {
      session = await consoleApi.open({ cluster_id: clusterId(), database: dbIn.value.trim(), user: userIn.value.trim() });
      dbIn.value = session.database;
      userIn.value = session.user;
      status.textContent = `Verbonden met ${session.database} als ${session.user}.`;
      out.replaceChildren();
      return true;
    } catch (e) {
      status.textContent = "Niet verbonden.";
      showError(errText(e));
      return false;
    } finally { busy = false; }
  }

  function showResult(r: QueryResult): void {
    if (r.status === "ERROR") {
      out.replaceChildren(node("p", "sc-error", r.error || "Onbekende fout"), node("p", "sc-time", `Na ${resultSummary(0, r.duration_ms).replace(/^0 rijen in /, "")}`));
      return;
    }
    const kids: HTMLElement[] = [node("p", "sc-summary", resultSummary(r.row_count, r.duration_ms))];
    const cut = truncationNotice(r.truncated, ROW_LIMIT);
    if (cut) kids.push(node("p", "sc-muted", cut));
    if (r.message) kids.push(node("p", "sc-muted", r.message));
    if (r.columns.length > 0) kids.push(resultTable(r));
    out.replaceChildren(...kids);
  }

  async function runSql(retry = true): Promise<void> {
    if (busy || !canRun(editor.value, busy)) return;
    if (!session && !(await connect())) return;
    busy = true;
    out.replaceChildren(node("p", "sc-muted", "Opdracht wordt uitgevoerd…"));
    try {
      showResult(await consoleApi.run(session!.id, { sql: editor.value, limit: 0, timeout_seconds: parseTimeout(timeoutIn.value) }));
    } catch (e) {
      busy = false;
      if (retry && e instanceof ConsoleApiError && e.status === 404) { session = null; await runSql(false); return; }
      showError(errText(e));
    } finally { busy = false; }
    await loadHistory();
  }

  editor.addEventListener("keydown", (e) => {
    if ((e.ctrlKey || e.metaKey) && e.key === "Enter") { e.preventDefault(); void runSql(); return; }
    if (e.altKey && (e.key === "ArrowUp" || e.key === "ArrowDown")) {
      e.preventDefault();
      if (cursor === -1) draft = editor.value;
      cursor = historyStep(cursor, items.length, e.key === "ArrowUp" ? "older" : "newer");
      editor.value = cursor === -1 ? draft : (items[cursor]?.sql ?? "");
      drawHistory();
    }
  });
  clusterSel.addEventListener("change", () => { void closeCurrent().then(() => { status.textContent = "Kies een cluster en verbind."; return loadHistory(); }); });

  const leave = (): void => { if (session) { closeBeacon(session.id); session = null; } };
  const onHash = (): void => {
    if (!root.isConnected) { leave(); window.removeEventListener("hashchange", onHash); window.removeEventListener("pagehide", leave); }
  };
  window.addEventListener("pagehide", leave);
  window.addEventListener("hashchange", onHash);

  const target1 = node("section", "sc-card sc-target");
  target1.setAttribute("aria-label", "Verbinding");
  target1.append(field("Cluster", clusterSel), field("Database", dbIn), field("Gebruiker", userIn), field("Time-out (s)", timeoutIn),
    button("Verbinden", "secondary", () => { void connect().then(loadHistory); }));
  const bar = node("div", "sc-bar");
  bar.append(button("Uitvoeren", "primary", () => { void runSql(); }), button("Wissen", "secondary", () => { editor.value = ""; cursor = -1; editor.focus(); }),
    node("span", "sc-hint", "Ctrl+Enter voert uit · Alt+↑/↓ bladert door eerdere opdrachten"));
  const work = node("section", "sc-card");
  work.append(editor, bar, out);
  const hist = node("aside", "sc-card sc-hist");
  hist.setAttribute("aria-label", "Geschiedenis");
  hist.append(node("h2", "", "Geschiedenis"), histList);
  const main = node("div", "sc-main");
  main.append(work, hist);
  const head = node("div");
  head.append(node("h1", "", "SQL-console"), status);
  const root = node("div", "sc");
  root.append(head, notice, target1, main);
  shell.content.replaceChildren(root);
  drawHistory();

  void consoleApi.clusters().then((p) => {
    clusters = p.items;
    if (clusters.length === 0) { showError("Er zijn nog geen databaseclusters."); return; }
    clusterSel.replaceChildren(...clusters.map((c) => {
      const o = node("option", "", clusterLabel(c));
      o.value = String(c.id);
      o.disabled = !isConnectable(c.status);
      return o;
    }));
    const first = clusters.find((c) => isConnectable(c.status)) ?? clusters[0]!;
    clusterSel.value = String(first.id);
    void loadHistory();
  }).catch((e: unknown) => showError(errText(e)));
}
