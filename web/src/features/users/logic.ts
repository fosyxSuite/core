import type { ListQuery, NewUserInput } from "./types";

export const PAGE_SIZE = 25;
export const SEARCH_DELAY_MS = 250;

/**
 * Queryreeks voor GET /api/v1/users, in deze volgorde: limit, offset, role, q. role en q (q eerst getrimd) alleen
 * opnemen als ze niet leeg zijn; waarden met encodeURIComponent. Voorbeeld:
 * { q: " An ", role: "admin", limit: 25, offset: 50 } -> "limit=25&offset=50&role=admin&q=An".
 */
export function buildListQuery(q: ListQuery): string {
  const parts: string[] = [
    `limit=${encodeURIComponent(String(q.limit))}`,
    `offset=${encodeURIComponent(String(q.offset))}`,
  ];
  if (q.role !== "") {
    parts.push(`role=${encodeURIComponent(q.role)}`);
  }
  const term = q.q.trim();
  if (term !== "") {
    parts.push(`q=${encodeURIComponent(term)}`);
  }
  return parts.join("&");
}

/**
 * Paginagegevens uit total, limit en offset: { from, to, hasPrev, hasNext }. from = offset+1 (0 als total 0),
 * to = min(offset+limit, total), hasPrev = offset > 0, hasNext = offset+limit < total.
 */
export function pageInfo(total: number, limit: number, offset: number): { from: number; to: number; hasPrev: boolean; hasNext: boolean } {
  return {
    from: total === 0 ? 0 : offset + 1,
    to: Math.min(offset + limit, total),
    hasPrev: offset > 0,
    hasNext: offset + limit < total,
  };
}

/**
 * Controle van het aanmaakformulier vóór verzenden; geeft per veld een Nederlandse melding (lege map = goed):
 * username getrimd leeg of korter dan 3 -> "Gebruikersnaam is verplicht (minimaal 3 tekens)"; email zonder tekst vóór en
 * na een "@" met een punt in het deel erna -> "Vul een geldig e-mailadres in"; password korter dan 12 -> "Wachtwoord
 * moet minimaal 12 tekens hebben"; role niet "admin" of "user" -> "Kies een rol".
 */
export function validateNewUser(v: NewUserInput): Record<string, string> {
  const errors: Record<string, string> = {};
  if (v.username.trim().length < 3) {
    errors.username = "Gebruikersnaam is verplicht (minimaal 3 tekens)";
  }
  const at = v.email.indexOf("@");
  const emailOk = at > 0 && v.email.slice(at + 1).includes(".");
  if (!emailOk) {
    errors.email = "Vul een geldig e-mailadres in";
  }
  if (v.password.length < 12) {
    errors.password = "Wachtwoord moet minimaal 12 tekens hebben";
  }
  if (v.role !== "admin" && v.role !== "user") {
    errors.role = "Kies een rol";
  }
  return errors;
}

/**
 * Zet een API-foutmelding om naar meldingen per formulierveld. Heeft `fields` (object) inhoud, gebruik die. Anders
 * parse `message`: verwijder een voorvoegsel "validation failed:" (hoofdletterongevoelig), splits op ";" en neem elk
 * stuk "veld: tekst" -> map[veld] = tekst. Sleutels die niet met een formulierveld overeenkomen en stukken zonder
 * veldnaam komen onder "_" (algemene melding; bij meerdere samengevoegd met " "). Voorbeeld:
 * "validation failed: email: must be a valid email address; password: too short" ->
 * { email: "must be a valid email address", password: "too short" }. Lege message en geen fields -> {}.
 */
export function apiFieldErrors(message: string, fields?: Record<string, string>): Record<string, string> {
  if (fields && Object.keys(fields).length > 0) {
    return { ...fields };
  }
  const known = ["username", "email", "password", "role"];
  const out: Record<string, string> = {};
  const general: string[] = [];
  const body = message.replace(/^\s*validation failed:/i, "");
  for (const raw of body.split(";")) {
    const piece = raw.trim();
    if (piece === "") {
      continue;
    }
    const idx = piece.indexOf(":");
    if (idx > 0) {
      const name = piece.slice(0, idx).trim();
      const text = piece.slice(idx + 1).trim();
      if (known.includes(name)) {
        out[name] = text;
        continue;
      }
    }
    general.push(piece);
  }
  if (general.length > 0) {
    out._ = general.join(" ");
  }
  return out;
}

/**
 * Controle van de naam van een API-sleutel: getrimd leeg -> "Naam is verplicht"; langer dan 64 tekens ->
 * "Naam mag maximaal 64 tekens hebben"; goed -> "".
 */
export function validateKeyName(name: string): string {
  if (name.trim() === "") {
    return "Naam is verplicht";
  }
  if (name.length > 64) {
    return "Naam mag maximaal 64 tekens hebben";
  }
  return "";
}

/** Status van een gebruiker voor de tabel. */
export function userStatusLabel(blocked: boolean): string {
  return blocked ? "geblokkeerd" : "actief";
}

/** Status van een API-sleutel voor de tabel. */
export function keyStatusLabel(revoked: boolean): string {
  return revoked ? "ingetrokken" : "actief";
}

/** Rol als leesbare tekst. */
export function roleLabel(role: string): string {
  return role === "admin" ? "Beheerder" : role === "user" ? "Gebruiker" : role;
}
