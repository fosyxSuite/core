import type { RemoveAction } from "./types";

/**
 * Tekst bij de keuze. actie "verwijderen": `Alle gegevens van ${naam} worden definitief verwijderd. Dit kan niet ongedaan
 * worden gemaakt.`; actie "bewaren": `De gegevens van ${naam} blijven staan; alleen de toegang van de module wordt ingetrokken.`
 */
export function warningText(actie: RemoveAction, naam: string): string {
  if (actie === "verwijderen") {
    return `Alle gegevens van ${naam} worden definitief verwijderd. Dit kan niet ongedaan worden gemaakt.`;
  }
  return `De gegevens van ${naam} blijven staan; alleen de toegang van de module wordt ingetrokken.`;
}

/** Label van de bevestigknop: busy "Bezig…"; anders bewaren "Database bewaren", verwijderen "Database verwijderen". */
export function confirmLabel(actie: RemoveAction, busy: boolean): string {
  if (busy) {
    return "Bezig…";
  }
  return actie === "verwijderen" ? "Database verwijderen" : "Database bewaren";
}

/**
 * Foutmelding voor de dialoog. message zonder voorvoegsel "code: " (alleen kleine letters, cijfers en _ voor de dubbele
 * punt; trim); is die niet leeg, dan die tekst. Anders op status: 400 "De keuze of bevestiging is ongeldig.", 401 of 403 "Je
 * hebt hier geen rechten voor.", 404 "Voor deze module is geen database gevonden.", 409 "De database bestaat al en wordt
 * niet overschreven.", anders "Er ging iets mis. Probeer het opnieuw."
 */
export function errorText(status: number, message?: string): string {
  const tekst = (message ?? "").trim().replace(/^[a-z0-9_]+:\s*/, "").trim();
  if (tekst !== "") {
    return tekst;
  }
  switch (status) {
    case 400:
      return "De keuze of bevestiging is ongeldig.";
    case 401:
    case 403:
      return "Je hebt hier geen rechten voor.";
    case 404:
      return "Voor deze module is geen database gevonden.";
    case 409:
      return "De database bestaat al en wordt niet overschreven.";
    default:
      return "Er ging iets mis. Probeer het opnieuw.";
  }
}
