import { test, eq, ok } from "../../gen/testing";
import {
  allowedApps, appMenuState, nextIndex, normalizeSideItems, safeHref, themeFor, userMenuItems, validateRequired,
  MSG_APPS_FAILED, MSG_NO_APPS, type AppEntry,
} from "./logic";

const A: AppEntry = { id: "a", name: "App A", href: "/a/" };
const B: AppEntry = { id: "b", name: "App B", href: "/b/" };

test("app-menu biedt alleen app A aan als app B geen rechten heeft", () => {
  const s = appMenuState({ registry: [A, B], allowedIds: ["a"] });
  eq(s.kind, "apps");
  eq(s.apps.map((x) => x.id), ["a"]);
});

test("allowedApps houdt registervolgorde, negeert onbekende ids en dubbelen", () => {
  eq(allowedApps([A, B, A], ["b", "a", "zzz"]).map((x) => x.id), ["a", "b"]);
});

test("zonder toegestane apps: Geen beschikbare apps en geen links", () => {
  for (const allowed of [[], null, undefined]) {
    const s = appMenuState({ registry: [A, B], allowedIds: allowed });
    eq(s.kind, "empty");
    eq(s.message, MSG_NO_APPS);
    eq(s.apps.length, 0);
  }
});

test("laadfout toont Apps konden niet worden geladen, ook met eerder toegestane apps", () => {
  const s = appMenuState({ registry: [A, B], allowedIds: ["a", "b"], loadFailed: true });
  eq(s.kind, "error");
  eq(s.message, MSG_APPS_FAILED);
  eq(s.apps.length, 0);
});

test("gebruikersmenu heeft vaste volgorde en namen", () => {
  eq(userMenuItems().map((i) => i.label), ["Profiel", "Taal", "Tijdzone", "Tenant", "Uitloggen"]);
  eq(userMenuItems().map((i) => i.id), ["profile", "language", "timezone", "tenant", "logout"]);
});

test("toetsenbord: pijlen lopen rond, Home en End springen", () => {
  eq(nextIndex("ArrowDown", -1, 3), 0);
  eq(nextIndex("ArrowDown", 2, 3), 0);
  eq(nextIndex("ArrowUp", 0, 3), 2);
  eq(nextIndex("ArrowUp", -1, 3), 2);
  eq(nextIndex("ArrowUp", 2, 3), 1);
  eq(nextIndex("Home", 2, 3), 0);
  eq(nextIndex("End", 0, 3), 2);
  eq(nextIndex("x", 1, 3), 1);
  eq(nextIndex("ArrowDown", 0, 0), -1);
});

test("leeg verplicht veld geeft een veldfout, ingevuld veld niet", () => {
  const req = { name: "Naam", email: "E-mailadres" };
  eq(validateRequired({ name: "  ", email: "a@b.nl" }, req), { name: "Naam is verplicht" });
  eq(validateRequired({}, req), { name: "Naam is verplicht", email: "E-mailadres is verplicht" });
  eq(validateRequired({ name: "Jan", email: "a@b.nl" }, req), {});
});

test("zijmenu-items worden opgeschoond, volgorde blijft", () => {
  const out = normalizeSideItems([
    { id: " users ", label: " Gebruikers ", href: "/users", current: true },
    { id: "users", label: "Dubbel", href: "/x" },
    { id: "t", label: "", href: "/t" },
    { id: "audit", label: "Auditlog", href: "/audit" },
  ]);
  eq(out.map((i) => i.id), ["users", "audit"]);
  eq(out[0]?.label, "Gebruikers");
  eq(out[0]?.current, true);
  ok(out[1]?.current === false || out[1]?.current === undefined);
});

test("alleen veilige links", () => {
  eq(safeHref("/users"), "/users");
  eq(safeHref("#/voorbeeld"), "#/voorbeeld");
  eq(safeHref("https://fosyx.com"), "https://fosyx.com");
  eq(safeHref("//evil.example"), "");
  eq(safeHref("javascript:alert(1)"), "");
  eq(safeHref(""), "");
});

test("thema: opgeslagen keuze wint van systeemvoorkeur", () => {
  eq(themeFor("light", true), "light");
  eq(themeFor("dark", false), "dark");
  eq(themeFor(null, true), "dark");
  eq(themeFor("rommel", false), "light");
});
