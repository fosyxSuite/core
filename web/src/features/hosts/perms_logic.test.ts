import { test, eq, ok } from "../../gen/testing";
import { buildFixPayload, fixErrorMessage, missingLabel, showFixButton, validateFixForm } from "./perms_logic";
import type { PermStatus } from "./types";

const missing: PermStatus = {
  rol: "FosyxCore",
  rechten: [{ recht: "Datastore.AllocateTemplate", aanwezig: false }],
  ontbrekend: ["Datastore.AllocateTemplate", "VM.Audit"],
  compleet: false,
};
const complete: PermStatus = { rol: "FosyxCore", rechten: [], ontbrekend: [], compleet: true };

test("missingLabel noemt de ontbrekende rechten", () => {
  eq(missingLabel(missing), "Ontbrekend: Datastore.AllocateTemplate, VM.Audit");
});

test("missingLabel meldt dat alles aanwezig is", () => {
  eq(missingLabel(complete), "Alle benodigde rechten zijn aanwezig.");
  eq(missingLabel(null), "Alle benodigde rechten zijn aanwezig.");
});

test("de knop SSH-toegang instellen alleen bij ontbrekende rechten en admin", () => {
  ok(showFixButton(missing, true));
  ok(!showFixButton(complete, true));
  ok(!showFixButton(missing, false));
  ok(!showFixButton(null, true));
});

test("het formulier eist precies één van sleutel en wachtwoord", () => {
  eq(validateFixForm({ sleutel: "", wachtwoord: "" }), { sleutel: "Geef een SSH-sleutel of een wachtwoord." });
  eq(validateFixForm({ sleutel: "  ", wachtwoord: " " }), { sleutel: "Geef een SSH-sleutel of een wachtwoord." });
  eq(validateFixForm({ sleutel: "k", wachtwoord: "w" }), { sleutel: "Kies één van beide.", wachtwoord: "Kies één van beide." });
  eq(validateFixForm({ sleutel: "k", wachtwoord: "" }), {});
  eq(validateFixForm({ sleutel: "", wachtwoord: "w" }), {});
});

test("buildFixPayload stuurt alleen het gevulde veld", () => {
  eq(buildFixPayload({ sleutel: "KEY", wachtwoord: "" }), { sleutel: "KEY" });
  eq(buildFixPayload({ sleutel: "", wachtwoord: " pw " }), { wachtwoord: " pw " });
});

test("fixErrorMessage haalt de code van de tekst", () => {
  eq(fixErrorMessage({ error: "ssh_mislukt: De SSH-verbinding is mislukt." }, 502), "De SSH-verbinding is mislukt.");
  eq(fixErrorMessage({ error: "Gewone tekst: met dubbele punt" }, 400), "Gewone tekst: met dubbele punt");
  eq(fixErrorMessage(undefined, 403), "Je hebt hier geen rechten voor.");
  eq(fixErrorMessage({}, 500), "Er ging iets mis. Probeer het opnieuw.");
});
