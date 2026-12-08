import "./token.css";
import type { FxField, FxNotice } from "../huisstijl/lib/index";
import { hostsApi } from "./client";
import { linkErrorInfo, linkHost, validateLinkForm } from "./link_logic";
import type { LinkAsk, LinkValues } from "./link_logic";
import { buildManualForm } from "./manual_form_view";

const DEFAULT_ADMIN = "root@pam";
const ADDRESS_HINT = "bv. proxmox.mijndomein.nl of IP-adres";

function node<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function btn(label: string, variant: string, type = "button"): HTMLElement {
  const b = document.createElement("fx-button");
  b.setAttribute("label", label);
  b.setAttribute("variant", variant);
  b.setAttribute("type", type);
  return b;
}

function mkField(name: string, label: string, type: string, autocomplete: string, hint = "", required = false): FxField {
  const f = document.createElement("fx-field") as FxField;
  f.setAttribute("name", name);
  f.setAttribute("label", label);
  f.setAttribute("type", type);
  f.setAttribute("autocomplete", autocomplete);
  if (hint) f.setAttribute("hint", hint);
  if (required) f.setAttribute("required", "");
  return f;
}

/** Gewoon zichtbaar tekstveld met label (geen custom element), voorgevuld met een standaardwaarde. */
function plainField(name: string, label: string, value: string): { wrap: HTMLElement; input: HTMLInputElement } {
  const wrap = node("label", "token-field");
  wrap.htmlFor = name;
  const input = node("input");
  input.type = "text";
  input.id = name;
  input.name = name;
  input.setAttribute("autocomplete", "off");
  input.setAttribute("data-form-type", "other");
  input.setAttribute("autocapitalize", "off");
  input.spellcheck = false;
  input.defaultValue = value;
  input.value = value;
  wrap.append(node("span", "", label), input);
  return { wrap, input };
}

/** Inline ja/nee-vraag; geeft de gekozen waarde terug en ruimt zichzelf op. */
function askBox(slot: HTMLElement, question: string, detail: string): Promise<boolean> {
  return new Promise((resolve) => {
    const box = node("div", "token-panel token-ask");
    box.setAttribute("role", "alertdialog");
    box.append(node("h3", "", question));
    if (detail) {
      const pre = node("pre", "token-fp");
      pre.textContent = detail;
      pre.setAttribute("aria-label", "SHA-256-vingerafdruk");
      box.append(pre);
    }
    const row = node("div", "token-actions");
    const done = (v: boolean): void => { box.remove(); resolve(v); };
    const yes = btn("Ja", "primary");
    const no = btn("Nee", "secondary");
    yes.addEventListener("click", () => done(true));
    no.addEventListener("click", () => done(false));
    row.append(yes, no);
    box.append(row);
    slot.replaceChildren(box);
    yes.focus();
  });
}

/**
 * Formulier 'Host toevoegen': Adres, Wachtwoord, Naam (optioneel) en 'Koppelen' (zonder knop om te sluiten).
 * De velden heten link_adres, link_wachtwoord en link_naam; de labels van het handmatige formulier zijn anders
 * (Titel/Server-URL), zodat een tester op label nooit het verkeerde veld vult.
 * Geavanceerd (Proxmox-gebruiker en handmatig token) staat buiten dit formulier, zodat het wachtwoordveld niet als
 * inlogformulier wordt aangeboden. onLinked ververst de lijst en sluit het formulier.
 */
export function buildLinkForm(notice: FxNotice, onLinked: () => Promise<void>): HTMLElement {
  const box = node("div", "hosts-linkbox");
  const form = node("form", "hosts-form");
  form.noValidate = true;
  form.setAttribute("autocomplete", "off");
  const adres = mkField("link_adres", "Adres", "text", "off", ADDRESS_HINT, true);
  const wachtwoord = mkField("link_wachtwoord", "Wachtwoord", "password", "new-password", "Het wachtwoord van de Proxmox-beheerder. Het wordt niet opgeslagen.", true);
  const naam = mkField("link_naam", "Naam", "text", "off", "Optioneel; leeg = nodenaam van Proxmox");
  const admin = plainField("admin_user", "Proxmox-gebruiker", DEFAULT_ADMIN);
  const adv = node("details", "token-panel");
  const afterManualSave = onLinked;
  const manual = buildManualForm(async () => { await afterManualSave(); notice.show("success", "Host opgeslagen."); });
  adv.append(node("summary", "", "Geavanceerd"), admin.wrap, node("h3", "", "Handmatig met Token-ID en Token-geheim"), manual);
  const slot = node("div");
  const status = node("p", "token-progress");
  status.setAttribute("role", "status");
  status.hidden = true;
  const submit = node("button", "fx-btn fx-btn-primary", "Koppelen");
  submit.type = "submit";
  const actions = node("div", "hosts-form-actions");
  actions.append(submit);
  form.append(adres, wachtwoord, naam, slot, status, actions);
  box.append(form, adv);

  const ask: LinkAsk = {
    trustCertificate: (fp) => askBox(slot, "Dit certificaat vertrouwen?", fp),
    replaceToken: () => askBox(slot, "Token vervangen?", ""),
  };
  const val = (f: FxField): string => f.querySelector("input")?.value ?? "";
  const read = (): LinkValues => ({
    adres: val(adres), wachtwoord: val(wachtwoord), naam: val(naam),
    adminUser: admin.input.value.trim() === DEFAULT_ADMIN ? "" : admin.input.value,
  });
  const setBusy = (on: boolean): void => {
    status.hidden = !on;
    status.textContent = on ? "Bezig met koppelen…" : "";
    submit.textContent = on ? "Koppelen…" : "Koppelen";
    submit.disabled = on;
    submit.setAttribute("aria-busy", on ? "true" : "false");
  };
  form.addEventListener("submit", (ev) => {
    ev.preventDefault();
    if (submit.disabled) return;
    const values = read();
    const bad = validateLinkForm(values);
    adres.error = bad.adres ?? "";
    wachtwoord.error = bad.wachtwoord ?? "";
    if (bad.adres || bad.wachtwoord) {
      notice.show("error", bad.adres || bad.wachtwoord || "");
      (bad.adres ? adres : wachtwoord).focusInput();
      return;
    }
    setBusy(true);
    void linkHost(hostsApi, ask, values).then(async (r) => {
      if (r.ok) {
        form.reset();
        await onLinked();
        notice.show("success", "Host gekoppeld.");
        return;
      }
      if (r.cancelled) { notice.show("error", "Niets gekoppeld en niets opgeslagen."); return; }
      if (r.field) (r.field === "adres" ? adres : wachtwoord).error = r.message;
      notice.show("error", r.message);
    }).catch((e: unknown) => {
      const x = e as { status?: number; body?: never };
      notice.show("error", linkErrorInfo(x.body, x.status ?? 0).message);
    }).finally(() => setBusy(false));
  });
  return box;
}
