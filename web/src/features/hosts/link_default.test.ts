import { test, eq } from "../../gen/testing";
import { validateLinkForm } from "./link_logic";

const basis = { adres: "pve.nl", wachtwoord: "geheim", naam: "", adminUser: "" };

test("standaardstand (zonder manual) eist geen token-ID of token-geheim", () => {
  eq(validateLinkForm(basis), {});
});

test("met manual zijn token-ID en token-geheim verplicht", () => {
  const e = validateLinkForm({ ...basis, manual: { tokenId: "", tokenSecret: "" } });
  eq(e.token_id, "Vul het token-ID in.");
  eq(e.token_secret, "Vul het token-geheim in.");
});
