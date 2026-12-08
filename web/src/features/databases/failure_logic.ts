import type { LogView } from "../operations/types";

/**
 * Volledige foutmelding van een mislukte stap. Neem de laatste logregel met level "error" (hoofdletterongevoelig) van stap `seq`
 * (stepSeq === seq); is die er niet, de laatste error-regel van een willekeurige stap; anders `fallback`.
 * Geef alleen de tekst (message) terug, getrimd.
 */
export function failureDetail(logs: LogView[], seq: number, fallback: string): string {
  const errs = logs.filter((l) => (l.level ?? "").toLowerCase() === "error");
  const own = errs.filter((l) => l.stepSeq === seq);
  const pick = own.length > 0 ? own[own.length - 1] : errs[errs.length - 1];
  const text = pick?.message?.trim() ?? "";
  return text !== "" ? text : fallback;
}
