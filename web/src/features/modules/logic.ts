import type { HostOption, InstallDecision, InstallView, ModuleStatus, ModuleView } from "./types";

/**
 * Bepaalt de weergavestatus van een module, in deze volgorde van voorrang:
 * (1) m.geinstalleerd, of install?.status === "klaar" -> "geinstalleerd";
 * (2) install?.status "wacht" of "bezig" -> "bezig";
 * (3) install?.status "mislukt" -> "mislukt";
 * (4) !m.mvp_klaar -> "binnenkort"; (5) anders "niet". install mag null zijn. Hoofdletterongevoelig op install.status.
 */
export function moduleStatus(m: ModuleView, install: InstallView | null): ModuleStatus {
  const s = install?.status.toLowerCase();
  if (m.geinstalleerd || s === "klaar") return "geinstalleerd";
  if (s === "wacht" || s === "bezig") return "bezig";
  if (s === "mislukt") return "mislukt";
  if (!m.mvp_klaar) return "binnenkort";
  return "niet";
}

/** Label: niet "Niet geïnstalleerd", bezig "Bezig met installeren", geinstalleerd "Geïnstalleerd", mislukt "Mislukt", binnenkort "Binnenkort beschikbaar". */
export function statusLabel(s: ModuleStatus): string {
  switch (s) {
    case "niet":
      return "Niet geïnstalleerd";
    case "bezig":
      return "Bezig met installeren";
    case "geinstalleerd":
      return "Geïnstalleerd";
    case "mislukt":
      return "Mislukt";
    case "binnenkort":
      return "Binnenkort beschikbaar";
  }
}

/** Pictogram (één teken): niet "○", bezig "◔", geinstalleerd "✓", mislukt "✕", binnenkort "◷". */
export function statusIcon(s: ModuleStatus): string {
  switch (s) {
    case "niet":
      return "○";
    case "bezig":
      return "◔";
    case "geinstalleerd":
      return "✓";
    case "mislukt":
      return "✕";
    case "binnenkort":
      return "◷";
  }
}

/**
 * Besluit voor de installatieknop. Voorrang in deze volgorde:
 * - geinstalleerd: { enabled:false, label:"", hint:"" } (de view toont dan geen knop);
 * - binnenkort: { enabled:false, label:"Binnenkort beschikbaar", hint:"" };
 * - bezig: { enabled:false, label:"Bezig met installeren", hint:"" };
 * - hosts.length === 0: { enabled:false, label: "Installeren", hint:"Koppel eerst een host om modules te installeren." };
 * - hostId === null (meerdere hosts, nog niets gekozen): { enabled:false, label:"Installeren", hint:"Kies eerst een host." };
 * - m.ontbrekend.length > 0: { enabled:false, label:"Installeren", hint: dependencyHint(m) };
 * - mislukt: { enabled:true, label:"Opnieuw installeren", hint:"" };
 * - anders { enabled:true, label:"Installeren", hint:"" }.
 */
export function installDecision(m: ModuleView, status: ModuleStatus, hosts: HostOption[], hostId: number | null): InstallDecision {
  if (status === "geinstalleerd") return { enabled: false, label: "", hint: "" };
  if (status === "binnenkort") return { enabled: false, label: "Binnenkort beschikbaar", hint: "" };
  if (status === "bezig") return { enabled: false, label: "Bezig met installeren", hint: "" };
  if (hosts.length === 0) {
    return { enabled: false, label: "Installeren", hint: "Koppel eerst een host om modules te installeren." };
  }
  if (hostId === null) return { enabled: false, label: "Installeren", hint: "Kies eerst een host." };
  if (m.ontbrekend.length > 0) return { enabled: false, label: "Installeren", hint: dependencyHint(m) };
  if (status === "mislukt") return { enabled: true, label: "Opnieuw installeren", hint: "" };
  return { enabled: true, label: "Installeren", hint: "" };
}

