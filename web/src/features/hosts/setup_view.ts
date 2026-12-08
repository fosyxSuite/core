import "./setup.css";
import { hostsApi } from "./client";
import {
  FIELD_HELP, WEB_STEPS, buildRepairCommand, buildSetupCommand, connectFailureHint, copyFeedback,
} from "./setup_logic";

function el<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function selectAll(node: HTMLElement): void {
  const sel = window.getSelection();
  if (!sel) return;
  const r = document.createRange();
  r.selectNodeContents(node);
  sel.removeAllRanges();
  sel.addRange(r);
}

/** Commandoblok (monospace) met kopieerknop; bij mislukken wordt de tekst geselecteerd. */
function commandBlock(text: string): HTMLElement {
  const wrap = el("div", "setup-cmd");
  const pre = el("pre", "setup-code", text);
  pre.tabIndex = 0;
  const status = el("span", "setup-copied");
  status.setAttribute("role", "status");
  const btn = el("button", "setup-copy", "Kopieer commando");
  btn.type = "button";
  const finish = (good: boolean): void => {
    status.textContent = copyFeedback(good);
    if (!good) { selectAll(pre); pre.focus(); }
  };
  btn.addEventListener("click", () => {
    if (!navigator.clipboard) { finish(false); return; }
    navigator.clipboard.writeText(text).then(() => finish(true), () => finish(false));
  });
  const bar = el("div", "setup-bar");
  bar.append(btn, status);
  wrap.append(pre, bar);
  return wrap;
}

function section(title: string, ...kids: Node[]): HTMLElement {
  const s = el("section", "setup-part");
  s.append(el("h3", "", title), ...kids);
  return s;
}

function buildHelp(): HTMLDetailsElement {
  const d = el("details", "setup-help");
  d.append(el("summary", "", "Hoe maak ik een API-token aan?"));
  const hint = el("p", "setup-hint");
  hint.setAttribute("role", "alert");
  hint.hidden = true;
  const steps = el("ol", "setup-steps");
  for (const s of WEB_STEPS) steps.append(el("li", "", s));
  const help = el("ul", "setup-fields");
  for (const t of FIELD_HELP) help.append(el("li", "", t));
  d.append(
    hint,
    section("a) Commando in de shell van de Proxmox-host (als root)", commandBlock(buildSetupCommand())),
    section("b) Stappen in de Proxmox-webinterface", steps),
    section("c) Welke waarde in welk veld", help),
  );
  return d;
}

/** Blok met ontbrekende rechten bij naam en het herstelcommando met kopieerknop. */
function repairBox(missing: string[]): HTMLElement {
  const box = el("div", "setup-repair setup-repair-live");
  box.setAttribute("role", "alert");
  box.append(
    el("h3", "", "Ontbrekende rechten"),
    el("p", "setup-note", `Het API-token mist deze rechten: ${missing.join(", ")}.`),
    el("p", "setup-note", "Plak dit in de shell van de Proxmox-host (als root) om ze toe te voegen."),
    commandBlock(buildRepairCommand(missing)),
  );
  return box;
}

let listening = false;

function listenForEvents(): void {
  if (listening) return;
  listening = true;
  window.addEventListener("hosts:connect-failed", (ev) => {
    const d = (ev as CustomEvent<{ code?: string; status: number }>).detail;
    const hint = document.querySelector<HTMLElement>(".setup-hint");
    if (!hint) return;
    hint.textContent = connectFailureHint(d.code, d.status);
    hint.hidden = false;
    const details = hint.closest("details");
    if (details) details.open = true;
  });
  window.addEventListener("hosts:created", (ev) => {
    const id = (ev as CustomEvent<{ id: number }>).detail.id;
    void hostsApi.permissions(id).then((st) => {
      if (st.compleet || st.ontbrekend.length === 0) return;
      const page = document.querySelector(".hosts-page");
      if (!page || page.querySelector(".setup-repair-live")) return;
      page.insertBefore(repairBox(st.ontbrekend), page.children[2] ?? null);
    }).catch(() => { /* geen lijst bij een mislukte controle */ });
  });
}

function ensureHelp(root: HTMLElement): void {
  const form = root.querySelector(".hosts-form");
  if (!form || form.querySelector(".setup-help")) return;
  const secret = form.querySelector('fx-field[name="token_secret"]');
  if (!secret) return;
  secret.after(buildHelp());
}

function ensureRepair(root: HTMLElement): void {
  for (const card of root.querySelectorAll<HTMLElement>(".perms-card")) {
    const missing = [...card.querySelectorAll<HTMLElement>('.perms-list li[data-ok="false"]')].map((li) => li.textContent ?? "");
    const cmd = buildRepairCommand(missing);
    const old = card.querySelector<HTMLElement>(".setup-repair");
    if ((old?.dataset.cmd ?? "") === cmd) continue;
    old?.remove();
    if (!cmd) continue;
    const box = repairBox(missing);
    box.dataset.cmd = cmd;
    card.append(box);
  }
}

/** Hangt de instructie bij het formulier 'Host toevoegen' en het herstelcommando bij ontbrekende rechten (alleen admin-pagina). */
export function attachSetupHelp(root: HTMLElement): void {
  listenForEvents();
  const run = (): void => { ensureHelp(root); ensureRepair(root); };
  new MutationObserver(run).observe(root, { childList: true, subtree: true });
  run();
}
