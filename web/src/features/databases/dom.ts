import "./databases.css";
import { mountShell } from "../huisstijl/shell";
import type { FxNotice } from "../huisstijl/lib/index";
import { clearToken } from "../../gen/http";
import { operationsApi } from "../operations/client";
import { DbApiError } from "./client";
import { LOGIN_NOTICE_KEY, onAuthRequired, pageErrorMessage } from "./errors_logic";

export type Ctx = { content: HTMLElement; notice: FxNotice };

let authListening = false;

/** Luistert eenmalig naar 'auth:required': token wissen en naar het inlogscherm met de sessiemelding. */
function listenForAuth(): void {
  if (authListening) return;
  authListening = true;
  window.addEventListener("auth:required", () => onAuthRequired({
    clearToken,
    setNotice: (m) => { try { window.sessionStorage.setItem(LOGIN_NOTICE_KEY, m); } catch { /* geen opslag */ } },
    goLogin: () => { window.location.hash = "#/login"; },
  }));
}

export function node<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

export function button(label: string, variant: string, onClick: () => void, type = "button"): HTMLElement {
  const b = document.createElement("fx-button");
  b.setAttribute("label", label);
  b.setAttribute("variant", variant);
  b.setAttribute("type", type);
  b.addEventListener("click", onClick);
  return b;
}

export function link(label: string, href: string, cls = "db-link"): HTMLAnchorElement {
  const a = node("a", cls, label);
  a.href = href;
  return a;
}

export function badge(text: string, status: string): HTMLElement {
  const b = node("span", "db-badge", text);
  b.dataset.status = status.toLowerCase();
  return b;
}

/** Zet alle fx-buttons binnen root uit of aan (tijdens een lopend verzoek). */
export function setBusy(root: HTMLElement, on: boolean): void {
  for (const b of root.querySelectorAll("fx-button")) {
    if (on) b.setAttribute("disabled", ""); else b.removeAttribute("disabled");
  }
  root.toggleAttribute("aria-busy", on);
}

export function errorText(e: unknown): string {
  if (e instanceof DbApiError) return pageErrorMessage(e.status, e.message);
  if (e instanceof Error && "status" in e) return pageErrorMessage((e as { status: number }).status, e.message);
  return e instanceof Error ? e.message : "Er ging iets mis. Probeer het opnieuw.";
}

export function showError(ctx: Ctx, e: unknown): void {
  ctx.notice.show("error", errorText(e));
}

export function pageHead(title: string, lead: string, ...actions: Node[]): HTMLElement {
  const head = node("header", "db-head");
  const text = node("div");
  text.append(node("h1", "", title), node("p", "db-lead", lead));
  const acts = node("div", "db-actions");
  acts.append(...actions);
  head.append(text, acts);
  return head;
}

export function card(title: string, ...kids: Node[]): HTMLElement {
  const c = node("section", "db-card");
  c.append(node("h2", "", title), ...kids);
  return c;
}

/** Schil + admincontrole: niet-admin ziet 'Geen toegang (403)' en er worden geen clustergegevens opgehaald. */
export async function mountDbPage(target: HTMLElement, build: (ctx: Ctx) => Promise<void>): Promise<void> {
  listenForAuth();
  const notice = document.createElement("fx-notice") as FxNotice;
  const shell = mountShell(target, {
    apps: { registry: [{ id: "core", name: "Core", href: "#/databases" }], allowedIds: ["core"] },
    userName: "Beheerder",
    appName: "Core",
    homeHref: "#/databases",
    sideLabel: "Core",
    sideItems: [
      { id: "hosts", label: "Hosts", href: "#/hosts" },
      { id: "monitoring", label: "Monitoring", href: "#/monitoring" },
      { id: "databases", label: "Databases", href: "#/databases", current: true },
    ],
    userActions: { logout: () => { clearToken(); window.location.hash = "#/login"; } },
  });
  const ctx: Ctx = { content: shell.content, notice };
  const wrap = node("div", "db-page");
  ctx.content.replaceChildren(wrap);
  try {
    const me = await operationsApi.me();
    if (me.role !== "admin") {
      wrap.replaceChildren(node("h1", "", "Geen toegang (403)"), node("p", "db-lead", "Dit onderdeel is alleen voor beheerders."));
      return;
    }
    await build({ content: wrap, notice });
  } catch (e) {
    showError(ctx, e);
    wrap.append(notice);
  }
}
