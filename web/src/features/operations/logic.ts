import type { StepView } from "./types";

/**
 * Nederlands label van een operatie- of stapstatus: PENDING "Wacht", RUNNING "Bezig", DONE "Klaar",
 * FAILED "Mislukt", SKIPPED "Overgeslagen", anders "Onbekend". Hoofdletterongevoelig.
 */
export function statusLabel(status: string): string {
  switch (status.toUpperCase()) {
    case "PENDING":
      return "Wacht";
    case "RUNNING":
      return "Bezig";
    case "DONE":
      return "Klaar";
    case "FAILED":
      return "Mislukt";
    case "SKIPPED":
      return "Overgeslagen";
    default:
      return "Onbekend";
  }
}

/** Alleen een admin mag opnieuw proberen, en alleen bij een operatie met status FAILED. */
export function canRetry(role: string, status: string): boolean {
  return role === "admin" && status === "FAILED";
}

/**
 * Haalt het operatie-id uit een locatie-hash: "#/operations?id=abc" of "#/operations/abc" geeft "abc"
 * (gedecodeerd, getrimd). Geen id, een andere pagina of een leeg id geeft "".
 */
export function operationIdFromHash(hash: string): string {
  const prefix = "#/operations";
  if (!hash.startsWith(prefix)) return "";
  const rest = hash.slice(prefix.length);
  let raw: string;
  if (rest.startsWith("/")) {
    raw = rest.slice(1).split("?")[0];
  } else if (rest.startsWith("?")) {
    const param = rest
      .slice(1)
      .split("&")
      .find((p) => p.startsWith("id="));
    if (param === undefined) return "";
    raw = param.slice("id=".length);
  } else {
    return "";
  }
  try {
    return decodeURIComponent(raw).trim();
  } catch {
    return "";
  }
}

/** Samenvatting van de voortgang, bv. "2 van 3 stappen klaar"; (DONE + SKIPPED) telt als klaar; geen stappen: "Geen stappen". */
export function stepSummary(steps: StepView[]): string {
  if (steps.length === 0) return "Geen stappen";
  const done = steps.filter((s) => {
    const status = s.status.toUpperCase();
    return status === "DONE" || status === "SKIPPED";
  }).length;
  return `${done} van ${steps.length} stappen klaar`;
}
