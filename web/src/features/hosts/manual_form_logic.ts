import { offerSelfSigned, plainMessage } from "./cert_logic";
import type { ApiErrorBody } from "./types";

const LABELS: [string, string][] = [
  ["naam", "Naam"],
  ["adres", "Adres"],
  ["token_id", "Token-ID"],
  ["token_secret", "Token-geheim"],
];

/** Lege verplichte velden (na trim) geven "<Label> is verplicht"; ingevulde velden geven geen fout. */
export function validateManualForm(v: Record<string, string | undefined>): Record<string, string> {
  const errors: Record<string, string> = {};
  for (const [key, label] of LABELS) {
    if ((v[key] ?? "").trim() === "") errors[key] = `${label} is verplicht`;
  }
  return errors;
}

/** Tekst voor het alert-element: het veld 'melding'/'error' van het antwoord zonder "code: ", anders een algemene tekst. */
export function manualErrorMessage(body: ApiErrorBody | null | undefined): string {
  const text = body?.error ?? "";
  return text.trim() === "" ? "Er ging iets mis. Probeer het opnieuw." : plainMessage(text);
}

/** true als het vakje 'Zelfondertekend certificaat accepteren' getoond moet worden. */
export function showSelfSignedBox(body: ApiErrorBody | null | undefined): boolean {
  return offerSelfSigned(body?.code);
}
