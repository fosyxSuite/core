import { test, eq, ok } from "../../gen/testing";
import { buildHostInput } from "./host_input_logic";
import { manualErrorMessage, showSelfSignedBox, validateManualForm } from "./manual_form_logic";

test("alle vier velden ingevuld: geen fouten", () => {
  eq(validateManualForm({ naam: "pve", adres: "https://a:8006", token_id: "u@pve!core", token_secret: "s" }), {});
});

test("lege velden krijgen '<veld> is verplicht'", () => {
  const e = validateManualForm({ naam: " ", adres: "", token_id: "x", token_secret: "" });
  eq(e.naam, "Naam is verplicht");
  eq(e.adres, "Adres is verplicht");
  eq(e.token_secret, "Token-geheim is verplicht");
  ok(e.token_id === undefined);
});

test("verzoek bevat token-ID en geheim", () => {
  const i = buildHostInput({ naam: "p", adres: "a", token_id: "t@pve!c", token_secret: "geheim" }, false);
  eq(i.token_id, "t@pve!c");
  eq(i.token_secret, "geheim");
  ok(i.zelfondertekend_accepteren === undefined);
});

test("zelfondertekend vakje komt in het verzoek", () => {
  eq(buildHostInput({ naam: "p", adres: "a", token_id: "t", token_secret: "s" }, true).zelfondertekend_accepteren, true);
});

test("melding zonder code-voorvoegsel", () => {
  eq(manualErrorMessage({ code: "host_niet_gevonden", error: "host_niet_gevonden: Hostnaam x is niet te vinden." }), "Hostnaam x is niet te vinden.");
  eq(manualErrorMessage({ error: "Proxmox antwoordde met status 500" }), "Proxmox antwoordde met status 500");
  eq(manualErrorMessage(null), "Er ging iets mis. Probeer het opnieuw.");
});

test("vakje alleen bij certificaat_onbetrouwbaar", () => {
  eq(showSelfSignedBox({ code: "certificaat_onbetrouwbaar" }), true);
  eq(showSelfSignedBox({ code: "geen_verbinding" }), false);
  eq(showSelfSignedBox(undefined), false);
});
