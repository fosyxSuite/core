import type { OperationDetail } from "../operations/types";

/** true bij een mislukte status (hoofdletterongevoelig): FAILED, FAILURE of ERROR. */
export function isFailedStatus(status: string): boolean {
  const s = (status ?? "").trim().toUpperCase();
  return s === "FAILED" || s === "FAILURE" || s === "ERROR";
}

/** Nederlands label van een stap- of operatiestatus: In uitvoering, Voltooid, Mislukt, Wacht, Overgeslagen. */
export function stepStatusLabel(status: string): string {
  const s = (status ?? "").trim().toUpperCase();
  if (isFailedStatus(s)) return "Mislukt";
  switch (s) {
    case "RUNNING": return "In uitvoering";
    case "DONE": return "Voltooid";
    case "PENDING": return "Wacht";
    case "SKIPPED": return "Overgeslagen";
    default: return "Onbekend";
  }
}

/** true als de operatie of een van de stappen mislukt is. */
export function operationFailed(op: Pick<OperationDetail, "status" | "steps">): boolean {
  return isFailedStatus(op.status) || (op.steps ?? []).some((s) => isFailedStatus(s.status));
}

/** true als het verversen kan stoppen: operatie DONE of mislukt. */
export function operationFinished(op: Pick<OperationDetail, "status" | "steps">): boolean {
  return (op.status ?? "").trim().toUpperCase() === "DONE" || operationFailed(op);
}
