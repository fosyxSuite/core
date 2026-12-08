import { mountShell } from "./shell";
import { currentTheme, setTheme } from "./lib/index";
import type { FxField, FxNotice, FxTable } from "./lib/index";
import { validateRequired, type AppEntry, type AppsInput } from "./logic";

const REGISTRY: AppEntry[] = [
  { id: "core", name: "Core", href: "#/voorbeeld" },
  { id: "crm", name: "CRM", href: "#/voorbeeld" },
];

const SCENARIOS: Record<string, AppsInput> = {
  "Alleen Core": { registry: REGISTRY, allowedIds: ["core"] },
  "Geen apps": { registry: REGISTRY, allowedIds: [] },
  "Laden mislukt": { registry: REGISTRY, allowedIds: ["core", "crm"], loadFailed: true },
};

function button(label: string, variant: string, onClick: () => void, extra: Record<string, string> = {}): HTMLElement {
  const b = document.createElement("fx-button");
  b.setAttribute("label", label);
  b.setAttribute("variant", variant);
  for (const [k, v] of Object.entries(extra)) b.setAttribute(k, v);
  b.addEventListener("click", onClick);
  return b;
}

function section(title: string, ...kids: HTMLElement[]): HTMLElement {
  const s = document.createElement("section");
  s.className = "fx-section";
  const h = document.createElement("h2");
  h.textContent = title;
  s.append(h, ...kids);
  return s;
}

function row(...kids: HTMLElement[]): HTMLElement {
  const r = document.createElement("div");
  r.className = "fx-row";
  r.append(...kids);
  return r;
}

function buildForm(notice: FxNotice): HTMLElement {
  const form = document.createElement("form");
  form.className = "fx-form";
  form.noValidate = true;
  const fields: FxField[] = [];
  for (const [name, label, type] of [["name", "Naam", "text"], ["email", "E-mailadres", "email"]] as const) {
    const f = document.createElement("fx-field");
    f.setAttribute("name", name);
    f.setAttribute("label", label);
    f.setAttribute("type", type);
    f.setAttribute("required", "");
    fields.push(f);
    form.append(f);
  }
  const submit = button("Opslaan", "primary", () => {}, { type: "submit" });
  form.append(submit);
  form.addEventListener("submit", (ev) => {
    ev.preventDefault();
    const values: Record<string, string> = {};
    for (const f of fields) values[f.name] = f.value;
    const errors = validateRequired(values, { name: "Naam", email: "E-mailadres" });
    for (const f of fields) f.error = errors[f.name] ?? "";
    const first = fields.find((f) => errors[f.name]);
    if (first) {
      notice.show("error", "Controleer de gemarkeerde velden.");
      first.focusInput();
    } else {
      notice.show("success", "Opgeslagen.");
    }
  });
  return form;
}

function buildTables(): HTMLElement[] {
  const cols = [{ key: "name", label: "Naam" }, { key: "role", label: "Rol" }];
  const full = document.createElement("fx-table") as FxTable;
  full.setAttribute("caption", "Gebruikers");
  full.columns = cols;
  full.rows = [{ name: "Anna", role: "admin" }, { name: "Bram", role: "user" }];
  const empty = document.createElement("fx-table") as FxTable;
  empty.setAttribute("caption", "Gebruikers zonder rijen");
  empty.setAttribute("empty-heading", "Nog geen gebruikers");
  empty.setAttribute("empty-text", "Voeg een gebruiker toe om te beginnen.");
  empty.columns = cols;
  empty.rows = [];
  return [full, empty];
}

/** Zelfstandig voorbeeldscherm van de UI-bibliotheek (data uit voorbeeldgegevens, geen API). */
export function renderVoorbeeld(target: HTMLElement): void {
  const notice = document.createElement("fx-notice");
  notice.setAttribute("kind", "info");
  notice.setAttribute("message", "Kies een actie in het gebruikersmenu of probeer de voorbeelden.");
  const log = (text: string): void => notice.show("info", text);

  const shell = mountShell(target, {
    apps: SCENARIOS["Alleen Core"] as AppsInput,
    userName: "Anna de Vries",
    appName: "Core",
    homeHref: "#/voorbeeld",
    sideLabel: "Core",
    sideItems: [
      { id: "voorbeeld", label: "Voorbeeld", href: "#/voorbeeld", current: true },
      { id: "gebruikers", label: "Gebruikers", href: "#/voorbeeld" },
      { id: "tenants", label: "Tenants", href: "#/voorbeeld" },
      { id: "audit", label: "Auditlog", href: "#/voorbeeld" },
    ],
    userActions: {
      profile: () => log("Actie: Profiel"),
      language: () => log("Actie: Taal"),
      timezone: () => log("Actie: Tijdzone"),
      tenant: () => log("Actie: Tenant"),
      logout: () => log("Actie: Uitloggen"),
    },
  });

  const title = document.createElement("h1");
  title.textContent = "Huisstijl";
  const scenarios = row(...Object.entries(SCENARIOS).map(([name, input]) =>
    button(name, "secondary", () => { shell.updateApps(input); log(`App-menu: ${name}`); })));
  const buttons = row(
    button("Primair", "primary", () => log("Primaire knop")),
    button("Secundair", "secondary", () => log("Secundaire knop")),
    button("Verwijderen", "danger", () => log("Gevaarlijke knop")),
    button("Niet beschikbaar", "secondary", () => {}, { disabled: "" }),
  );
  const theme = row(button("Licht / donker", "secondary", () => setTheme(currentTheme() === "dark" ? "light" : "dark")));
  const kinds = row(...(["info", "success", "warning", "error"] as const).map((k) =>
    button(k === "info" ? "Info" : k === "success" ? "Gelukt" : k === "warning" ? "Let op" : "Fout", "secondary", () =>
      notice.show(k, k === "error" ? "Er ging iets mis." : "Dit is een melding."))));

  shell.content.append(
    title,
    section("App-menu", scenarios),
    section("Knoppen", buttons),
    section("Formulier", buildForm(notice)),
    section("Tabellen", ...buildTables()),
    section("Meldingen", kinds, notice),
    section("Thema", theme),
  );
}
