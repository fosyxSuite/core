import { test, eq } from "../../gen/testing";
import { alertText, containerLabel, countUnhealthy, formatPercent, healthLabel, hostStatusLabel } from "./logic";
import type { AppStatus, HostMonitor } from "./types";

function app(naam: string, bad: boolean): AppStatus {
  return {
    naam, containerstatus: "running", gezondheid: bad ? "unhealthy" : "healthy", cpu_procent: 1,
    geheugen_gebruikt: 1, geheugen_totaal: 2, schijf_gebruikt: 1, schijf_totaal: 2, versie: "v1", niet_gezond: bad,
  };
}

test("countUnhealthy telt over alle hosts", () => {
  const hosts: HostMonitor[] = [
    { id: 1, naam: "a", status: "online", applicaties: [app("x", true), app("y", false)] },
    { id: 2, naam: "b", status: "onbereikbaar", applicaties: [] },
    { id: 3, naam: "c", status: "online", applicaties: [app("z", true)] },
  ];
  eq(countUnhealthy(hosts), 2);
  eq(countUnhealthy([]), 0);
});

test("alertText kent enkelvoud, meervoud en niets", () => {
  eq(alertText(0), "");
  eq(alertText(1), "1 applicatie is niet gezond");
  eq(alertText(3), "3 applicaties zijn niet gezond");
});

test("labels zijn Nederlands met Onbekend als terugval", () => {
  eq(containerLabel("running"), "Draait");
  eq(containerLabel("stopped"), "Gestopt");
  eq(containerLabel("unknown"), "Onbekend");
  eq(healthLabel("healthy"), "Gezond");
  eq(healthLabel("unhealthy"), "Niet gezond");
  eq(healthLabel(""), "Onbekend");
  eq(hostStatusLabel("online"), "Online");
  eq(hostStatusLabel("onbereikbaar"), "Onbereikbaar");
  eq(hostStatusLabel("rommel"), "Onbekend");
});

test("formatPercent gebruikt komma en begrenst", () => {
  eq(formatPercent(12.5), "12,5%");
  eq(formatPercent(100), "100%");
  eq(formatPercent(250), "100%");
  eq(formatPercent(-3), "0%");
  eq(formatPercent(Number.NaN), "0%");
});
