import "./modules.css";
import { mountShell } from "../huisstijl/shell";
import { clearToken } from "../../gen/http";
import { ModuleApiError, modulesApi } from "./client";
import { apiMessage, failureMessage, installDecision, moduleStatus, pickHost, shouldPoll, statusIcon, statusLabel, stepLabel } from "./logic";
import type { HostOption, InstallView, ModuleView } from "./types";

const POLL_MS = 2000;
const LOAD_ERROR = "De modules konden niet worden geladen.";
const MVP_NOTE = "Het MVP van deze module is nog niet klaar.";

type State = {
  modules: ModuleView[];
  installs: Map<string, InstallView | null>;
  hosts: HostOption[];
  chosen: number | null;
  errors: Map<string, string>;
  statusFailed: Set<string>;
  timer: number | null;
};

function node<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function note(kind: string, text: string): HTMLElement {
  const n = node("p", "mods-note", text);
  n.dataset.kind = kind;
  n.setAttribute("role", kind === "error" ? "alert" : "status");
  return n;
}

function tags(items: string[], empty: string): HTMLElement {
  const box = node("div", "mods-tags");
  if (items.length === 0) box.append(node("span", "mods-meta", empty));
  for (const t of items) box.append(node("span", "mods-tag", t));
  return box;
}

function logList(inst: InstallView): HTMLElement {
  const ul = node("ul", "mods-log");
  ul.setAttribute("aria-label", "Installatielog");
  for (const l of inst.log) {
    const li = node("li", "", `${stepLabel(l.niveau)}${l.stap ? ` · ${l.stap}` : ""}: ${l.tekst}`);
    li.dataset.niveau = l.niveau;
    ul.append(li);
  }
  return ul;
}

function progress(inst: InstallView): HTMLElement {
  const wrap = node("div");
  const bar = node("div", "mods-progress");
  bar.setAttribute("role", "progressbar");
  bar.setAttribute("aria-valuemin", "0");
  bar.setAttribute("aria-valuemax", "100");
  bar.setAttribute("aria-valuenow", String(inst.voortgang));
  const fill = node("span");
  fill.style.width = `${Math.max(0, Math.min(100, inst.voortgang))}%`;
  bar.append(fill);
  wrap.append(node("p", "mods-meta", `${stepLabel(inst.status)}${inst.stap ? ` · ${inst.stap}` : ""}`), bar);
  return wrap;
}

/** Foutmelding bij een mislukte installatie-aanroep: eerst body.message, anders de standaardtekst. */
function startError(e: unknown): string {
  if (!(e instanceof ModuleApiError)) return apiMessage(null, 0);
  const msg = (e.body as { message?: string }).message;
  return msg && msg.trim() !== "" ? msg : apiMessage(e.body, e.status);
}

function statusFailedBox(st: State, m: ModuleView, repaint: () => void): HTMLElement {
  const box = node("div", "mods-statusfail");
  box.append(note("error", "Status kon niet worden opgehaald"));
  const b = node("button", "mods-btn", "Opnieuw proberen");
  b.type = "button";
  b.dataset.variant = "secondary";
  b.addEventListener("click", () => void reloadStatus(st, m, repaint));
  box.append(b);
  return box;
}

async function reloadStatus(st: State, m: ModuleView, repaint: () => void): Promise<void> {
  try {
    st.installs.set(m.naam, await modulesApi.status(m.naam));
    st.statusFailed.delete(m.naam);
  } catch {
    st.statusFailed.add(m.naam);
  }
  repaint();
  schedule(st, repaint);
}

function card(st: State, m: ModuleView, repaint: () => void): HTMLElement {
  const inst = st.installs.get(m.naam) ?? null;
  const status = moduleStatus(m, inst);
  const c = node("article", "mods-card");
  c.dataset.module = m.naam;
  c.dataset.status = status;
  const badge = node("span", "mods-status", `${statusIcon(status)} ${statusLabel(status)}`);
  badge.dataset.status = status;
  c.append(node("h2", "", m.naam), badge, node("p", "", m.beschrijving), node("p", "mods-meta", `Versie ${m.versie}`));
  c.append(tags(m.edities, "Geen edities"));
  c.append(node("p", "mods-meta", "Afhankelijkheden:"), tags(m.afhankelijkheden, "Geen"));
  if (status === "geinstalleerd") c.append(node("p", "mods-meta", `Geïnstalleerde versie: ${inst?.versie || m.versie}`));
  if (inst && (status === "bezig" || status === "mislukt")) c.append(progress(inst), logList(inst));
  const fail = failureMessage(status === "mislukt" ? inst : null) || st.errors.get(m.naam) || "";
  if (fail) { const e = node("p", "mods-error", fail); e.setAttribute("role", "alert"); c.append(e); }
  if (st.statusFailed.has(m.naam)) c.append(statusFailedBox(st, m, repaint));
  if (status === "binnenkort") c.append(node("p", "mods-hint", MVP_NOTE));
  const d = installDecision(m, status, st.hosts, pickHost(st.hosts, st.chosen));
  if (d.label) {
    const b = node("button", "mods-btn", d.label);
    b.type = "button";
    b.disabled = !d.enabled;
    if (!d.enabled) b.setAttribute("aria-disabled", "true");
    b.dataset.variant = status === "mislukt" ? "secondary" : "primary";
    b.addEventListener("click", () => { if (d.enabled) void start(st, m, repaint); });
    c.append(b);
  }
  if (d.hint) c.append(node("p", "mods-hint", d.hint));
  return c;
}

