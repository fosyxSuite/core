import type { ApiErrorBody, TokenFormValues, TokenSetupInput } from "./types";

/**
 * Zelfde regels als NormalizeHostURL in features/hosttoken/logic.go. Geeft de volledige URL terug, of "" bij leeg of
 * ongeldig adres. "proxmoxhost" -> "https://proxmoxhost:8006"; "10.0.0.5:8007" -> "https://10.0.0.5:8007";
 * "https://pve:8006/" -> "https://pve:8006"; "https://pve" -> "https://pve:8006"; "http://pve:8006" blijft http.
 * Hostnaam in kleine letters. ftp://, spaties, pad of query, poort buiten 1..65535 -> "".
 */
export function normalizeHostUrl(raw: string): string {
  const s = raw.trim();
  if (s === "" || /\s/.test(s)) return "";

  let scheme = "https";
  let rest = s;
  const schemeMatch = /^([a-zA-Z][a-zA-Z0-9+.-]*):\/\//.exec(s);
  if (schemeMatch) {
    const sc = schemeMatch[1].toLowerCase();
    if (sc !== "http" && sc !== "https") return "";
    scheme = sc;
    rest = s.slice(schemeMatch[0].length);
  }

  const slash = rest.indexOf("/");
  if (slash !== -1 && rest.slice(slash) !== "/") return "";
  const hostPort = slash === -1 ? rest : rest.slice(0, slash);

  const parts = /^([^:]+)(?::(\d{1,5}))?$/.exec(hostPort);
  if (!parts) return "";

  const host = parts[1].toLowerCase();
  if (!/^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$/.test(host)) return "";

  let port = 8006;
  if (parts[2] !== undefined) {
    port = Number(parts[2]);
    if (port < 1 || port > 65535) return "";
  }

  return `${scheme}://${host}:${port}`;
}

/** Token-ID "<gebruiker>!<tokennaam>"; lege (na trim) waarden vallen terug op "fosyx@pve" en "core". */
export function tokenIdFor(user: string, tokenName: string): string {
  const u = user.trim() === "" ? "fosyx@pve" : user.trim();
  const n = tokenName.trim() === "" ? "core" : tokenName.trim();
  return `${u}!${n}`;
}

/**
 * Bouwt de body voor tokenSetup uit de formulierwaarden. host_url = normalizeHostUrl(hostUrl). Lege (na trim)
 * admin_user/user/role/token_name worden weggelaten (de server vult de standaardwaarden). adminSecret: bevat de tekst
 * "!" en "=" en begint niet met een spatie én heeft de vorm gebruiker@realm!naam=geheim, dan admin_token; anders
 * admin_password (ongewijzigd, niet trimmen). trust_fingerprint alleen als values.trust waar is en fingerprint niet leeg.
 * replace alleen opnemen als waar.
 */
export function buildTokenSetupInput(values: TokenFormValues): TokenSetupInput {
  const out: TokenSetupInput = { host_url: normalizeHostUrl(values.hostUrl) };

  const adminUser = values.adminUser.trim();
  if (adminUser !== "") out.admin_user = adminUser;

  const secret = values.adminSecret;
  const isAdminToken =
    secret.includes("!") &&
    secret.includes("=") &&
    !secret.startsWith(" ") &&
    /^[^@\s]+@[^!\s]+![^=\s]+=.+$/.test(secret);
  if (isAdminToken) out.admin_token = secret;
  else out.admin_password = secret;

  const user = values.user.trim();
  if (user !== "") out.user = user;

  const role = values.role.trim();
  if (role !== "") out.role = role;

  const tokenName = values.tokenName.trim();
  if (tokenName !== "") out.token_name = tokenName;

  const fingerprint = values.fingerprint.trim();
  if (values.trust && fingerprint !== "") out.trust_fingerprint = fingerprint;

  if (values.replace) out.replace = true;

  return out;
}

/** Haalt een SHA-256-vingerafdruk (32 hexparen met dubbele punten, bv. "AB:CD:...") uit tekst; geen treffer: "". */
export function extractFingerprint(text: string | undefined): string {
  const match = /(?<![0-9A-Fa-f:])[0-9A-Fa-f]{2}(?::[0-9A-Fa-f]{2}){31}(?![0-9A-Fa-f:])/.exec(text ?? "");
  return match ? match[0] : "";
}

/**
 * Nederlandse melding bij een mislukte token-setup. Neemt body.error zonder "code: "-voorvoegsel (kleine letters, cijfers
 * en _ ), bv. "aanmelding_mislukt: Aanmelden ..." -> "Aanmelden ...". Zonder body.error: status 403 -> "Je hebt hier geen
 * rechten voor."; 400 -> "Controleer de gemarkeerde velden."; anders "Token aanmaken is mislukt. Probeer het opnieuw."
 * Bevat nooit invoerwaarden.
 */
export function tokenSetupMessage(body: ApiErrorBody | null | undefined, status: number): string {
  const raw = body?.error;
  if (typeof raw === "string") {
    const msg = raw.replace(/^[a-z0-9_]+:\s*/, "").trim();
    if (msg !== "") return msg;
  }
  if (status === 403) return "Je hebt hier geen rechten voor.";
  if (status === 400) return "Controleer de gemarkeerde velden.";
  return "Token aanmaken is mislukt. Probeer het opnieuw.";
}
