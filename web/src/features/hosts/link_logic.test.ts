import { test, eq, ok } from "../../gen/testing";
import { addressCandidates, linkErrorInfo, linkHost, validateLinkForm } from "./link_logic";
import type { LinkApi, LinkAsk, LinkValues } from "./link_logic";
import type { HostInput, HostView, TokenSetupInput } from "./types";

const vals = (o: Partial<LinkValues> = {}): LinkValues => ({ adres: "pve.nl", wachtwoord: "geheim", naam: "", adminUser: "", ...o });
const FP = "AA:BB:CC:DD:EE:FF:00:11:22:33:44:55:66:77:88:99:AA:BB:CC:DD:EE:FF:00:11:22:33:44:55:66:77:88:99";
const err = (status: number, code: string, error = "x"): unknown => ({ status, body: { code, error } });

type Log = { setups: TokenSetupInput[]; checks: HostInput[]; creates: HostInput[] };
function fake(setup: (i: TokenSetupInput, n: number) => unknown): { api: LinkApi; log: Log } {
  const log: Log = { setups: [], checks: [], creates: [] };
  const api: LinkApi = {
    async tokenSetup(i) {
      log.setups.push(i);
      const r = setup(i, log.setups.length);
      if (r instanceof Error || (r && (r as { body?: unknown }).body)) throw r;
      return r as { token_id: string; token_secret: string; connection_ok: boolean };
    },
    async check(i) { log.checks.push(i); return { status: "ok", node: "pve1", nodes: ["pve1"] }; },
    async create(i) { log.creates.push(i); return { id: 1, naam: i.naam, status: "online" } as HostView; },
  };
  return { api, log };
}
const good = { token_id: "fosyx@pve!core", token_secret: "S3", connection_ok: true };
const yes: LinkAsk = { trustCertificate: async () => true, replaceToken: async () => true };
const no: LinkAsk = { trustCertificate: async () => false, replaceToken: async () => false };

