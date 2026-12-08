import "./start.css";
import { mountShell, shellConfig } from "./shell";

const OMSCHRIJVING: Record<string, string> = {
  hosts: "Proxmox-host, capaciteit en rechten.",
  monitoring: "Status van applicaties en databaseclusters.",
  databases: "Clusters installeren en beheren.",
  sqlconsole: "SQL uitvoeren op een cluster.",
  modules: "Fosyx-modules bekijken en installeren.",
};

/** Startpagina na inloggen: welkom en, voor admin, een kaart per beheeronderdeel (uit het zijmenu van de app). */
export function renderStart(target: HTMLElement): void {
  const cfg = shellConfig();
  if (!cfg) return;
  const shell = mountShell(target, cfg);
  const page = document.createElement("div");
  page.className = "start-page";
  const h1 = document.createElement("h1");
  h1.textContent = `Welkom, ${cfg.userName}`;
  const lead = document.createElement("p");
  lead.className = "start-lead";
  lead.textContent = "Dit is het beheer van Fosyx Core, het startpunt voor alle Fosyx-applicaties.";
  page.append(h1, lead);
  const items = cfg.sideItems.filter((i) => i.id !== "start");
  if (items.length > 0) {
    const grid = document.createElement("div");
    grid.className = "start-grid";
    for (const i of items) {
      const a = document.createElement("a");
      a.className = "start-card";
      a.href = i.href;
      const name = document.createElement("strong");
      name.textContent = i.label;
      const text = document.createElement("span");
      text.textContent = OMSCHRIJVING[i.id] ?? "";
      a.append(name, text);
      grid.append(a);
    }
    page.append(grid);
  } else {
    const note = document.createElement("section");
    note.className = "start-card";
    const name = document.createElement("strong");
    name.textContent = "Werkplek";
    const text = document.createElement("span");
    text.textContent = "Voor deze rol staan er geen beheeronderdelen open.";
    note.append(name, text);
    page.append(note);
  }
  shell.content.replaceChildren(page);
}
