import "./token.css";
import { HostApiError, hostsApi } from "./client";
import { buildHostInput } from "./host_input_logic";
import { manualErrorMessage, showSelfSignedBox, validateManualForm } from "./manual_form_logic";

// Veldnamen blijven naam/adres (API); de labels wijken bewust af van het koppelformulier (Adres, Naam).
const FIELDS: { name: string; label: string; type: string }[] = [
  { name: "naam", label: "Titel (handmatig)", type: "text" },
  { name: "adres", label: "Server-URL (handmatig)", type: "text" },
  { name: "token_id", label: "Token-ID", type: "text" },
  { name: "token_secret", label: "Token-geheim", type: "password" },
];

function el<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

/** Formulier met Titel, Server-URL, Token-ID, Token-geheim, 'Verbinding testen' en 'Opslaan'. onSaved ververst de lijst. */
export function buildManualForm(onSaved: () => Promise<void>): HTMLElement {
  const form = el("form", "hosts-form");
  form.noValidate = true;
  form.setAttribute("autocomplete", "off");
  const inputs: Record<string, HTMLInputElement> = {};
  const errs: Record<string, HTMLElement> = {};
  for (const f of FIELDS) {
    const wrap = el("label", "token-field");
    const i = el("input");
    i.type = f.type;
    i.name = f.name;
    i.id = `manual_${f.name}`;
    i.autocomplete = f.type === "password" ? "new-password" : "off";
    i.spellcheck = false;
    i.disabled = false;
    i.readOnly = false;
    inputs[f.name] = i;
    const err = el("small", "token-fielderror");
    err.hidden = true;
    errs[f.name] = err;
    wrap.append(el("span", "", f.label), i, err);
    form.append(wrap);
  }
  // Het vakje bestaat pas in de DOM na een antwoord certificaat_onbetrouwbaar (niet alleen verborgen).
  const certWrap = el("label", "token-check");
  const cert = el("input");
  cert.type = "checkbox";
  cert.name = "zelfondertekend_accepteren";
  cert.checked = false;
  certWrap.append(cert, el("span", "", "Zelfondertekend certificaat accepteren"));
  const alert = el("p", "token-result");
  alert.setAttribute("role", "alert");
  alert.hidden = true;
  const test = el("button", "btn", "Verbinding testen");
  test.type = "button";
  const save = el("button", "btn btn-primary", "Opslaan");
  save.type = "button";
  const actions = el("div", "hosts-form-actions");
  actions.append(test, save);
  form.append(alert, actions);

  const say = (kind: "success" | "error", text: string): void => {
    alert.hidden = false;
    alert.dataset.kind = kind;
    alert.textContent = text;
  };
  const offerCert = (on: boolean): void => {
    if (on) {
      alert.before(certWrap);
    } else {
      certWrap.remove();
      cert.checked = false;
    }
  };
  const run = async (saving: boolean): Promise<void> => {
    const values: Record<string, string> = {};
    for (const f of FIELDS) values[f.name] = inputs[f.name]?.value ?? "";
    const bad = validateManualForm(values);
    for (const f of FIELDS) {
      const e = errs[f.name];
      if (!e) continue;
      e.textContent = bad[f.name] ?? "";
      e.hidden = !bad[f.name];
    }
    const first = Object.values(bad)[0];
    if (first) { say("error", first); return; }
    const input = buildHostInput(values, cert.checked);
    alert.hidden = true;
    test.disabled = save.disabled = true;
    try {
      if (saving) {
        await hostsApi.create(input);
        say("success", "Host opgeslagen.");
        await onSaved();
      } else {
        await hostsApi.check(input);
        say("success", "Verbinding gelukt.");
      }
    } catch (e) {
      const body = e instanceof HostApiError ? e.body : null;
      say("error", manualErrorMessage(body));
      offerCert(showSelfSignedBox(body));
    } finally {
      test.disabled = save.disabled = false;
    }
  };
  test.addEventListener("click", () => { void run(false); });
  save.addEventListener("click", () => { void run(true); });
  form.addEventListener("submit", (ev) => { ev.preventDefault(); void run(false); });
  return form;
}