test("adres zonder poort: eerst 8006 dan 443", () => {
  eq(JSON.stringify(addressCandidates("pve.nl")), JSON.stringify(["https://pve.nl:8006", "https://pve.nl:443"]));
});
test("adres met poort: alleen die poort", () => {
  eq(JSON.stringify(addressCandidates("10.0.0.5:8007")), JSON.stringify(["https://10.0.0.5:8007"]));
});
test("geplakte url met pad en hash", () => {
  eq(JSON.stringify(addressCandidates("https://192.168.1.10:8006/#v1:0:18:4")), JSON.stringify(["https://192.168.1.10:8006"]));
  eq(JSON.stringify(addressCandidates("https://192.168.1.10:8006/#/v1")), JSON.stringify(["https://192.168.1.10:8006"]));
});
test("ongeldig adres geeft geen kandidaten", () => {
  eq(addressCandidates("").length, 0);
  eq(addressCandidates("ftp://pve").length, 0);
  eq(addressCandidates("a b").length, 0);
  eq(addressCandidates("pve:99999").length, 0);
});
test("leeg adres en wachtwoord geven de exacte meldingen", () => {
  const e = validateLinkForm(vals({ adres: " ", wachtwoord: "" }));
  eq(e.adres, "Adres is verplicht");
  eq(e.wachtwoord, "Wachtwoord is verplicht");
  eq(Object.keys(validateLinkForm(vals())).length, 0);
});
test("leeg formulier stuurt niets naar Proxmox", async () => {
  const { api, log } = fake(() => good);
  const r = await linkHost(api, yes, vals({ wachtwoord: "" }));
  ok(!r.ok);
  if (!r.ok) eq(r.message, "Wachtwoord is verplicht");
  eq(log.setups.length + log.checks.length + log.creates.length, 0);
});
test("leeg adres stuurt niets en noemt Adres is verplicht", async () => {
  const { api, log } = fake(() => good);
  const r = await linkHost(api, yes, vals({ adres: "  " }));
  ok(!r.ok);
  if (!r.ok) eq(r.message, "Adres is verplicht");
  eq(log.setups.length, 0);
});
test("koppelen in één handeling; lege naam wordt nodenaam", async () => {
  const { api, log } = fake(() => good);
  const r = await linkHost(api, yes, vals());
  ok(r.ok);
  eq(log.creates[0]?.naam, "pve1");
  eq(log.creates[0]?.token_id, "fosyx@pve!core");
  eq(log.setups[0]?.admin_password, "geheim");
  eq(log.setups[0]?.admin_user, undefined);
});
test("ingevulde naam wint van nodenaam", async () => {
  const { api, log } = fake(() => good);
  await linkHost(api, yes, vals({ naam: "  Mijn host " }));
  eq(log.creates[0]?.naam, "Mijn host");
});
test("poort 8006 onbereikbaar: daarna 443", async () => {
  const { api, log } = fake((_i, n) => (n === 1 ? err(502, "geen_verbinding") : good));
  const r = await linkHost(api, yes, vals());
  ok(r.ok);
  eq(log.setups[0]?.host_url, "https://pve.nl:8006");
  eq(log.setups[1]?.host_url, "https://pve.nl:443");
  eq(log.creates[0]?.adres, "https://pve.nl:443");
});
test("adres met poort: geen tweede poging", async () => {
  const { api, log } = fake(() => err(502, "geen_verbinding"));
  const r = await linkHost(api, yes, vals({ adres: "pve.nl:8006" }));
  ok(!r.ok);
  eq(log.setups.length, 1);
});
test("onbekend certificaat: ja gaat verder met vingerafdruk", async () => {
  const { api, log } = fake((i) => (i.trust_fingerprint ? good : err(502, "certificaat_onbekend", `onbekend ${FP}`)));
  const r = await linkHost(api, yes, vals());
  ok(r.ok);
  eq(log.setups[1]?.trust_fingerprint, FP);
  eq(log.creates[0]?.zelfondertekend_accepteren, true);
});
test("onbekend certificaat: nee slaat niets op", async () => {
  const { api, log } = fake(() => err(502, "certificaat_onbekend", `onbekend ${FP}`));
  const r = await linkHost(api, no, vals());
  ok(!r.ok && r.cancelled);
  eq(log.creates.length, 0);
});
test("bestaand token: nee laat alles ongewijzigd", async () => {
  const { api, log } = fake(() => err(409, "token_exists"));
  const r = await linkHost(api, no, vals());
  ok(!r.ok && r.cancelled);
  eq(log.setups.length, 1);
  eq(log.creates.length, 0);
});
test("bestaand token: ja vervangt", async () => {
  const { api, log } = fake((i) => (i.replace ? good : err(409, "token_exists")));
  ok((await linkHost(api, yes, vals())).ok);
  eq(log.setups[1]?.replace, true);
});
test("onjuist wachtwoord: gewone taal, niets opgeslagen", async () => {
  const { api, log } = fake(() => err(401, "aanmelding_mislukt"));
  const r = await linkHost(api, yes, vals());
  ok(!r.ok && r.field === "wachtwoord");
  if (!r.ok) eq(r.message, "Wachtwoord onjuist. Controleer het wachtwoord van de Proxmox-beheerder en probeer opnieuw.");
  eq(log.creates.length, 0);
});
test("foutmeldingen bevatten geen token, gebruiker of rol", () => {
  for (const c of ["aanmelding_mislukt", "token_geen_rechten", "geen_verbinding", "iets_anders"]) {
    const m = linkErrorInfo({ code: c, error: "fosyx@pve!core FosyxCore" }, 500).message.toLowerCase();
    ok(!m.includes("fosyx@pve") && !m.includes("token-id") && !m.includes("fosyxcore"));
    ok(!m.includes("koppelen is mislukt"));
  }
});
test("handmatig koppelen met eigen token slaat token-setup over", async () => {
  const { api, log } = fake(() => good);
  const r = await linkHost(api, yes, vals({ wachtwoord: "", manual: { tokenId: "a@pve!b", tokenSecret: "zz" } }));
  ok(r.ok);
  eq(log.setups.length, 0);
  eq(log.creates[0]?.token_id, "a@pve!b");
});
test("beheerdersnaam uit Geavanceerd wordt meegestuurd", async () => {
  const { api, log } = fake(() => good);
  await linkHost(api, yes, vals({ adminUser: " admin@pve " }));
  eq(log.setups[0]?.admin_user, "admin@pve");
});
