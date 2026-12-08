import { test, eq } from "../../gen/testing";
import {
  apiFieldErrors, buildListQuery, keyStatusLabel, pageInfo, roleLabel, userStatusLabel, validateKeyName, validateNewUser,
} from "./logic";

test("buildListQuery zet limit, offset, rol en zoekterm in vaste volgorde", () => {
  eq(buildListQuery({ q: " An ", role: "admin", limit: 25, offset: 50 }), "limit=25&offset=50&role=admin&q=An");
  eq(buildListQuery({ q: "", role: "", limit: 25, offset: 0 }), "limit=25&offset=0");
  eq(buildListQuery({ q: "a&b", role: "", limit: 25, offset: 0 }), "limit=25&offset=0&q=a%26b");
});

test("pageInfo geeft bereik en knoppen", () => {
  eq(pageInfo(0, 25, 0), { from: 0, to: 0, hasPrev: false, hasNext: false });
  eq(pageInfo(60, 25, 0), { from: 1, to: 25, hasPrev: false, hasNext: true });
  eq(pageInfo(60, 25, 50), { from: 51, to: 60, hasPrev: true, hasNext: false });
  eq(pageInfo(50, 25, 25), { from: 26, to: 50, hasPrev: true, hasNext: false });
});

test("validateNewUser meldt elk ongeldig veld", () => {
  eq(validateNewUser({ username: "jan", email: "jan@x.nl", password: "een-lang-wachtwoord", role: "user" }), {});
  const e = validateNewUser({ username: " ", email: "geen", password: "kort", role: "" });
  eq(Object.keys(e).sort(), ["email", "password", "role", "username"]);
  eq(e.password, "Wachtwoord moet minimaal 12 tekens hebben");
  eq(validateNewUser({ username: "jan", email: "a@b", password: "een-lang-wachtwoord", role: "admin" }).email, "Vul een geldig e-mailadres in");
});

test("apiFieldErrors haalt veldmeldingen uit de API-tekst", () => {
  eq(
    apiFieldErrors("validation failed: email: must be a valid email address; password: too short"),
    { email: "must be a valid email address", password: "too short" },
  );
  eq(apiFieldErrors("username or email already exists"), { _: "username or email already exists" });
  eq(apiFieldErrors("", { role: "must be admin or user" }), { role: "must be admin or user" });
  eq(apiFieldErrors(""), {});
});

test("validateKeyName eist een naam van hooguit 64 tekens", () => {
  eq(validateKeyName("ci"), "");
  eq(validateKeyName("  "), "Naam is verplicht");
  eq(validateKeyName("x".repeat(64)), "");
  eq(validateKeyName("x".repeat(65)), "Naam mag maximaal 64 tekens hebben");
});

test("labels", () => {
  eq(userStatusLabel(true), "geblokkeerd");
  eq(userStatusLabel(false), "actief");
  eq(keyStatusLabel(true), "ingetrokken");
  eq(keyStatusLabel(false), "actief");
  eq(roleLabel("admin"), "Beheerder");
  eq(roleLabel("user"), "Gebruiker");
});
