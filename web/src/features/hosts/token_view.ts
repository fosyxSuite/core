import "./token.css";
import type { FxField } from "../huisstijl/lib/index";
import { HostApiError, hostsApi } from "./client";
import { buildTokenSetupInput, extractFingerprint, normalizeHostUrl, tokenIdFor, tokenSetupMessage } from "./token_logic";
import type { TokenFormValues } from "./types";

function el<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function input(label: string, name: string, value: string, type = "text"): { wrap: HTMLElement; input: HTMLInputElement } {
  const wrap = el("label");
  const i = el("input");
  i.type = type;
  i.name = name;
  i.value = value;
  i.autocomplete = type === "password" ? "new-password" : "off";
  i.spellcheck = false;
  wrap.append(el("span", "", label), i);
  return { wrap, input: i };
}

/** Zet de waarde van het <input> in een FxField (value van FxField is alleen-lezen; de input staat in de light DOM). */
export function setFieldValue(f: FxField | undefined, value: string): void {
  const i = f?.querySelector("input");
  if (!i) return;
  i.value = value;
  i.dispatchEvent(new Event("input", { bubbles: true }));
}

/**
 * Zet het vinkje 'Zelfondertekend certificaat accepteren' van het formulier 'Host toevoegen' aan en maakt het zichtbaar,
 * zodat 'Verbinding testen' en 'Opslaan' hetzelfde (vertrouwde) certificaat accepteren als 'Token automatisch aanmaken'.
 */
function acceptSelfSignedInForm(panel: HTMLElement): void {
  const box = panel.closest("form")?.querySelector<HTMLInputElement>('input[name="zelfondertekend_accepteren"]');
  const wrap = box?.parentElement;
  if (!box || !wrap) return;
  wrap.hidden = false;
  wrap.style.display = "flex";
  box.checked = true;
}

/**
 * Paneel 'Token automatisch aanmaken' voor het formulier 'Host toevoegen'. Leest het adres uit het veld "adres", maakt via
 * hostsApi.tokenSetup gebruiker, rol, ACL en token aan en zet Token-ID en Token-geheim in de velden token_id en token_secret.
 * Het beheerderswachtwoord blijft alleen in dit invoerveld en wordt na succes gewist; het gaat nergens anders heen.
 */
