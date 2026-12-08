import { featurePages } from "./gen/routes";
import { clearToken, getToken, setToken } from "./gen/http";
import { canAccess, matchPage, menuForRole, parseHash } from "./features/huisstijl/app_logic";
import { configureShell, mountShell, shellConfig, type ShellHost } from "./features/huisstijl/shell";

type Session = { token: string; username: string; role: string };

const app = document.getElementById("app") as HTMLElement;
let session: Session = { token: "", username: "", role: "" };

/** Headers met het inlogtoken (als dat er is); de cookie blijft daarnaast gelden. */
function authHeaders(extra: Record<string, string> = {}): Record<string, string> {
  const headers: Record<string, string> = { ...extra };
  const tok = getToken();
  if (tok) headers.Authorization = "Bearer " + tok;
  return headers;
}

function toLogin(): void {
  clearToken();
  window.location.replace("/login");
}

async function loadSession(): Promise<Session | null> {
  const res = await fetch("/gui/sessie", { headers: authHeaders({ Accept: "application/json" }), cache: "no-store" });
  if (res.status === 401) return null;
  if (!res.ok) throw new Error(`Sessie ophalen mislukt (${res.status})`);
  return (await res.json()) as Session;
}

async function logout(): Promise<void> {
  const headers = authHeaders();
  clearToken();
  try { await fetch("/gui/uitloggen", { method: "POST", headers }); } finally { window.location.replace("/login"); }
}

function shellFor(s: Session): ShellHost {
  return {
    apps: { registry: [{ id: "core", name: "Core", href: "#/" }], allowedIds: ["core"] },
    userName: s.username,
    appName: "Core",
    homeHref: "#/",
    sideLabel: "Core",
    sideItems: menuForRole(s.role),
    userActions: { logout: () => void logout() },
  };
}

const LOCK = '<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="5" y="11" width="14" height="10" rx="2"/><path d="M8 11V8a4 4 0 018 0v3M12 15v2"/></svg>';
const WARN = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3l10 18H2zM12 10v5M12 18h.01"/></svg>';

function el<K extends keyof HTMLElementTagNameMap>(tag: K, cls: string, text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  e.className = cls;
  if (text) e.textContent = text;
  return e;
}

/** Toont in de schil: paginakop, en alleen een kaartkop als die iets anders zegt dan de paginakop. */
function showMessage(heading: string, title: string, text: string, icon: "lock" | "warn"): void {
  const cfg = shellConfig();
  if (!cfg) return;
  const shell = mountShell(app, cfg);
  const pageHead = el("h1", "fx-page-title", heading);
  const lead = el("p", "fx-page-lead", "Er is iets om op te letten.");
  const wrap = el("div", "fx-state");
  const box = el("div", "fx-state-box");
  const card = el("section", "fx-state-card");
  if (icon === "warn") card.setAttribute("role", "alert");
  const ic = el("div", "fx-state-icon");
  ic.innerHTML = icon === "lock" ? LOCK : WARN; // vaste eigen SVG
  const back = el("a", "fx-btn fx-btn-primary", "Terug naar Start");
  back.href = "#/";
  card.append(ic);
  if (title && title !== heading) card.append(el("h2", "fx-state-title", title));
  card.append(el("p", "fx-state-text", text), back);
  box.append(card);
  wrap.append(box);
  shell.content.replaceChildren(pageHead, lead, wrap);
}

async function route(): Promise<void> {
  const { path, params } = parseHash(window.location.hash);
  if (path === "/login") { toLogin(); return; }
  const hit = matchPage(featurePages, path);
  if (!hit) { showMessage("Niet gevonden", "", "Deze pagina bestaat niet.", "warn"); return; }
  const page = hit.page;
  if (!canAccess(session.role, page.roles)) {
    // Een gebruiker hoort beheerschermen niet te bereiken: terug naar Start (hashchange start de route opnieuw).
    window.location.replace("#/");
    return;
  }
  document.title = `${page.title} · Fosyx Core`;
  try {
    await page.render(app, { ...params, ...hit.params });
  } catch (e) {
    showMessage(page.title, "Er ging iets mis", e instanceof Error ? e.message : "Onbekende fout. Probeer het opnieuw.", "warn");
  }
}

async function start(): Promise<void> {
  window.addEventListener("auth:required", toLogin);
  let s: Session | null = null;
  try { s = await loadSession(); } catch { s = null; }
  if (!s) { toLogin(); return; }
  session = s;
  setToken(s.token);
  configureShell(shellFor(s));
  window.addEventListener("hashchange", () => void route());
  await route();
}

void start();
