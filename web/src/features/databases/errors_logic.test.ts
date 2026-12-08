import { test, eq } from "../../gen/testing";
import { onAuthRequired, pageErrorMessage, SESSION_EXPIRED } from "./errors_logic";

test("401 geeft de sessiemelding", () => {
  eq(pageErrorMessage(401, "x"), "Je sessie is verlopen. Log opnieuw in.");
});

test("403 geeft Geen toegang", () => {
  eq(pageErrorMessage(403, "forbidden"), "Geen toegang");
});

test("404 noemt de reden", () => {
  eq(pageErrorMessage(404, "cluster weg"), "Niet gevonden: cluster weg");
});

test("500 en 502 geven een algemene serverfout met Probeer het opnieuw", () => {
  eq(pageErrorMessage(500, "boom"), "Er ging iets mis op de server. Probeer het opnieuw.");
  eq(pageErrorMessage(502, ""), "Er ging iets mis op de server. Probeer het opnieuw.");
});

test("overige fout valt terug op de reden", () => {
  eq(pageErrorMessage(409, "invalid status transition"), "invalid status transition");
});

test("auth:required wist token, bewaart melding en gaat naar login", () => {
  const calls: string[] = [];
  onAuthRequired({
    clearToken: () => calls.push("clear"),
    setNotice: (m) => calls.push("notice:" + m),
    goLogin: () => calls.push("login"),
  });
  eq(calls, ["clear", "notice:" + SESSION_EXPIRED, "login"]);
});
