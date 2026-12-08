import "./shell.css";
import { defineHuisstijl, type FxHeader, type FxSidebar, type HeaderConfig, loadHuisstijl } from "./lib/index";
import { logoSvg, svgNode } from "./lib/icons";
import { activeItemId, markCurrent, parseHash } from "./app_logic";
import type { AppsInput, SideItem } from "./logic";

export type ShellHost = HeaderConfig & { sideLabel: string; sideItems: SideItem[] };
export type Shell = { root: HTMLElement; header: FxHeader; sidebar: FxSidebar; content: HTMLElement; updateApps(input: AppsInput): void };

let appConfig: ShellHost | null = null;

/**
 * Zet de schilconfiguratie van de app (main.ts): kopbalk, gebruikersacties en zijmenu per rol. Zolang die gezet is
 * negeren alle schermen hun eigen apps, menu en acties en gebruiken mountShell dit ene menu, met het item van de huidige
 * hash als `current`. Null zet de oude werking terug.
 */
export function configureShell(cfg: ShellHost | null): void {
  appConfig = cfg;
}

/** De schilconfiguratie van de app, of null als main.ts hem niet heeft gezet. */
export function shellConfig(): ShellHost | null {
  return appConfig;
}

/**
 * Het zijmenu van de adminschermen (Hosts, Monitoring, Databases, Modules) krijgt de items "Modules", "Databases" en "SQL-console".
 * Menu's zonder die adminitems (bv. het voorbeeldscherm dat ook voor user is) blijven ongewijzigd, dus user ziet ze nooit.
 * Alleen gebruikt zonder app-configuratie.
 */
function withAdminItems(items: SideItem[]): SideItem[] {
  const isAdminMenu = items.some((i) => i.id === "hosts" || i.id === "monitoring" || i.id === "databases" || i.id === "modules");
  if (!isAdminMenu) return items;
  const out = [...items];
  if (!out.some((i) => i.id === "modules")) out.push({ id: "modules", label: "Modules", href: "#/modules" });
  if (!out.some((i) => i.id === "databases")) out.push({ id: "databases", label: "Databases", href: "#/databases" });
  if (!out.some((i) => i.id === "sqlconsole")) out.push({ id: "sqlconsole", label: "SQL-console", href: "#/sql" });
  return out;
}

/** Wat de schil echt gebruikt: de app-configuratie wint van wat een scherm meegeeft. */
function effectiveHost(host: ShellHost): ShellHost {
  if (!appConfig) return { ...host, sideItems: withAdminItems(host.sideItems) };
  const id = activeItemId(parseHash(window.location.hash).path);
  return { ...host, ...appConfig, sideItems: markCurrent(appConfig.sideItems, id) };
}

const ICONS: Record<string, string> = {
  "#/": '<path d="M3 11l9-8 9 8M5 10v10h5v-6h4v6h5V10"/>',
  "#/hosts": '<rect x="3" y="4" width="18" height="6" rx="1.5"/><rect x="3" y="14" width="18" height="6" rx="1.5"/><path d="M7 7h.01M7 17h.01"/>',
  "#/monitoring": '<path d="M3 12h4l3-8 4 16 3-8h4"/>',
  "#/databases": '<ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v14c0 1.7 3.6 3 8 3s8-1.3 8-3V5M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3"/>',
  "#/sql": '<path d="M8 8l-4 4 4 4M16 8l4 4-4 4M14 5l-4 14"/>',
  "#/modules": '<path d="M12 3l8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9"/>',
};
const FALLBACK_ICON = '<circle cx="12" cy="12" r="8"/>';

/** Zet voor elk menu-item een icoon (inline SVG) voor de tekst. */
function addIcons(sidebar: HTMLElement): void {
  for (const a of sidebar.querySelectorAll<HTMLAnchorElement>(".fx-side-link")) {
    if (a.querySelector(".fx-side-icon")) continue;
    const icon = svgNode(`<svg class="fx-side-icon" viewBox="0 0 24 24" aria-hidden="true">${ICONS[a.getAttribute("href") ?? ""] ?? FALLBACK_ICON}</svg>`);
    a.prepend(icon);
  }
}

