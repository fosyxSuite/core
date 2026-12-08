import { test, eq, ok } from "../../gen/testing";
import {
  canRun, clusterLabel, consoleErrorText, formatCell, formatDuration, historyLabel, historyStep, isConnectable,
  parseTimeout, resultSummary, truncationNotice,
} from "./logic";

test("duur onder een seconde in ms", () => { eq(formatDuration(12), "12 ms"); eq(formatDuration(0), "0 ms"); });
test("duur vanaf een seconde met komma", () => { eq(formatDuration(1250), "1,25 s"); eq(formatDuration(30000), "30,00 s"); });
test("duur negatief of NaN is 0", () => { eq(formatDuration(-5), "0 ms"); eq(formatDuration(NaN), "0 ms"); });
test("cellen", () => {
  eq(formatCell(null), "NULL");
  eq(formatCell(undefined), "NULL");
  eq(formatCell(true), "true");
  eq(formatCell({ a: 1 }), '{"a":1}');
  eq(formatCell(42), "42");
});
test("time-out begrensd", () => {
  eq(parseTimeout(""), 30);
  eq(parseTimeout("abc"), 30);
  eq(parseTimeout("0"), 30);
  eq(parseTimeout(" 45 "), 45);
  eq(parseTimeout("999"), 300);
});
test("afkapmelding", () => {
  eq(truncationNotice(false, 1000), "");
  ok(truncationNotice(true, 1000).includes("1000 rijen"));
});
test("samenvatting enkelvoud en meervoud", () => {
  eq(resultSummary(1, 12), "1 rij in 12 ms");
  eq(resultSummary(0, 1500), "0 rijen in 1,50 s");
});
test("foutteksten per status", () => {
  eq(consoleErrorText(403, "forbidden"), "Alleen beheerders mogen de SQL-console gebruiken.");
  eq(consoleErrorText(409, "cluster is not running"), "Het cluster draait niet. Start het cluster en probeer opnieuw.");
  eq(consoleErrorText(502, "could not connect to the cluster"), "Kon geen verbinding maken met het cluster.");
  eq(consoleErrorText(400, "sql is empty or too long"), "De opdracht is leeg of te lang.");
  ok(consoleErrorText(404, "not found").includes("Verbind opnieuw"));
  eq(consoleErrorText(500, "boem"), "Er ging iets mis: boem");
});
test("geschiedenislabel", () => {
  eq(historyLabel({ sql: "\n\n  SELECT   1  \nFROM x", status: "OK" }), "SELECT 1");
  eq(historyLabel({ sql: "SELECT 1", status: "ERROR" }), "✗ SELECT 1");
  eq(historyLabel({ sql: "  ", status: "OK" }), "(leeg)");
  eq(historyLabel({ sql: "x".repeat(80), status: "OK" }).length, 60);
});
test("geschiedenis bladeren", () => {
  eq(historyStep(-1, 3, "older"), 0);
  eq(historyStep(2, 3, "older"), 2);
  eq(historyStep(0, 3, "newer"), -1);
  eq(historyStep(-1, 3, "newer"), -1);
  eq(historyStep(1, 0, "older"), -1);
});
test("uitvoeren alleen met sql en niet bezig", () => {
  eq(canRun("SELECT 1", false), true);
  eq(canRun("  ", false), false);
  eq(canRun("SELECT 1", true), false);
});
test("clusterkeuze", () => {
  eq(isConnectable("RUNNING"), true);
  eq(isConnectable("DEGRADED"), true);
  eq(isConnectable("STOPPED"), false);
  eq(clusterLabel({ name: "crm", status: "RUNNING" }), "crm (RUNNING)");
});
