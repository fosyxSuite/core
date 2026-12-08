import "./operations.css";
import { mountShell } from "../huisstijl/shell";
import type { FxField, FxNotice } from "../huisstijl/lib/index";
import { clearToken } from "../../gen/http";
import { operationsApi } from "./client";
import { canRetry, operationIdFromHash, statusLabel, stepSummary } from "./logic";
import type { LogView, OperationDetail, StepView } from "./types";

type Ctx = { content: HTMLElement; notice: FxNotice; role: string };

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

function badge(status: string): HTMLElement {
  const b = node("span", "ops-badge", statusLabel(status));
  b.dataset.status = status;
  return b;
}

function progressBar(op: OperationDetail): HTMLElement {
  const pct = Math.max(0, Math.min(100, Math.round(op.progress)));
  const track = node("div", "ops-bar");
  track.setAttribute("role", "progressbar");
  track.setAttribute("aria-label", "Voortgang");
  track.setAttribute("aria-valuemin", "0");
  track.setAttribute("aria-valuemax", "100");
  track.setAttribute("aria-valuenow", String(pct));
  track.dataset.status = op.status;
  const fill = node("span");
  fill.style.width = `${pct}%`;
  track.append(fill);
  return track;
}

function logList(items: LogView[]): HTMLElement {
  const ul = node("ul", "ops-logs");
  for (const l of items) {
    const li = node("li", "", `${new Date(l.createdAt).toLocaleTimeString("nl-NL")}  ${l.message}`);
    li.dataset.level = l.level;
    ul.append(li);
  }
  return ul;
}

async function showLogs(opId: string, step: StepView, box: HTMLElement, ctx: Ctx): Promise<void> {
  const list = node("div");
  box.replaceChildren(list);
  let after = "";
  const more = async (): Promise<void> => {
    try {
      const page = await operationsApi.logs(opId, step.seq, after);
      if (page.items.length === 0 && after === "") { list.append(node("p", "ops-note", "Nog geen logregels.")); return; }
      list.append(logList(page.items));
      after = page.next;
      if (page.next) list.append(button("Meer logregels", "secondary", () => { void more(); }));
    } catch (e) {
      ctx.notice.show("error", e instanceof Error ? e.message : "Logregels laden mislukt.");
    }
  };
  await more();
}

function stepItem(opId: string, s: StepView, ctx: Ctx): HTMLElement {
  const li = node("li", "ops-step");
  const head = node("div", "ops-step-head");
  head.append(node("span", "ops-step-name", `${s.seq}. ${s.name}`), badge(s.status));
  const logs = node("div");
  li.append(head);
  if (s.lastLog) li.append(node("p", "ops-note", s.lastLog));
  const toggle = button("Logregels tonen", "secondary", () => { void showLogs(opId, s, logs, ctx); });
  li.append(toggle, logs);
  return li;
}

function detailPage(op: OperationDetail, ctx: Ctx): HTMLElement {
  const page = node("div", "ops-page");
  const head = node("div", "ops-card");
  const top = node("div", "ops-head");
  const left = node("div");
  left.append(node("h1", "", `Operatie ${op.type}`), node("p", "ops-meta", `Cluster ${op.clusterId} · ${stepSummary(op.steps)}`), badge(op.status));
  top.append(left);
  if (canRetry(ctx.role, op.status)) top.append(button("Opnieuw proberen", "primary", () => { void retry(ctx, op.id); }));
  head.append(top, progressBar(op));
  if (op.reason) head.append(node("p", "ops-reason", op.reason));
  const steps = node("ul", "ops-steps");
  for (const s of op.steps) steps.append(stepItem(op.id, s, ctx));
  const card = node("section", "ops-card");
  card.append(node("h2", "", "Stappen"), steps);
  page.append(head, ctx.notice, card);
  return page;
}

async function retry(ctx: Ctx, id: string): Promise<void> {
  try {
    const op = await operationsApi.retry(id);
    ctx.content.replaceChildren(detailPage(op, ctx));
    ctx.notice.show("success", "De operatie loopt weer vanaf de mislukte stap.");
  } catch (e) {
    ctx.notice.show("error", e instanceof Error ? e.message : "Opnieuw proberen mislukt.");
  }
}

function askForId(ctx: Ctx): void {
  const form = node("form", "ops-form");
  form.noValidate = true;
  const field = document.createElement("fx-field") as FxField;
  field.setAttribute("name", "id");
  field.setAttribute("label", "Operatie-ID");
  field.setAttribute("type", "text");
  form.append(field, button("Operatie openen", "primary", () => {}, "submit"));
  form.addEventListener("submit", (ev) => {
    ev.preventDefault();
    const id = field.value.trim();
    if (!id) { field.error = "Operatie-ID is verplicht"; field.focusInput(); return; }
    window.location.hash = `#/operations?id=${encodeURIComponent(id)}`;
  });
  const card = node("section", "ops-card");
  card.append(node("h2", "", "Operatie openen"), form);
  const page = node("div", "ops-page");
  page.append(node("h1", "", "Operaties"), ctx.notice, card);
  ctx.content.replaceChildren(page);
}

async function showOperation(ctx: Ctx, id: string): Promise<void> {
  try {
    ctx.content.replaceChildren(detailPage(await operationsApi.get(id), ctx));
  } catch (e) {
    ctx.notice.show("error", e instanceof Error ? e.message : "De operatie kon niet worden geladen.");
    askForId(ctx);
  }
}

/** Operatiepagina van de Core-GUI (admin en user; alleen admin ziet 'Opnieuw proberen'). */
export async function renderOperations(target: HTMLElement): Promise<void> {
  const notice = document.createElement("fx-notice") as FxNotice;
  let role = "user";
  let name = "Gebruiker";
  try {
    const me = await operationsApi.me();
    role = me.role;
    name = me.username;
  } catch { /* de pagina meldt de fout zelf bij het laden */ }
  const shell = mountShell(target, {
    apps: { registry: [{ id: "core", name: "Core", href: "#/operations" }], allowedIds: ["core"] },
    userName: name,
    appName: "Core",
    homeHref: "#/operations",
    sideLabel: "Core",
    sideItems: [
      ...(role === "admin"
        ? [{ id: "hosts", label: "Hosts", href: "#/hosts" }, { id: "monitoring", label: "Monitoring", href: "#/monitoring" }]
        : []),
      { id: "operations", label: "Operaties", href: "#/operations", current: true },
    ],
    userActions: { logout: () => { clearToken(); window.location.hash = "#/login"; } },
  });
  const ctx: Ctx = { content: shell.content, notice, role };
  const id = operationIdFromHash(window.location.hash);
  if (id) await showOperation(ctx, id);
  else askForId(ctx);
}