export function mountTokenPanel(fields: FxField[]): HTMLElement {
  const byName = (n: string): FxField | undefined => fields.find((f) => f.name === n);
  const panel = el("section", "token-panel");
  panel.dataset.testid = "token-panel";
  const adminUser = input("Beheerder op Proxmox", "admin_user", "root@pam");
  const secret = input("Beheerderswachtwoord (of beheer-API-token)", "admin_secret", "", "password");
  const user = input("Gebruiker", "user", "fosyx@pve");
  const role = input("Rol", "role", "FosyxCore");
  const tokenName = input("Tokennaam", "token_name", "core");
  const idLine = el("p", "token-id");
  const refreshId = (): void => { idLine.textContent = `Aan te maken token: ${tokenIdFor(user.input.value, tokenName.input.value)}`; };
  user.input.addEventListener("input", refreshId);
  tokenName.input.addEventListener("input", refreshId);
  refreshId();

  const trustWrap = el("label", "token-check");
  const trust = el("input");
  trust.type = "checkbox";
  trust.name = "trust";
  const fpText = el("span", "", "Certificaat vertrouwen");
  trustWrap.append(trust, fpText);
  const fp = el("p", "token-fp");
  const trustBox = el("div");
  trustBox.hidden = true;
  trustBox.append(trustWrap, fp);

  const button = document.createElement("fx-button");
  button.setAttribute("label", "Token automatisch aanmaken");
  button.setAttribute("variant", "primary");
  button.setAttribute("type", "button");
  const replaceBtn = document.createElement("fx-button");
  replaceBtn.setAttribute("label", "Bestaand token vervangen");
  replaceBtn.setAttribute("variant", "secondary");
  replaceBtn.setAttribute("type", "button");
  replaceBtn.hidden = true;
  const progress = el("p", "token-progress");
  progress.setAttribute("role", "status");
  progress.hidden = true;
  const result = el("p", "token-result");
  result.setAttribute("role", "status");
  result.hidden = true;
  let fingerprint = "";

  const show = (kind: "success" | "error", text: string): void => { result.hidden = false; result.dataset.kind = kind; result.textContent = text; };
  const busy = (on: boolean): void => {
    progress.hidden = !on;
    progress.textContent = on ? "Token wordt aangemaakt op Proxmox…" : "";
    for (const b of [button, replaceBtn]) on ? b.setAttribute("disabled", "") : b.removeAttribute("disabled");
  };

  const run = async (replace: boolean): Promise<void> => {
    const adresField = byName("adres");
    const url = normalizeHostUrl(adresField?.value ?? "");
    if (!url) {
      if (adresField) adresField.error = "Vul een geldig adres in, bv. https://proxmoxhost:8006.";
      show("error", "Vul eerst het adres van de Proxmox-host in.");
      return;
    }
    if (adresField) adresField.error = "";
    setFieldValue(adresField, url);
    const values: TokenFormValues = {
      hostUrl: url, adminUser: adminUser.input.value, adminSecret: secret.input.value, user: user.input.value,
      role: role.input.value, tokenName: tokenName.input.value, trust: trust.checked, fingerprint, replace,
    };
    result.hidden = true;
    replaceBtn.hidden = true;
    busy(true);
    try {
      const res = await hostsApi.tokenSetup(buildTokenSetupInput(values));
      setFieldValue(byName("token_id"), res.token_id);
      setFieldValue(byName("token_secret"), res.token_secret);
      for (const n of ["token_id", "token_secret"]) { const f = byName(n); if (f) f.error = ""; }
      secret.input.value = "";
      if (trust.checked && fingerprint) acceptSelfSignedInForm(panel);
      trustBox.hidden = true;
      show(res.connection_ok ? "success" : "error", res.connection_ok
        ? `Token ${res.token_id} aangemaakt en verbinding getest. Je kunt de host nu opslaan.`
        : `Token ${res.token_id} aangemaakt, maar de verbindingstest mislukte. Controleer het adres en probeer 'Verbinding testen'.`);
    } catch (e) {
      handleError(e);
    } finally {
      busy(false);
    }
  };

  const handleError = (e: unknown): void => {
    if (!(e instanceof HostApiError)) { show("error", "Token aanmaken is mislukt. Probeer het opnieuw."); return; }
    show("error", tokenSetupMessage(e.body, e.status));
    if (e.body.code === "token_exists") replaceBtn.hidden = false;
    const found = e.body.code === "certificaat_onbekend" ? extractFingerprint(e.body.error) : "";
    if (found) {
      fingerprint = found;
      fp.textContent = `SHA-256-vingerafdruk: ${found}`;
      trustBox.hidden = false;
      trust.checked = false;
    }
    for (const [name, msg] of Object.entries(e.body.fields ?? {})) {
      const f = byName(name === "host_url" ? "adres" : name);
      if (f) f.error = msg;
    }
  };

  button.addEventListener("click", () => { void run(false); });
  replaceBtn.addEventListener("click", () => { void run(true); });
  // Enter in een tekstveld van dit paneel start het aanmaken; het formulier 'Host toevoegen' wordt niet verstuurd.
  panel.addEventListener("keydown", (ev) => {
    const t = ev.target as HTMLInputElement | null;
    if (ev.key !== "Enter" || !t || t.tagName !== "INPUT" || t.type === "checkbox") return;
    ev.preventDefault();
    if (!button.hasAttribute("disabled")) void run(false);
  });
  const actions = el("div", "token-actions");
  actions.append(button, replaceBtn);
  const grid = el("div", "token-grid");
  grid.append(adminUser.wrap, secret.wrap, user.wrap, role.wrap, tokenName.wrap);
  panel.append(
    el("h3", "", "Token automatisch aanmaken"),
    el("p", "token-note", "Vul het adres hierboven in en geef eenmalig de beheerder van Proxmox op. Het wachtwoord wordt niet opgeslagen."),
    grid, idLine, trustBox, actions, progress, result,
  );
  return panel;
}
