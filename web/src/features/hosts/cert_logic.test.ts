import { test, eq } from "../../gen/testing";
import { offerSelfSigned, plainMessage, splitHostError } from "./cert_logic";

test("vakje alleen bij certificaat_onbetrouwbaar", () => {
  eq(offerSelfSigned("certificaat_onbetrouwbaar"), true);
  eq(offerSelfSigned("geen_verbinding"), false);
  eq(offerSelfSigned(undefined), false);
});

test("plainMessage haalt de code weg", () => {
  eq(plainMessage("geen_verbinding: Geen verbinding met x (poort dicht of host uit)."), "Geen verbinding met x (poort dicht of host uit).");
  eq(plainMessage("Gewone tekst: met dubbele punt"), "Gewone tekst: met dubbele punt");
});

test("adresfouten komen bij het adres en bovenaan", () => {
  const e = splitHostError({ code: "host_niet_gevonden", error: "host_niet_gevonden: Hostnaam x is niet te vinden." });
  eq(e.top, "Hostnaam x is niet te vinden.");
  eq(e.fields.adres, "Hostnaam x is niet te vinden.");
});

test("token_geen_rechten en proxmox_status alleen bovenaan", () => {
  const a = splitHostError({ code: "token_geen_rechten", error: "token_geen_rechten: Het token heeft geen rechten." });
  eq(a.top, "Het token heeft geen rechten.");
  eq(Object.keys(a.fields).length, 0);
  const b = splitHostError({ code: "proxmox_status", error: "proxmox_status: Proxmox antwoordde met status 500" });
  eq(b.top, "Proxmox antwoordde met status 500");
});

test("token_ongeldig en validatiefouten blijven zoals voorheen", () => {
  eq(splitHostError({ code: "token_ongeldig", error: "Ongeldig" }).fields.token_secret, "Ongeldig");
  eq(splitHostError({ fields: { naam: "is verplicht" } }).fields.naam, "is verplicht");
});