/**
 * Tekst over ontbrekende afhankelijkheden. m.ontbrekend leeg: "". Anders de volgorde uit m.installatievolgorde (laatste is
 * de module zelf; heeft die lijst geen elementen, gebruik m.ontbrekend): "Eerst A, dan B, dan deze module" waarbij A en B
 * de namen zijn zonder de module zelf (m.naam). Eén afhankelijkheid: "Eerst A, dan deze module".
 * Begin de tekst met "Ontbrekend: A, B. " (m.ontbrekend, gescheiden door ", ") gevolgd door de volgorde.
 */
export function dependencyHint(m: ModuleView): string {
  if (m.ontbrekend.length === 0) return "";
  const volgorde = m.installatievolgorde.length > 0 ? m.installatievolgorde : m.ontbrekend;
  const deps = volgorde.filter((n) => n !== m.naam);
  const stappen = deps.length > 0 ? deps : m.ontbrekend;
  return `Ontbrekend: ${m.ontbrekend.join(", ")}. Eerst ${stappen.join(", dan ")}, dan deze module`;
}

/**
 * Welke host is gekozen: bij precies één host het id van die host (ook als chosen iets anders is); bij meerdere hosts chosen
 * als dat id in de lijst staat, anders null; bij geen hosts null.
 */
export function pickHost(hosts: HostOption[], chosen: number | null): number | null {
  const eerste = hosts[0];
  if (eerste === undefined) return null;
  if (hosts.length === 1) return eerste.id;
  if (chosen !== null && hosts.some((h) => h.id === chosen)) return chosen;
  return null;
}

/** Moet de pagina blijven pollen? true als minstens één install-status "wacht" of "bezig" is (null of andere status telt niet). */
export function shouldPoll(installs: Array<InstallView | null>): boolean {
  return installs.some((i) => {
    if (i === null) return false;
    const s = i.status.toLowerCase();
    return s === "wacht" || s === "bezig";
  });
}

/**
 * Foutmelding bij een mislukte installatie: "Installatie mislukt: <tekst>" met de tekst van de LAATSTE logregel met
 * niveau "fout"; is die er niet, de laatste logregel; is er geen log: "Installatie mislukt: reden onbekend."
 * Zet "." achter de tekst als die nog niet op "." eindigt. install null of niet mislukt: "".
 */
export function failureMessage(install: InstallView | null): string {
  if (install === null || install.status !== "mislukt") return "";
  const fouten = install.log.filter((r) => r.niveau === "fout");
  const laatste = fouten.length > 0 ? fouten[fouten.length - 1] : install.log[install.log.length - 1];
  if (laatste === undefined) return "Installatie mislukt: reden onbekend.";
  const tekst = laatste.tekst.endsWith(".") ? laatste.tekst : `${laatste.tekst}.`;
  return `Installatie mislukt: ${tekst}`;
}

/** Label van een installatie-/logstatus: wacht "Wacht", bezig "Bezig", klaar "Klaar", mislukt "Mislukt", fout "Fout", info "Info", anders de invoer. Hoofdletterongevoelig. */
export function stepLabel(status: string): string {
  switch (status.toLowerCase()) {
    case "wacht":
      return "Wacht";
    case "bezig":
      return "Bezig";
    case "klaar":
      return "Klaar";
    case "mislukt":
      return "Mislukt";
    case "fout":
      return "Fout";
    case "info":
      return "Info";
    default:
      return status;
  }
}

/**
 * Foutmelding uit een API-foutbody: body.error zonder voorvoegsel "code: " (alleen kleine letters, cijfers en _ voor de
 * dubbele punt). Geen error: status 401 of 403 "Je hebt hier geen rechten voor."; anders "Er ging iets mis. Probeer het opnieuw."
 */
export function apiMessage(body: { error?: string } | null | undefined, status: number): string {
  const tekst = (body?.error ?? "").replace(/^[a-z0-9_]+:\s*/, "").trim();
  if (tekst !== "") return tekst;
  if (status === 401 || status === 403) return "Je hebt hier geen rechten voor.";
  return "Er ging iets mis. Probeer het opnieuw.";
}
