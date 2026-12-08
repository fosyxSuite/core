import { apiErrorMessage } from "./logic";

export const SESSION_EXPIRED = "Je sessie is verlopen. Log opnieuw in.";
export const LOGIN_NOTICE_KEY = "fx_login_notice";

/**
 * Melding voor een API-fout op de databasepagina's. 401: SESSION_EXPIRED; 403: "Geen toegang";
 * 404: "Niet gevonden: " + reden; status >= 500: "Er ging iets mis op de server. Probeer het opnieuw.";
 * overige statussen: apiErrorMessage(status, reason).
 */
export function pageErrorMessage(status: number, reason: string): string {
  if (status === 401) return SESSION_EXPIRED;
  if (status === 403) return "Geen toegang";
  if (status === 404) return "Niet gevonden: " + reason;
  if (status >= 500) return "Er ging iets mis op de server. Probeer het opnieuw.";
  return apiErrorMessage(status, reason);
}

export type AuthDeps = { clearToken(): void; setNotice(msg: string): void; goLogin(): void };

/** Reactie op 'auth:required': token wissen, melding SESSION_EXPIRED bewaren en naar #/login. */
export function onAuthRequired(d: AuthDeps): void {
  d.clearToken();
  d.setNotice(SESSION_EXPIRED);
  d.goLogin();
}
