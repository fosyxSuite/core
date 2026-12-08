import { test, eq } from "../../gen/testing";
import { confirmLabel, errorText, warningText } from "./logic";

test("waarschuwing bij verwijderen noemt de module en dat het definitief is", () => {
  eq(warningText("verwijderen", "FosyxLog"), "Alle gegevens van FosyxLog worden definitief verwijderd. Dit kan niet ongedaan worden gemaakt.");
});
test("tekst bij bewaren", () => {
  eq(warningText("bewaren", "FosyxLog"), "De gegevens van FosyxLog blijven staan; alleen de toegang van de module wordt ingetrokken.");
});
test("label van de knop volgt keuze en laadstaat", () => {
  eq(confirmLabel("bewaren", false), "Database bewaren");
  eq(confirmLabel("verwijderen", false), "Database verwijderen");
  eq(confirmLabel("verwijderen", true), "Bezig…");
  eq(confirmLabel("bewaren", true), "Bezig…");
});
test("foutmelding: tekst van de server zonder code", () => {
  eq(errorText(409, "database_bestaat: De database bestaat al."), "De database bestaat al.");
  eq(errorText(502, "  Kapot  "), "Kapot");
});
test("foutmelding op status zonder tekst", () => {
  eq(errorText(400), "De keuze of bevestiging is ongeldig.");
  eq(errorText(401, ""), "Je hebt hier geen rechten voor.");
  eq(errorText(403), "Je hebt hier geen rechten voor.");
  eq(errorText(404), "Voor deze module is geen database gevonden.");
  eq(errorText(409), "De database bestaat al en wordt niet overschreven.");
  eq(errorText(500), "Er ging iets mis. Probeer het opnieuw.");
  eq(errorText(0, undefined), "Er ging iets mis. Probeer het opnieuw.");
});