async function start(st: State, m: ModuleView, repaint: () => void): Promise<void> {
  const host = pickHost(st.hosts, st.chosen);
  if (host === null) return;
  st.errors.delete(m.naam);
  st.installs.set(m.naam, { id: 0, module: m.naam, versie: m.versie, host, status: "wacht", stap: "", voortgang: 0, log: [] });
  repaint();
  try {
    await modulesApi.install(m.naam, host, m.versie);
    st.installs.set(m.naam, await modulesApi.status(m.naam));
    st.statusFailed.delete(m.naam);
  } catch (e) {
    st.installs.set(m.naam, null);
    st.errors.set(m.naam, startError(e));
  }
  repaint();
  schedule(st, repaint);
}

async function refresh(st: State): Promise<void> {
  const open = [...st.installs.entries()].filter(([, v]) => v && shouldPoll([v])).map(([k]) => k);
  for (const naam of open) {
    try { st.installs.set(naam, await modulesApi.status(naam)); } catch { /* volgende ronde opnieuw */ }
  }
  if (open.length > 0) st.modules = (await modulesApi.list().catch(() => ({ items: st.modules, total: 0 }))).items;
}

function schedule(st: State, repaint: () => void): void {
  if (st.timer !== null || !shouldPoll([...st.installs.values()])) return;
  st.timer = window.setInterval(() => {
    if (!document.body.contains(root(st))) { stop(st); return; }
    void refresh(st).then(() => {
      repaint();
      if (!shouldPoll([...st.installs.values()])) stop(st);
    });
  }, POLL_MS);
}

function stop(st: State): void {
  if (st.timer !== null) window.clearInterval(st.timer);
  st.timer = null;
}

let rootEl: HTMLElement | null = null;
function root(_st: State): HTMLElement { return rootEl ?? document.body; }

function hostBar(st: State, repaint: () => void): HTMLElement {
  if (st.hosts.length === 0) return note("warn", "Koppel eerst een host om modules te installeren.");
  const bar = node("div", "mods-hostbar");
  const label = node("label", "", "Host");
  label.htmlFor = "mods-host";
  const sel = node("select");
  sel.id = "mods-host";
  if (st.hosts.length > 1) sel.append(new Option("Kies een host…", ""));
  for (const h of st.hosts) sel.append(new Option(h.naam, String(h.id), false, h.id === pickHost(st.hosts, st.chosen)));
  sel.disabled = st.hosts.length === 1;
  sel.addEventListener("change", () => { st.chosen = sel.value ? Number(sel.value) : null; repaint(); });
  bar.append(label, sel);
  return bar;
}

async function load(st: State): Promise<void> {
  const page = await modulesApi.list();
  const hosts = await modulesApi.hosts();
  st.modules = page.items;
  st.hosts = hosts;
  st.installs = new Map();
  st.statusFailed = new Set();
  for (const m of page.items) {
    if (!m.mvp_klaar || m.geinstalleerd) continue;
    try { st.installs.set(m.naam, await modulesApi.status(m.naam)); } catch { st.statusFailed.add(m.naam); }
  }
}

function paint(content: HTMLElement, st: State, repaint: () => void): void {
  const page = node("div", "mods-page");
  const grid = node("div", "mods-grid");
  for (const m of st.modules) grid.append(card(st, m, repaint));
  page.append(node("h1", "", "Modules"), node("p", "mods-lead", "Installeer de andere Fosyx-applicaties vanuit Core."), hostBar(st, repaint), grid);
  content.replaceChildren(page);
}

function showError(content: HTMLElement, retry: () => void): void {
  const page = node("div", "mods-page");
  const b = node("button", "mods-btn", "Opnieuw proberen");
  b.type = "button";
  b.addEventListener("click", retry);
  page.append(node("h1", "", "Modules"), note("error", LOAD_ERROR), b);
  content.replaceChildren(page);
}

/** Modulepagina van de Core-GUI (alleen admin). */
export async function renderModules(target: HTMLElement): Promise<void> {
  const shell = mountShell(target, {
    apps: { registry: [{ id: "core", name: "Core", href: "#/modules" }], allowedIds: ["core"] },
    userName: "Beheerder",
    appName: "Core",
    homeHref: "#/modules",
    sideLabel: "Core",
    sideItems: [
      { id: "hosts", label: "Hosts", href: "#/hosts" },
      { id: "monitoring", label: "Monitoring", href: "#/monitoring" },
      { id: "modules", label: "Modules", href: "#/modules", current: true },
    ],
    userActions: { logout: () => { clearToken(); window.location.hash = "#/login"; } },
  });
  rootEl = shell.content;
  const st: State = { modules: [], installs: new Map(), hosts: [], chosen: null, errors: new Map(), statusFailed: new Set(), timer: null };
  const repaint = (): void => paint(shell.content, st, repaint);
  const run = async (): Promise<void> => {
    stop(st);
    try {
      await load(st);
      repaint();
      schedule(st, repaint);
    } catch {
      showError(shell.content, () => void run());
    }
  };
  await run();
}
