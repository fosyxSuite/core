import type { SideItem } from "./logic";

/** Een route zoals de router hem begrijpt: pad zonder hash en queryparameters. */
export type Route = { path: string; params: Record<string, string> };

/**
 * Zijmenu van de app per rol, in vaste volgorde. Rol "admin" (exact): { id, label, href } voor
 * start "Start" "#/", hosts "Hosts" "#/hosts", monitoring "Monitoring" "#/monitoring", databases "Databases" "#/databases",
 * sqlconsole "SQL-console" "#/sql", modules "Modules" "#/modules", users "Gebruikers" "#/users". Elke andere rol (ook leeg): alleen start.
 * Nooit `current` zetten; elke aanroep geeft nieuwe objecten.
 */
export function menuForRole(role: string): SideItem[] {
  const start: SideItem = { id: "start", label: "Start", href: "#/" };
  if (role !== "admin") {
    return [start];
  }
  return [
    start,
    { id: "hosts", label: "Hosts", href: "#/hosts" },
    { id: "monitoring", label: "Monitoring", href: "#/monitoring" },
    { id: "databases", label: "Databases", href: "#/databases" },
    { id: "sqlconsole", label: "SQL-console", href: "#/sql" },
    { id: "modules", label: "Modules", href: "#/modules" },
    { id: "users", label: "Gebruikers", href: "#/users" },
  ];
}

/**
 * Splitst een location.hash in pad en parameters. "#/databases/cluster?id=3" -> { path: "/databases/cluster", params: { id: "3" } }.
 * "", "#", "#/" en "/" geven pad "/". Een slash aan het eind (behalve bij "/") vervalt. Parameters via URLSearchParams
 * (waarden gedecodeerd). Een hash zonder leidende "/" na "#" ("#hosts") wordt "/hosts".
 */
export function parseHash(hash: string): Route {
  const rest = hash.startsWith("#") ? hash.slice(1) : hash;
  const q = rest.indexOf("?");
  const rawPath = q === -1 ? rest : rest.slice(0, q);
  const query = q === -1 ? "" : rest.slice(q + 1);
  let path = rawPath.startsWith("/") ? rawPath : "/" + rawPath;
  path = path.replace(/\/+$/, "");
  if (path === "") {
    path = "/";
  }
  const params: Record<string, string> = {};
  new URLSearchParams(query).forEach((value, key) => {
    params[key] = value;
  });
  return { path, params };
}

/** Zoekt de pagina met exact dit pad (hoofdlettergevoelig); geen treffer geeft undefined. */
export function findPage<T extends { path: string }>(pages: T[], path: string): T | undefined {
  return pages.find((page) => page.path === path);
}

/**
 * Zoekt een pagina bij een pad. Eerst exact (findPage). Anders het eerste patroon met :param-segmenten,
 * bijvoorbeeld "/hosts/:id" bij "/hosts/12" geeft params { id: "12" }. Geen treffer: undefined.
 * Exacte paden winnen altijd van een patroon.
 */
export function matchPage<T extends { path: string }>(pages: T[], path: string): { page: T; params: Record<string, string> } | undefined {
  const exact = findPage(pages, path);
  if (exact) return { page: exact, params: {} };
  const parts = path.split("/");
  for (const page of pages) {
    if (!page.path.includes(":")) continue;
    const spec = page.path.split("/");
    if (spec.length !== parts.length) continue;
    const params: Record<string, string> = {};
    let okMatch = true;
    for (let i = 0; i < spec.length; i++) {
      const want = spec[i] ?? "";
      const got = parts[i] ?? "";
      if (want.startsWith(":")) params[want.slice(1)] = decodeURIComponent(got);
      else if (want !== got) { okMatch = false; break; }
    }
    if (okMatch) return { page, params };
  }
  return undefined;
}

/** true als roles ontbreekt of leeg is, anders alleen als role (exact) in roles staat. Lege rol met roles gevuld: false. */
export function canAccess(role: string, roles?: string[]): boolean {
  if (roles === undefined || roles.length === 0) {
    return true;
  }
  return roles.includes(role);
}

/**
 * Id van het menu-item dat bij een pad hoort, op het eerste padsegment: "/" -> "start", "/hosts" -> "hosts",
 * "/monitoring" -> "monitoring", "/databases" en "/databases/new" -> "databases", "/sql" -> "sqlconsole",
 * "/modules" -> "modules", "/users" -> "users". Alle andere paden (bv. "/operations/x"): "".
 */
export function activeItemId(path: string): string {
  const first = path.replace(/^\/+/, "").split("/")[0];
  switch (first) {
    case "":
      return "start";
    case "hosts":
      return "hosts";
    case "monitoring":
      return "monitoring";
    case "databases":
      return "databases";
    case "sql":
      return "sqlconsole";
    case "modules":
      return "modules";
    case "users":
      return "users";
    default:
      return "";
  }
}

/** Kopie van items waarin alleen het item met dit id `current: true` heeft (de rest zonder current). Id "" of onbekend: geen enkel item is current. */
export function markCurrent(items: SideItem[], id: string): SideItem[] {
  return items.map((item) => {
    const copy: SideItem = { id: item.id, label: item.label, href: item.href };
    if (id !== "" && item.id === id) {
      copy.current = true;
    }
    return copy;
  });
}
