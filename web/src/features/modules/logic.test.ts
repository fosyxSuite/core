import { test, eq } from "../../gen/testing";
import { apiMessage, dependencyHint, failureMessage, installDecision, moduleStatus, pickHost, shouldPoll, statusIcon, statusLabel, stepLabel } from "./logic";
import type { HostOption, InstallView, ModuleView } from "./types";

const base: ModuleView = {
  naam: "FosyxLog", versie: "0.9.0", beschrijving: "Logging", edities: ["CE"], afhankelijkheden: ["FosyxDBM"],
  mvp_klaar: true, geinstalleerd: false, installeerbaar: true, ontbrekend: [], installatievolgorde: ["FosyxLog"],
};
const mod = (o: Partial<ModuleView>): ModuleView => ({ ...base, ...o });
const inst = (status: string, log: InstallView["log"] = []): InstallView => ({ id: 1, module: "FosyxLog", versie: "0.9.0", host: 1, status, stap: "", voortgang: 0, log });
const h1: HostOption[] = [{ id: 1, naam: "pve1" }];
const h2: HostOption[] = [{ id: 1, naam: "pve1" }, { id: 2, naam: "pve2" }];

test("status niet geïnstalleerd", () => eq(moduleStatus(base, null), "niet"));
test("status bezig bij wacht en bezig", () => {
  eq(moduleStatus(base, inst("wacht")), "bezig");
  eq(moduleStatus(base, inst("bezig")), "bezig");
});
test("status geïnstalleerd via catalogus of klaar", () => {
  eq(moduleStatus(mod({ geinstalleerd: true }), null), "geinstalleerd");
  eq(moduleStatus(base, inst("klaar")), "geinstalleerd");
});
test("status mislukt", () => eq(moduleStatus(base, inst("mislukt")), "mislukt"));
test("status binnenkort bij MVP niet klaar", () => eq(moduleStatus(mod({ mvp_klaar: false }), null), "binnenkort"));
test("labels en pictogrammen", () => {
  eq(statusLabel("niet"), "Niet geïnstalleerd");
  eq(statusLabel("bezig"), "Bezig met installeren");
  eq(statusLabel("geinstalleerd"), "Geïnstalleerd");
  eq(statusLabel("mislukt"), "Mislukt");
  eq(statusLabel("binnenkort"), "Binnenkort beschikbaar");
  eq(statusIcon("geinstalleerd"), "✓");
  eq(statusIcon("mislukt"), "✕");
});
test("knop: binnenkort is uitgeschakeld met die tekst", () => {
  eq(installDecision(mod({ mvp_klaar: false }), "binnenkort", h1, 1), { enabled: false, label: "Binnenkort beschikbaar", hint: "" });
});
test("knop: geïnstalleerd en bezig geven geen actieve knop", () => {
  eq(installDecision(base, "geinstalleerd", h1, 1).enabled, false);
  eq(installDecision(base, "bezig", h1, 1), { enabled: false, label: "Bezig met installeren", hint: "" });
});
test("knop: geen hosts of geen keuze", () => {
  eq(installDecision(base, "niet", [], null), { enabled: false, label: "Installeren", hint: "Koppel eerst een host om modules te installeren." });
  eq(installDecision(base, "niet", h2, null), { enabled: false, label: "Installeren", hint: "Kies eerst een host." });
});
test("knop: ontbrekende afhankelijkheid schakelt uit met uitleg", () => {
  const m = mod({ ontbrekend: ["FosyxDBM"], installatievolgorde: ["FosyxDBM", "FosyxLog"] });
  const d = installDecision(m, "niet", h1, 1);
  eq(d.enabled, false);
  eq(d.hint, "Ontbrekend: FosyxDBM. Eerst FosyxDBM, dan deze module");
});
test("knop: installeren en opnieuw installeren", () => {
  eq(installDecision(base, "niet", h1, 1), { enabled: true, label: "Installeren", hint: "" });
  eq(installDecision(base, "mislukt", h1, 1), { enabled: true, label: "Opnieuw installeren", hint: "" });
});
test("afhankelijkheidstekst met twee stappen", () => {
  const m = mod({ naam: "C", ontbrekend: ["A", "B"], installatievolgorde: ["A", "B", "C"] });
  eq(dependencyHint(m), "Ontbrekend: A, B. Eerst A, dan B, dan deze module");
  eq(dependencyHint(base), "");
});
test("hostkeuze", () => {
  eq(pickHost(h1, null), 1);
  eq(pickHost(h1, 9), 1);
  eq(pickHost(h2, null), null);
  eq(pickHost(h2, 2), 2);
  eq(pickHost(h2, 9), null);
  eq(pickHost([], 1), null);
});
test("pollen zolang iets wacht of bezig is", () => {
  eq(shouldPoll([null, inst("bezig")]), true);
  eq(shouldPoll([inst("wacht")]), true);
  eq(shouldPoll([inst("klaar"), inst("mislukt"), null]), false);
});
test("foutmelding uit het log", () => {
  const log = [
    { tijd: "", stap: "a", niveau: "info", tekst: "Start" },
    { tijd: "", stap: "b", niveau: "fout", tekst: "Template ontbreekt" },
    { tijd: "", stap: "b", niveau: "info", tekst: "Opruimen" },
  ];
  eq(failureMessage(inst("mislukt", log)), "Installatie mislukt: Template ontbreekt.");
  eq(failureMessage(inst("mislukt", [log[0]!])), "Installatie mislukt: Start.");
  eq(failureMessage(inst("mislukt")), "Installatie mislukt: reden onbekend.");
  eq(failureMessage(inst("bezig")), "");
  eq(failureMessage(null), "");
});
test("stap- en logstatuslabels", () => {
  eq(stepLabel("wacht"), "Wacht");
  eq(stepLabel("BEZIG"), "Bezig");
  eq(stepLabel("klaar"), "Klaar");
  eq(stepLabel("mislukt"), "Mislukt");
  eq(stepLabel("xyz"), "xyz");
});
test("API-foutmelding", () => {
  eq(apiMessage({ error: "mvp_niet_klaar: Nog niet beschikbaar." }, 409), "Nog niet beschikbaar.");
  eq(apiMessage(null, 403), "Je hebt hier geen rechten voor.");
  eq(apiMessage({}, 500), "Er ging iets mis. Probeer het opnieuw.");
});
