import { test, eq } from "../../gen/testing";
import { buildTokenSetupInput, extractFingerprint, normalizeHostUrl, tokenIdFor, tokenSetupMessage } from "./token_logic";

const base = {
  hostUrl: "pve", adminUser: "", adminSecret: "wachtwoord", user: "", role: "", tokenName: "",
  trust: false, fingerprint: "", replace: false,
};
const FP = Array.from({ length: 32 }, (_, i) => (i + 10).toString(16).toUpperCase().padStart(2, "0")).join(":");

test("normalizeHostUrl vult https en poort 8006 aan", () => {
  eq(normalizeHostUrl("proxmoxhost"), "https://proxmoxhost:8006");
  eq(normalizeHostUrl(" 10.0.0.5:8007 "), "https://10.0.0.5:8007");
  eq(normalizeHostUrl("https://proxmoxhost:8006"), "https://proxmoxhost:8006");
  eq(normalizeHostUrl("https://pve"), "https://pve:8006");
  eq(normalizeHostUrl("https://pve:8006/"), "https://pve:8006");
});

test("normalizeHostUrl geeft leeg bij leeg of ongeldig adres", () => {
  for (const v of ["", "   ", "ftp://pve", "pve host", "pve:99999", "https://pve:8006/x?y=1"]) eq(normalizeHostUrl(v), "");
});

test("tokenIdFor gebruikt standaardwaarden", () => {
  eq(tokenIdFor("", ""), "fosyx@pve!core");
  eq(tokenIdFor("beheer@pve", "mijn"), "beheer@pve!mijn");
});

test("buildTokenSetupInput laat lege velden weg en normaliseert het adres", () => {
  eq(buildTokenSetupInput(base), { host_url: "https://pve:8006", admin_password: "wachtwoord" });
});

test("buildTokenSetupInput herkent beheer-token en neemt opties over", () => {
  const out = buildTokenSetupInput({
    ...base, adminUser: "root@pam", adminSecret: "root@pam!adm=abc", user: "x@pve", role: "R", tokenName: "t",
    trust: true, fingerprint: FP, replace: true,
  });
  eq(out, {
    host_url: "https://pve:8006", admin_user: "root@pam", admin_token: "root@pam!adm=abc", user: "x@pve", role: "R",
    token_name: "t", trust_fingerprint: FP, replace: true,
  });
});

test("buildTokenSetupInput stuurt vingerafdruk alleen bij aangevinkt vertrouwen", () => {
  eq(buildTokenSetupInput({ ...base, fingerprint: FP }).trust_fingerprint, undefined);
});

test("wachtwoord wordt niet getrimd", () => {
  eq(buildTokenSetupInput({ ...base, adminSecret: " pw " }).admin_password, " pw ");
});

test("extractFingerprint vindt de vingerafdruk in een melding", () => {
  eq(extractFingerprint(`certificaat_onbekend: niet vertrouwd. SHA-256-vingerafdruk: ${FP}`), FP);
  eq(extractFingerprint("geen afdruk"), "");
  eq(extractFingerprint(undefined), "");
});

test("tokenSetupMessage haalt de code weg en heeft terugvallen", () => {
  eq(tokenSetupMessage({ error: "aanmelding_mislukt: Aanmelden is mislukt." }, 502), "Aanmelden is mislukt.");
  eq(tokenSetupMessage({}, 403), "Je hebt hier geen rechten voor.");
  eq(tokenSetupMessage(null, 400), "Controleer de gemarkeerde velden.");
  eq(tokenSetupMessage(undefined, 500), "Token aanmaken is mislukt. Probeer het opnieuw.");
});