function brand(href: string): HTMLElement {
  const wrap = document.createElement("div");
  wrap.className = "fx-side-brand";
  const a = document.createElement("a");
  a.className = "fx-logo-link";
  a.href = href;
  a.setAttribute("aria-label", "Fosyx, naar de startpagina");
  a.append(svgNode(logoSvg()));
  wrap.append(a);
  return wrap;
}

function makeSidebar(label: string, items: SideItem[]): FxSidebar {
  const s = document.createElement("fx-sidebar");
  s.label = label;
  s.items = items;
  return s;
}

function burger(): HTMLButtonElement {
  const b = document.createElement("button");
  b.type = "button";
  b.className = "fx-burger";
  b.setAttribute("aria-label", "Menu openen");
  b.setAttribute("aria-expanded", "false");
  b.setAttribute("aria-controls", "fx-drawer");
  b.append(svgNode('<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 6h16M4 12h16M4 18h16"/></svg>'));
  return b;
}

/** Lade met hetzelfde menu: sluit bij kiezen van een item, bij Escape en bij een klik naast de lade. */
function wireDrawer(root: HTMLElement, btn: HTMLButtonElement, drawer: HTMLElement): void {
  const set = (open: boolean): void => {
    drawer.hidden = !open;
    btn.setAttribute("aria-expanded", String(open));
    btn.setAttribute("aria-label", open ? "Menu sluiten" : "Menu openen");
    if (!open) return;
    (drawer.querySelector(".fx-side-link") as HTMLElement | null)?.focus();
  };
  btn.addEventListener("click", () => set(drawer.hidden));
  drawer.addEventListener("click", (e) => {
    const t = e.target as HTMLElement;
    if (t.closest(".fx-side-link") || t.classList.contains("fx-drawer-backdrop")) set(false);
  });
  const onKey = (e: KeyboardEvent): void => {
    if (!root.isConnected) { document.removeEventListener("keydown", onKey); return; }
    if (e.key === "Escape" && !drawer.hidden) { set(false); btn.focus(); }
  };
  document.addEventListener("keydown", onKey);
}

/** Breadcrumb voor de topbalk: "Core / Databases" (naam van het huidige menu-item). */
function crumb(eff: ShellHost): string {
  const base = eff.appName ?? "Core";
  const cur = eff.sideItems.find((i) => i.current);
  return cur ? `${base} / ${cur.label}` : base;
}

/**
 * Schil voor FosyxShell en alle apps: links een vaste zijbalk (desktop) of lade (mobiel), rechts de kopbalk over de
 * volle breedte van het inhoudsgebied en daaronder de inhoud op één raster.
 * De host levert apps, zijmenu-items en gebruikersacties aan; de bibliotheek doet de rest.
 */
export function mountShell(target: HTMLElement, host: ShellHost): Shell {
  loadHuisstijl();
  defineHuisstijl();
  const eff = effectiveHost(host);
  const header = document.createElement("fx-header");
  header.config = { ...eff, appName: crumb(eff) };
  const sidebar = makeSidebar(eff.sideLabel, eff.sideItems);
  const home = eff.homeHref ?? "#/";
  const aside = document.createElement("aside");
  aside.className = "fx-aside";
  aside.append(brand(home), sidebar);
  const content = document.createElement("div");
  content.className = "fx-main";
  const col = document.createElement("div");
  col.className = "fx-col";
  col.append(header, content);
  const drawer = document.createElement("div");
  drawer.className = "fx-drawer";
  drawer.id = "fx-drawer";
  drawer.hidden = true;
  const panel = document.createElement("div");
  panel.className = "fx-drawer-panel";
  panel.append(makeSidebar(eff.sideLabel, eff.sideItems));
  const backdrop = document.createElement("div");
  backdrop.className = "fx-drawer-backdrop";
  drawer.append(backdrop, panel);
  const root = document.createElement("div");
  root.className = "fx-shell";
  root.append(aside, col, drawer);
  target.replaceChildren(root);
  const btn = burger();
  header.querySelector(".fx-header")?.prepend(btn);
  wireDrawer(root, btn, drawer);
  addIcons(aside);
  addIcons(panel);
  return { root, header, sidebar, content, updateApps: (input) => header.updateApps(input) };
}
