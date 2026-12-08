import { test, eq, ok } from "../../gen/testing";
import { buildHostInput } from "./host_input_logic";
import { showSelfSignedBox, validateManualForm } from "./manual_form_logic";

const FULL = { naam: "pve1", adres: "https://proxmox2.example.org:443", token_id: "root@pam!fx", token_secret: "geheim" };
const LABEL: Record<string, string> = { naam: "Naam", adres: "Adres", token_id: "Token-ID", token_secret: "Token-geheim" };

test("gevulde velden geven geen 'is verplicht'", () => {
  eq(validateManualForm(FULL), {});
});

test("elk veld afzonderlijk leeg geeft precies die melding", () => {
  for (const key of Object.keys(LABEL)) {
    const v: Record<string, string> = { ...FULL, [key]: "" };
    eq(validateManualForm(v), { [key]: `${LABEL[key]} is verplicht` });
  }
});

test("alleen spaties telt als leeg", () => {
  const v = { ...FULL, naam: "   ", token_secret: "\t " };
  eq(validateManualForm(v), { naam: "Naam is verplicht", token_secret: "Token-geheim is verplicht" });
});

test("alle velden leeg geeft vier meldingen", () => {
  eq(Object.keys(validateManualForm({})).length, 4);
});

test("het vakje verschijnt alleen bij certificaat_onbetrouwbaar", () => {
  ok(showSelfSignedBox({ code: "certificaat_onbetrouwbaar", error: "x" }));
  for (const code of ["host_niet_gevonden", "geen_verbinding", "token_ongeldig", "token_geen_rechten", "proxmox_status", "host_onbereikbaar"]) {
    ok(!showSelfSignedBox({ code, error: "x" }));
  }
  ok(!showSelfSignedBox(null));
});

test("het verzoek bevat de ingevulde waarden en zelfondertekend_accepteren alleen bij aangevinkt", () => {
  const off = buildHostInput(FULL, false);
  eq(off.adres, FULL.adres);
  eq(off.token_id, FULL.token_id);
  eq(off.token_secret, FULL.token_secret);
  ok(off.zelfondertekend_accepteren === undefined);
  eq(buildHostInput(FULL, true).zelfondertekend_accepteren, true);
});
