import { test, eq, ok } from "../../gen/testing";
import { activeItemId, canAccess, findPage, markCurrent, matchPage, menuForRole, parseHash } from "./app_logic";

test("admin-menu heeft exact deze items in deze volgorde", () => {
  eq(menuForRole("admin").map((i) => i.label), ["Start", "Hosts", "Monitoring", "Databases", "SQL-console", "Modules", "Gebruikers"]);
  eq(menuForRole("admin").map((i) => i.href), ["#/", "#/hosts", "#/monitoring", "#/databases", "#/sql", "#/modules", "#/users"]);
});

test("user ziet alleen Start, zonder Gebruikers", () => {
  eq(menuForRole("user").map((i) => i.label), ["Start"]);
  eq(menuForRole("").map((i) => i.label), ["Start"]);
  eq(menuForRole("Admin").length, 1);
  ok(!menuForRole("user").some((i) => i.id === "users"));
});

test("activeItemId kent Gebruikers", () => {
  eq(activeItemId("/users"), "users");
});

test("parseHash splitst pad en parameters", () => {
  eq(parseHash("#/databases/cluster?id=3"), { path: "/databases/cluster", params: { id: "3" } });
  eq(parseHash("").path, "/");
  eq(parseHash("#hosts").path, "/hosts");
  eq(parseHash("#/hosts/").path, "/hosts");
});

test("activeItemId volgt het eerste padsegment", () => {
  eq(activeItemId("/"), "start");
  eq(activeItemId("/hosts"), "hosts");
  eq(activeItemId("/hosts/4"), "hosts");
  eq(activeItemId("/databases/new"), "databases");
  eq(activeItemId("/databases/cluster"), "databases");
  eq(activeItemId("/sql"), "sqlconsole");
  eq(activeItemId("/modules"), "modules");
  eq(activeItemId("/operations/x"), "");
});

test("canAccess en pagina's zoeken", () => {
  ok(canAccess("user", undefined));
  ok(canAccess("admin", ["admin"]));
  ok(!canAccess("user", ["admin"]));
  ok(!canAccess("", ["admin"]));
  const pages = [{ path: "/hosts" }, { path: "/hosts/:id" }];
  eq(findPage(pages, "/hosts")?.path, "/hosts");
  eq(matchPage(pages, "/hosts/12")?.params, { id: "12" });
  eq(matchPage(pages, "/hosts")?.params, {});
  eq(matchPage(pages, "/nergens"), undefined);
});

test("markCurrent zet alleen het gekozen item", () => {
  const out = markCurrent(menuForRole("admin"), "hosts");
  eq(out.filter((i) => i.current).map((i) => i.id), ["hosts"]);
  eq(markCurrent(menuForRole("admin"), "").some((i) => i.current), false);
});
