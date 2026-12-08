import { test, eq, ok } from "../../gen/testing";
import { buildHostInput } from "./host_input_logic";

const vals = { naam: " Pve ", adres: " https://pve.nl:443 ", token_id: " root@pam!x ", token_secret: " geheim " };

test("token-ID en token-geheim komen in het verzoek", () => {
  const i = buildHostInput(vals, false);
  eq(i.naam, "Pve");
  eq(i.adres, "https://pve.nl:443");
  eq(i.token_id, "root@pam!x");
  eq(i.token_secret, " geheim ");
});

test("zelfondertekend alleen als het vakje aan staat", () => {
  ok(buildHostInput(vals, false).zelfondertekend_accepteren === undefined);
  eq(buildHostInput(vals, true).zelfondertekend_accepteren, true);
});
