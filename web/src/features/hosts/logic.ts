import type { ApiErrorBody, FormErrors } from "./types";

export function formatBytes(n: number): string {
  if (!Number.isFinite(n) || n < 0) {
    return "0 B";
  }

  const units = ["B", "KB", "MB", "GB", "TB"];
  let value = n;
  let unitIndex = 0;

  while (value >= 1024 && unitIndex < units.length - 1) {
    value /= 1024;
    unitIndex++;
  }

  const rounded = Math.round(value * 10) / 10;
  const unit = units[unitIndex];

  if (Number.isInteger(rounded)) {
    return `${rounded} ${unit}`;
  }

  const formatted = rounded.toFixed(1).replace(".", ",");
  return `${formatted} ${unit}`;
}

/**
 * Gebruik in procenten voor een balk: round(used / total * 100), begrensd op 0..100.
 * total <= 0, NaN of negatieve used geeft 0.
 */
export function usagePercent(used: number, total: number): number {
  if (Number.isNaN(used) || Number.isNaN(total) || total <= 0 || used < 0) {
    return 0;
  }
  const percent = Math.round((used / total) * 100);
  return percent > 100 ? 100 : percent;
}

/** Nederlands label van een hoststatus: "online" -> "Online", "offline" -> "Offline", anders "Onbekend". */
export function statusLabel(status: string): string {
  const s = status.toLowerCase();
  if (s === "online") return "Online";
  if (s === "offline") return "Offline";
  return "Onbekend";
}

/**
 * Zet een API-foutbody om naar formulierfouten (FormErrors = { top, fields }).
 * - body.fields niet leeg: fields = body.fields, top = "Controleer de gemarkeerde velden."
 * - code "token_ongeldig": fields.token_secret = de foutmelding, top = "".
 * - code "host_onbereikbaar": fields.adres = de foutmelding, top = "".
 * - anders: fields = {}, top = de foutmelding.
 * Gebruik "Er ging iets mis. Probeer het opnieuw." als de foutmelding ontbreekt of leeg is.
 */
// Herstel: API-veldfouten krijgen voorrang, bekende foutcodes verwijzen naar hun veld en overige fouten verschijnen bovenaan.
export function splitApiError(body: ApiErrorBody | null | undefined): FormErrors {
  const fields = body?.fields;
  if (fields && Object.keys(fields).length > 0) {
    return { top: "Controleer de gemarkeerde velden.", fields };
  }

  const message = body?.error || "Er ging iets mis. Probeer het opnieuw.";
  switch (body?.code) {
    case "token_ongeldig":
      return { top: "", fields: { token_secret: message } };
    case "host_onbereikbaar":
      return { top: "", fields: { adres: message } };
    default:
      return { top: message, fields: {} };
  }
}
