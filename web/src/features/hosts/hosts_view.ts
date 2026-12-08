import "./hosts.css";
import "./overview.css";
import { mountShell } from "../huisstijl/shell";
import type { FxNotice } from "../huisstijl/lib/index";
import { clearToken } from "../../gen/http";
import { operationsApi } from "../operations/client";
import { hostsApi } from "./client";
import { buildLinkForm } from "./link_view";
import { formatBytes, statusLabel, usagePercent } from "./logic";
import { freeLabel } from "./overview_logic";
import type { Capaciteit, HostView, Resource } from "./types";

type Ctx = { content: HTMLElement; notice: FxNotice; list: HTMLElement; tiles: HTMLElement; onAdd: () => void };
type Me = { username: string; role: string };

function node<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function button(label: string, variant: string, onClick: () => void, type = "button"): HTMLElement {
  const b = document.createElement("fx-button");
  b.setAttribute("label", label);
  b.setAttribute("variant", variant);
  b.setAttribute("type", type);
  b.addEventListener("click", onClick);
  return b;
}

/** Schil van de Core-pagina's (Hosts en hostmonitoring). Met `me`: naam en rol van de sessie; 'Hosts' alleen voor admin. */
export function mountHostsShell(target: HTMLElement, me?: Me): { content: HTMLElement } {
  const admin = !me || me.role === "admin";
  const items = [
    { id: "hosts", label: "Hosts", href: "#/hosts", current: true },
    { id: "monitoring", label: "Monitoring", href: "#/monitoring" },
  ];
  const shell = mountShell(target, {
    apps: { registry: [{ id: "core", name: "Core", href: "#/hosts" }], allowedIds: ["core"] },
    userName: me?.username || "Beheerder",
    appName: "Core",
    homeHref: admin ? "#/hosts" : "#/",
    sideLabel: "Core",
    sideItems: admin ? items : items.slice(1).map((i) => ({ ...i, current: false })),
    userActions: { logout: () => { clearToken(); window.location.hash = "#/login"; } },
  });
  return { content: shell.content };
}

function bar(label: string, pct: number, text: string): HTMLElement {
  const wrap = node("div");
  const lab = node("div", "hosts-bar-label");
  lab.append(node("span", "", label), node("span", "", text));
  const track = node("div", "hosts-bar");
  track.setAttribute("role", "progressbar");
  track.setAttribute("aria-label", label);
  track.setAttribute("aria-valuemin", "0");
  track.setAttribute("aria-valuemax", "100");
  track.setAttribute("aria-valuenow", String(pct));
  track.dataset.level = pct >= 90 ? "high" : "ok";
  const fill = node("span");
  fill.style.width = `${pct}%`;
  track.append(fill);
  wrap.append(lab, track);
  return wrap;
}

function bytesBar(label: string, r: Resource): HTMLElement {
  const pct = usagePercent(r.gebruikt, r.totaal);
  return bar(label, pct, `${formatBytes(r.gebruikt)} van ${formatBytes(r.totaal)} (${pct}%)`);
}

function cpuBar(r: Resource): HTMLElement {
  const pct = usagePercent(r.gebruikt, r.totaal);
  return bar("CPU", pct, `${pct}% van ${String(r.totaal).replace(".", ",")} kernen`);
}

function tile(value: string, label: string, hint: string): HTMLElement {
  const t = node("div", "hosts-tile");
  const row = node("div", "hosts-tile-row");
  row.append(node("span", "hosts-tile-label", label), node("strong", "", value));
  t.append(row, node("small", "hosts-tile-hint", hint));
  return t;
}

function paintTiles(el: HTMLElement, online: number, offline: number, tot: Capaciteit): void {
  const none = online + offline === 0;
  const dec = (n: number): string => String(n).replace(".", ",");
  const pair = (a: string, b: string): string => (none ? "–" : `${a} / ${b}`);
  el.replaceChildren(
    tile(String(online), "Online", "hosts bereikbaar"),
    tile(String(offline), "Offline", "hosts niet bereikbaar"),
    tile(pair(dec(tot.cpu.vrij), dec(tot.cpu.totaal)), "Kernen", "vrij / totaal, online hosts"),
    tile(pair(formatBytes(tot.geheugen.vrij), formatBytes(tot.geheugen.totaal)), "Geheugen", "vrij / totaal, online hosts"),
    tile(pair(formatBytes(tot.schijf.vrij), formatBytes(tot.schijf.totaal)), "Schijf", "vrij / totaal, online hosts"),
  );
}

function confirmDelete(ctx: Ctx, h: HostView): HTMLElement {
  const box = node("div", "hosts-actions");
  const ask = button("Verwijderen", "danger", () => {
    box.replaceChildren(
      node("span", "hosts-note", "De containers op de Proxmox-host blijven bestaan."),
      button("Ja, verwijderen", "danger", () => void removeHost(ctx, h)),
      button("Annuleren", "secondary", () => box.replaceChildren(ask)),
    );
  });
  box.append(ask);
  return box;
}

