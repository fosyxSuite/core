import { test, eq, ok } from "../../gen/testing";
import { linkErrorInfo } from "./link_logic";

test("400 met adresfout noemt het veld adres", () => {
  const r = linkErrorInfo({ error: "Controleer de gemarkeerde velden.", code: "validatie_mislukt", fields: { adres: "is ongeldig" } }, 400);
  eq(r.message, "Adres klopt niet");
  eq(r.field, "adres");
});

test("400 met naamfout noemt het veld naam zonder veldmarkering", () => {
  const r = linkErrorInfo({ error: "x", fields: { naam: "is verplicht" } }, 400);
  eq(r.message, "Naam klopt niet");
  eq(r.field, undefined);
});

test("400 zonder velden noemt de stap en niet de verboden zin", () => {
  const m = linkErrorInfo({ error: "kapot" }, 400).message;
  eq(m, "De verbinding met Proxmox is bij deze stap mislukt. Controleer het adres en het wachtwoord en probeer opnieuw.");
  ok(!m.includes("Koppelen is mislukt"));
});

test("onjuist wachtwoord is de precieze zin bij het wachtwoordveld", () => {
  const r = linkErrorInfo({ code: "aanmelding_mislukt", error: "aanmelding_mislukt: nee" }, 502);
  eq(r.field, "wachtwoord");
  eq(r.message, "Wachtwoord onjuist. Controleer het wachtwoord van de Proxmox-beheerder en probeer opnieuw.");
});

test("onbereikbaar noemt poort 8006 en 443", () => {
  const r = linkErrorInfo({ code: "host_onbereikbaar" }, 502);
  eq(r.field, "adres");
  eq(r.message, "Host onbereikbaar op poort 8006 en 443. Controleer het adres en of Proxmox draait.");
});

test("servertekst voor een leeg adres wordt Adres is verplicht", () => {
  eq(linkErrorInfo({ error: "Vul het adres van de Proxmox-host in." }, 400).message, "Adres is verplicht");
  eq(linkErrorInfo({ error: "Vul het beheerderswachtwoord (of een beheer-API-token) in." }, 400).message, "Wachtwoord is verplicht");
});
