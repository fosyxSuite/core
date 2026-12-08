import "./perms.css";
import { HostApiError, hostsApi } from "./client";
import { buildFixPayload, fixErrorMessage, missingLabel, showFixButton, validateFixForm } from "./perms_logic";
import type { PermStatus } from "./types";

function el<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function actionButton(label: string, variant: string, onClick: () => void, type = "button"): HTMLElement {
  const b = document.createElement("fx-button");
  b.setAttribute("label", label);
  b.setAttribute("variant", variant);
  b.setAttribute("type", type);
  b.addEventListener("click", onClick);
  return b;
}

function field(label: string, input: HTMLElement): { wrap: HTMLElement; error: HTMLElement } {
  const wrap = el("label");
  const error = el("span", "perms-error");
  error.setAttribute("role", "alert");
  wrap.append(el("span", "", label), input, error);
  return { wrap, error };
}

/**
 * Paneel 'Proxmox-rechten' voor host hostId (alleen admin). Toont de rechten, bij ontbrekende rechten de knop
 * 'SSH-toegang instellen' met een formulier voor een eenmalige sleutel of wachtwoord. Geheimen worden niet bewaard
 * en na sluiten of afronden gewist. onComplete wordt aangeroepen als na het herstel alle rechten aanwezig zijn
 * (de server hervat dan de installatie zelf). Ook bruikbaar in de installatiewizard.
 */
export function mountPermsPanel(host: HTMLElement, hostId: number, onComplete?: () => void): void {
  const card = el("section", "perms-card");
  card.append(el("h2", "", "Proxmox-rechten"));
  const summary = el("p", "perms-summary");
  const list = el("ul", "perms-list");
  const actions = el("div", "perms-actions");
  const progress = el("div", "perms-progress");
  progress.setAttribute("role", "status");
  progress.setAttribute("aria-live", "polite");
  progress.hidden = true;
  const result = el("div", "perms-result");
  result.setAttribute("role", "status");
  result.hidden = true;

  const key = el("textarea", "perms-input");
  key.rows = 6;
  key.spellcheck = false;
  key.autocomplete = "off";
  key.name = "ssh-private-key-once";
  key.setAttribute("autocapitalize", "off");
  const pw = el("input", "perms-input");
  pw.type = "password";
  pw.autocomplete = "new-password";
  pw.name = "ssh-root-once";
  pw.setAttribute("data-lpignore", "true");
  const k = field("SSH-privésleutel", key);
  const p = field("Of root-wachtwoord", pw);
  const form = el("form", "perms-form");
  form.hidden = true;
  form.noValidate = true;
  form.autocomplete = "off";
  const submit = actionButton("Uitvoeren", "primary", () => {}, "submit");
  const cancel = actionButton("Annuleren", "secondary", () => closeForm());
  form.append(
    el("p", "perms-note", "Core voegt de ontbrekende rechten toe aan de rol van het token via SSH. De sleutel of het wachtwoord wordt niet opgeslagen."),
    k.wrap, p.wrap, el("div", "perms-actions"),
  );
  form.lastElementChild?.append(submit, cancel);

  const wipe = (): void => { key.value = ""; pw.value = ""; k.error.textContent = ""; p.error.textContent = ""; key.removeAttribute("aria-invalid"); pw.removeAttribute("aria-invalid"); };
  const closeForm = (): void => { wipe(); form.hidden = true; };
  const busy = (on: boolean): void => {
    progress.hidden = !on;
    progress.textContent = on ? "Rechten worden bijgewerkt via SSH…" : "";
    for (const b of [submit, cancel]) on ? b.setAttribute("disabled", "") : b.removeAttribute("disabled");
    key.disabled = on;
    pw.disabled = on;
  };
  const show = (kind: "success" | "error", text: string): void => { result.hidden = false; result.dataset.kind = kind; result.textContent = text; };

  const paint = (st: PermStatus): void => {
    summary.textContent = missingLabel(st);
    summary.dataset.ok = String(st.compleet);
    list.replaceChildren(...st.rechten.map((r) => { const li = el("li", "", r.recht); li.dataset.ok = String(r.aanwezig); return li; }));
    actions.replaceChildren();
    if (showFixButton(st, true)) actions.append(actionButton("SSH-toegang instellen", "primary", () => { form.hidden = false; key.focus(); }));
  };

  const load = async (): Promise<void> => {
    try { paint(await hostsApi.permissions(hostId)); } catch (e) {
      summary.textContent = e instanceof HostApiError ? fixErrorMessage(e.body, e.status) : "De rechten konden niet worden gecontroleerd.";
    }
  };

  form.addEventListener("submit", (ev) => {
    ev.preventDefault();
    const values = { sleutel: key.value, wachtwoord: pw.value };
    const errs = validateFixForm(values);
    k.error.textContent = errs.sleutel ?? "";
    p.error.textContent = errs.wachtwoord ?? "";
    key.toggleAttribute("aria-invalid", Boolean(errs.sleutel));
    pw.toggleAttribute("aria-invalid", Boolean(errs.wachtwoord));
    if (Object.keys(errs).length > 0) return;
    const payload = buildFixPayload(values);
    result.hidden = true;
    busy(true);
    void hostsApi.fixPermissions(hostId, payload).then((st) => {
      paint(st);
      show("success", "Rechten bijgewerkt. De installatie wordt automatisch hervat.");
      closeForm();
      onComplete?.();
    }).catch((e: unknown) => {
      show("error", e instanceof HostApiError ? fixErrorMessage(e.body, e.status) : "Er ging iets mis. Probeer het opnieuw.");
      void load();
    }).finally(() => { busy(false); if (form.hidden) wipe(); });
  });

  card.append(summary, list, actions, form, progress, result);
  host.append(card);
  void load();
}

const pending = new WeakSet<Element>();

/** Hangt het rechtenpaneel onder de hostkop zodra het hosts-scherm een host toont (ook na toevoegen of verversen). */
export function attachPermsPanel(root: HTMLElement): void {
  const ensure = (): void => {
    const page = root.querySelector(".hosts-page");
    const head = page?.querySelector(".hosts-head");
    if (!page || !head || page.querySelector(".perms-card") || pending.has(page)) return;
    pending.add(page);
    void hostsApi.list().then((hs) => {
      const first = hs[0];
      if (!first || page.querySelector(".perms-card") || !page.isConnected) return;
      const slot = el("div");
      head.after(slot);
      mountPermsPanel(slot, first.id);
    }).catch(() => { /* geen paneel zonder hostlijst */ });
  };
  new MutationObserver(ensure).observe(root, { childList: true, subtree: true });
  ensure();
}
