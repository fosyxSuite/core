import type { ApiErrorBody, FixInput, PermStatus } from "./types";

/**
 * Regel boven de rechtenlijst. Geen status of status.compleet: "Alle benodigde rechten zijn aanwezig."
 * Anders: "Ontbrekend: a, b" (de namen uit status.ontbrekend, gescheiden door ", ").
 */
export function missingLabel(status: PermStatus | null | undefined): string {
  if (!status || status.compleet) {
    return "Alle benodigde rechten zijn aanwezig.";
  }
  return `Ontbrekend: ${status.ontbrekend.join(", ")}`;
}

/** true als de knop 'SSH-toegang instellen' getoond moet worden: isAdmin is true, status bestaat en er ontbreekt minstens één recht. */
export function showFixButton(status: PermStatus | null | undefined, isAdmin: boolean): boolean {
  return isAdmin && status != null && status.ontbrekend.length > 0;
}

/**
 * Controleert het SSH-formulier. Precies één van sleutel en wachtwoord (na trim niet leeg) is toegestaan.
 * Geen van beide: { sleutel: "Geef een SSH-sleutel of een wachtwoord." }.
 * Beide: { sleutel: "Kies één van beide.", wachtwoord: "Kies één van beide." }. Geldig: {}.
 */
export function validateFixForm(values: { sleutel: string; wachtwoord: string }): Record<string, string> {
  const heeftSleutel = values.sleutel.trim() !== "";
  const heeftWachtwoord = values.wachtwoord.trim() !== "";

  if (!heeftSleutel && !heeftWachtwoord) {
    return { sleutel: "Geef een SSH-sleutel of een wachtwoord." };
  }
  if (heeftSleutel && heeftWachtwoord) {
    return { sleutel: "Kies één van beide.", wachtwoord: "Kies één van beide." };
  }
  return {};
}

/**
 * Bouwt de body voor de fix-aanroep: alleen het gevulde veld (sleutel ongewijzigd, wachtwoord ongewijzigd; geen
 * trimmen van het wachtwoord). Is de sleutel gevuld (na trim), dan { sleutel }; anders { wachtwoord }.
 */
export function buildFixPayload(values: { sleutel: string; wachtwoord: string }): FixInput {
  if (values.sleutel.trim() !== "") {
    return { sleutel: values.sleutel };
  }
  return { wachtwoord: values.wachtwoord };
}

/**
 * Nederlandse melding bij een mislukte fix of controle. body.error heeft vaak de vorm "code: tekst" (bv.
 * "ssh_mislukt: De SSH-verbinding ... mislukt."): geef de tekst zonder de code terug. Is er geen body.error: status 401 of
 * 403 -> "Je hebt hier geen rechten voor."; anders "Er ging iets mis. Probeer het opnieuw." Een "code: " voorvoegsel is
 * alleen kleine letters, cijfers en _ . Gebruik nooit de ingevulde geheimen in de tekst.
 */
export function fixErrorMessage(body: ApiErrorBody | null | undefined, status: number): string {
  const fout = body?.error;
  if (fout) {
    const m = /^[a-z0-9_]+: ([\s\S]*)$/.exec(fout);
    const tekst = m?.[1] ?? fout;
    if (tekst.trim() !== "") {
      return tekst;
    }
  }
  if (status === 401 || status === 403) {
    return "Je hebt hier geen rechten voor.";
  }
  return "Er ging iets mis. Probeer het opnieuw.";
}
