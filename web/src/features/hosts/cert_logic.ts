import { splitApiError } from "./logic";
import type { ApiErrorBody, FormErrors } from "./types";

const ADDRESS_CODES = ["host_niet_gevonden", "geen_verbinding", "certificaat_onbetrouwbaar", "host_onbereikbaar"];
const TOP_CODES = ["token_geen_rechten", "proxmox_status"];

/** true als bij deze foutcode het vakje 'Zelfondertekend certificaat accepteren' getoond moet worden. */
export function offerSelfSigned(code: string | undefined): boolean {
  return code === "certificaat_onbetrouwbaar";
}

/** Haalt een voorvoegsel "code: " (kleine letters, cijfers, _) van een servermelding. */
export function plainMessage(text: string): string {
  const m = /^[a-z0-9_]+: ([\s\S]*)$/.exec(text);
  return m?.[1] ?? text;
}

/**
 * true als de body een geweigerde Proxmox-aanmelding beschrijft (token-setup, 401): code "aanmelding_mislukt" of een
 * foutmelding die met "aanmelding_mislukt:" begint (de server zet de code alleen in de tekst). Dit is geen verlopen sessie.
 */
export function isAdminLoginFailure(body: ApiErrorBody | null | undefined): boolean {
  return body?.code === "aanmelding_mislukt" || (body?.error ?? "").startsWith("aanmelding_mislukt:");
}

/**
 * Formulierfouten voor 'Verbinding testen' en 'Host toevoegen'. Adresfouten (host_niet_gevonden, geen_verbinding,
 * certificaat_onbetrouwbaar, host_onbereikbaar) komen in top én bij het veld adres; token_geen_rechten en proxmox_status
 * alleen in top. Overige codes: splitApiError. De melding is zonder "code: ".
 */
export function splitHostError(body: ApiErrorBody | null | undefined): FormErrors {
  const message = plainMessage(body?.error || "Er ging iets mis. Probeer het opnieuw.");
  const code = body?.code ?? "";
  if (ADDRESS_CODES.includes(code)) return { top: message, fields: { adres: message } };
  if (TOP_CODES.includes(code)) return { top: message, fields: {} };
  return splitApiError(body);
}
