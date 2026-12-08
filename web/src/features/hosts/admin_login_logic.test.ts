import { test, eq } from "../../gen/testing";
import { isAdminLoginFailure } from "./cert_logic";

test("aanmelding geweigerd herkend aan code", () => {
  eq(isAdminLoginFailure({ error: "x", code: "aanmelding_mislukt" }), true);
});

test("aanmelding geweigerd herkend aan voorvoegsel in de tekst", () => {
  eq(isAdminLoginFailure({ error: "aanmelding_mislukt: Aanmelden bij Proxmox is mislukt." }), true);
});

test("andere 401 is geen geweigerde aanmelding", () => {
  eq(isAdminLoginFailure({ error: "unauthorized" }), false);
  eq(isAdminLoginFailure(null), false);
  eq(isAdminLoginFailure(undefined), false);
});
