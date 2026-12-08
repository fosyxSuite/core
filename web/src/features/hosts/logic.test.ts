import { test, eq } from "../../gen/testing";
import { formatBytes, splitApiError, statusLabel, usagePercent } from "./logic";

test("formatBytes toont eenheden met komma", () => {
  eq(formatBytes(0), "0 B");
  eq(formatBytes(1023), "1023 B");
  eq(formatBytes(1536), "1,5 KB");
  eq(formatBytes(16 * 1024 ** 3), "16 GB");
  eq(formatBytes(1.25 * 1024 ** 4), "1,3 TB");
});

test("formatBytes vangt ongeldige waarden af", () => {
  eq(formatBytes(-5), "0 B");
  eq(formatBytes(Number.NaN), "0 B");
  eq(formatBytes(Number.POSITIVE_INFINITY), "0 B");
});

test("usagePercent rondt af en begrenst", () => {
  eq(usagePercent(1, 4), 25);
  eq(usagePercent(1, 3), 33);
  eq(usagePercent(5, 4), 100);
  eq(usagePercent(-1, 4), 0);
  eq(usagePercent(1, 0), 0);
});

test("statusLabel", () => {
  eq(statusLabel("online"), "Online");
  eq(statusLabel("offline"), "Offline");
  eq(statusLabel("raar"), "Onbekend");
});

test("splitApiError: velden bij het veld", () => {
  const e = splitApiError({ error: "x", code: "validatie_mislukt", fields: { naam: "is verplicht" } });
  eq(e.fields, { naam: "is verplicht" });
  eq(e.top, "Controleer de gemarkeerde velden.");
});

test("splitApiError: ongeldig token hoort bij het tokenveld", () => {
  const e = splitApiError({ error: "Het API-token is ongeldig.", code: "token_ongeldig" });
  eq(e.fields, { token_secret: "Het API-token is ongeldig." });
  eq(e.top, "");
});

test("splitApiError: onbereikbaar hoort bij het adres", () => {
  const e = splitApiError({ error: "Niet bereikbaar.", code: "host_onbereikbaar" });
  eq(e.fields, { adres: "Niet bereikbaar." });
});

test("splitApiError: overige fouten staan bovenaan", () => {
  eq(splitApiError({ error: "Er is al een host.", code: "max_een_host" }), { top: "Er is al een host.", fields: {} });
  eq(splitApiError(null).top, "Er ging iets mis. Probeer het opnieuw.");
});