function hostCard(ctx: Ctx, h: HostView): HTMLElement {
  const c = node("article", "hosts-card hosts-hostcard");
  c.dataset.status = h.status;
  c.dataset.testid = "host-card";
  const head = node("div", "hosts-cardhead");
  const shown = h.status === "online" || h.status === "offline" ? h.status : statusLabel(h.status);
  const badge = node("span", "hosts-badge", shown);
  badge.dataset.status = h.status;
  const h2 = node("h2");
  const title = node("a", "hosts-name", h.naam);
  title.href = `#/hosts/${h.id}`;
  h2.append(title);
  head.append(h2, badge);
  c.append(head);
  if (h.label) c.append(node("span", "hosts-label", h.label));
  c.append(node("p", "hosts-meta", h.adres));
  if (h.status === "offline") {
    const since = h.laatst_gezien ? ` Laatst gezien: ${new Date(h.laatst_gezien).toLocaleString("nl-NL")}.` : "";
    c.append(node("p", "hosts-note", `Niet bereikbaar. Dit zijn de laatst bekende gegevens.${since}`));
  }
  c.append(node("p", "hosts-note", freeLabel(h.capaciteit)), cpuBar(h.capaciteit.cpu), bytesBar("Geheugen", h.capaciteit.geheugen), bytesBar("Schijf", h.capaciteit.schijf));
  const actions = node("div", "hosts-actions");
  const link = node("a", "hosts-link", "Monitoring");
  link.href = `#/host-monitoring?id=${h.id}`;
  actions.append(link, confirmDelete(ctx, h));
  c.append(actions);
  return c;
}

function emptyCard(ctx: Ctx): HTMLElement {
  const empty = node("section", "hosts-card hosts-empty");
  const icon = node("span", "hosts-empty-icon");
  icon.setAttribute("aria-hidden", "true");
  icon.innerHTML = '<svg viewBox="0 0 24 24" width="28" height="28" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="4" width="18" height="6" rx="1.5"/><rect x="3" y="14" width="18" height="6" rx="1.5"/><path d="M7 7h.01M7 17h.01"/></svg>';
  const add = button("Host toevoegen", "primary", ctx.onAdd);
  add.classList.add("hosts-add-btn");
  empty.append(icon, node("h2", "", "Geen hosts gevonden"), node("p", "", "Er is nog geen Proxmox-host gekoppeld. Voeg je eerste host toe."), add);
  return empty;
}

async function refresh(ctx: Ctx): Promise<void> {
  const o = await hostsApi.overview();
  paintTiles(ctx.tiles, o.online, o.offline, o.totalen);
  if (o.hosts.length === 0) {
    ctx.list.replaceChildren(emptyCard(ctx));
    return;
  }
  const kids: HTMLElement[] = [];
  if (o.offline > 0) {
    const alert = node("div", "hosts-alert", o.offline === 1 ? "1 host is offline." : `${o.offline} hosts zijn offline.`);
    alert.setAttribute("role", "alert");
    kids.push(alert);
  }
  const cards = node("div", "hosts-cards");
  cards.append(...o.hosts.map((h) => hostCard(ctx, h)));
  ctx.list.replaceChildren(...kids, cards);
}

async function removeHost(ctx: Ctx, h: HostView): Promise<void> {
  try {
    await hostsApi.remove(h.id);
    await refresh(ctx);
    ctx.notice.show("success", `Host ${h.naam} verwijderd.`);
  } catch (e) {
    ctx.notice.show("error", e instanceof Error ? e.message : "Verwijderen mislukt.");
  }
}

/** De melding is onzichtbaar (geen rand, geen hoogte) tot er een melding in staat. */
function hideNoticeUntilShown(notice: FxNotice): void {
  notice.style.display = "none";
  const show = notice.show.bind(notice);
  notice.show = ((...a: Parameters<FxNotice["show"]>) => {
    notice.style.display = "";
    show(...a);
  }) as FxNotice["show"];
}

async function loadMe(): Promise<Me | undefined> {
  try {
    const me = await operationsApi.me();
    return { username: me.username, role: me.role };
  } catch {
    return undefined;
  }
}

function denied(content: HTMLElement): void {
  const page = node("div", "hosts-page");
  page.append(node("h1", "", "Geen toegang"), node("p", "hosts-sub", "Dit onderdeel is alleen voor beheerders."));
  content.replaceChildren(page);
}

/**
 * Hostpagina van de Core-GUI (alleen admin): kop met ondertitel en knop 'Host toevoegen', tegels en hostkaarten.
 * Pas na een klik komt het formulier (één formulier, 'Koppelen' onderaan); opnieuw klikken op 'Host toevoegen' of koppelen sluit het weer.
 */
export async function renderHosts(target: HTMLElement): Promise<void> {
  const notice = document.createElement("fx-notice") as FxNotice;
  hideNoticeUntilShown(notice);
  const me = await loadMe();
  const { content } = mountHostsShell(target, me);
  if (me && me.role !== "admin") {
    denied(content);
    return;
  }
  const page = node("div", "hosts-page");
  const slot = node("div", "hosts-add");
  const closeForm = (): void => { slot.replaceChildren(); delete page.dataset.formOpen; };
  const openForm = (): void => {
    if (page.dataset.formOpen) { closeForm(); return; }
    const formCard = node("section", "hosts-card hosts-form-card");
    const form = buildLinkForm(notice, async () => { await refresh(ctx); closeForm(); });
    formCard.append(node("h2", "", "Host toevoegen"), form);
    slot.replaceChildren(formCard);
    page.dataset.formOpen = "true";
    form.querySelector("input")?.focus();
  };
  const ctx: Ctx = { content, notice, list: node("div", "hosts-stack"), tiles: node("div", "hosts-tiles"), onAdd: openForm };
  const head = node("header", "hosts-pagehead");
  const titles = node("div");
  titles.append(node("h1", "", "Hosts"), node("p", "hosts-sub", "Beheer je Proxmox-hosts en bekijk de beschikbare capaciteit"));
  const addTop = button("Host toevoegen", "primary", openForm);
  addTop.classList.add("hosts-add-btn", "hosts-add-top");
  head.append(titles, addTop);
  page.append(head, notice, ctx.tiles, ctx.list, slot);
  content.replaceChildren(page);
  try {
    await refresh(ctx);
  } catch (e) {
    notice.show("error", e instanceof Error ? e.message : "De hosts konden niet worden geladen.");
  }
}
