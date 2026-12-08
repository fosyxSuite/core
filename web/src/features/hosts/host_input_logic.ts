import type { HostInput } from "./types";

/**
 * Bouwt het verzoek voor POST /api/v1/hosts/check en POST /api/v1/hosts uit de veldwaarden (sleutels: naam, adres,
 * token_id, token_secret, node, label). Naam, adres, token_id, node en label worden getrimd; het token_secret komt
 * letterlijk mee. node en label alleen als ze na trim niet leeg zijn; zelfondertekend_accepteren alleen (true) als
 * selfSigned aan staat.
 */
export function buildHostInput(v: Record<string, string | undefined>, selfSigned: boolean): HostInput {
  const input: HostInput = {
    naam: (v.naam ?? "").trim(),
    adres: (v.adres ?? "").trim(),
    token_id: (v.token_id ?? "").trim(),
    token_secret: v.token_secret ?? "",
  };
  const node = (v.node ?? "").trim();
  const label = (v.label ?? "").trim();
  if (node) input.node = node;
  if (label) input.label = label;
  if (selfSigned) input.zelfondertekend_accepteren = true;
  return input;
}
