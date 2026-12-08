import { test, eq } from "../../gen/testing";
import { canRetry, operationIdFromHash, statusLabel, stepSummary } from "./logic";
import type { StepView } from "./types";

function step(seq: number, status: string): StepView {
  return { seq, name: `s${seq}`, status, resumable: false, lastLog: "" };
}

test("statusLabel geeft Nederlandse labels", () => {
  eq(statusLabel("PENDING"), "Wacht");
  eq(statusLabel("RUNNING"), "Bezig");
  eq(statusLabel("DONE"), "Klaar");
  eq(statusLabel("FAILED"), "Mislukt");
  eq(statusLabel("SKIPPED"), "Overgeslagen");
  eq(statusLabel("done"), "Klaar");
  eq(statusLabel("iets"), "Onbekend");
});

test("canRetry alleen voor admin bij FAILED", () => {
  eq(canRetry("admin", "FAILED"), true);
  eq(canRetry("user", "FAILED"), false);
  eq(canRetry("admin", "DONE"), false);
  eq(canRetry("admin", "RUNNING"), false);
  eq(canRetry("admin", "PENDING"), false);
});

test("operationIdFromHash leest het id uit query of pad", () => {
  eq(operationIdFromHash("#/operations?id=abc"), "abc");
  eq(operationIdFromHash("#/operations/abc"), "abc");
  eq(operationIdFromHash("#/operations?id=a%20b"), "a b");
  eq(operationIdFromHash("#/operations"), "");
  eq(operationIdFromHash("#/operations?id="), "");
  eq(operationIdFromHash("#/hosts?id=abc"), "");
  eq(operationIdFromHash(""), "");
});

test("stepSummary telt DONE en SKIPPED als klaar", () => {
  eq(stepSummary([]), "Geen stappen");
  eq(stepSummary([step(1, "DONE"), step(2, "PENDING"), step(3, "FAILED")]), "1 van 3 stappen klaar");
  eq(stepSummary([step(1, "DONE"), step(2, "SKIPPED")]), "2 van 2 stappen klaar");
});
