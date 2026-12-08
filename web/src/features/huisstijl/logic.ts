// Pure beslislogica van de Fosyx UI-bibliotheek (geen DOM, geen netwerk).
// Herstel: appMenuState en normalizeSideItems zijn volledig uitgeschreven (waren nog TODO-stubs).

export type AppEntry = { id: string; name: string; href: string };
/** Wat de host-app aanlevert: het gatewayregister, de toegestane app-ids en of het laden mislukte. */
export type AppsInput = { registry: AppEntry[]; allowedIds: string[] | null | undefined; loadFailed?: boolean };
export type AppMenuState = { kind: "apps" | "empty" | "error"; message: string; apps: AppEntry[] };
export type UserActionId = "profile" | "language" | "timezone" | "tenant" | "logout";
export type UserMenuItem = { id: UserActionId; label: string };
export type SideItem = { id: string; label: string; href: string; current?: boolean };

export const MSG_NO_APPS = "Geen beschikbare apps";
export const MSG_APPS_FAILED = "Apps konden niet worden geladen";

const USER_MENU: UserMenuItem[] = [
  { id: "profile", label: "Profiel" },
  { id: "language", label: "Taal" },
  { id: "timezone", label: "Tijdzone" },
  { id: "tenant", label: "Tenant" },
  { id: "logout", label: "Uitloggen" },
];

/** De vaste items van het gebruikersmenu, in de vaste volgorde. */
export function userMenuItems(): UserMenuItem[] {
  return USER_MENU.map((i) => ({ ...i }));
}

/**
 * Geeft de apps uit `registry` waarvan het id in `allowedIds` staat, in de volgorde van het register,
 * zonder dubbelen (eerste wint). Onbekende ids in `allowedIds` worden genegeerd.
 * `allowedIds` null/undefined of leeg geeft een lege lijst. Wijzig de invoer niet.
 */
export function allowedApps(registry: AppEntry[], allowedIds: string[] | null | undefined): AppEntry[] {
  if (!allowedIds || allowedIds.length === 0) {
    return [];
  }
  const allowedSet = new Set(allowedIds);
  const seen = new Set<string>();
  const result: AppEntry[] = [];
  for (const app of registry) {
    if (allowedSet.has(app.id) && !seen.has(app.id)) {
      result.push(app);
      seen.add(app.id);
    }
  }
  return result;
}

/**
 * Bepaalt wat het app-menu toont.
 * - input.loadFailed === true: { kind: "error", message: MSG_APPS_FAILED, apps: [] }, ook als registry en allowedIds gevuld zijn.
 * - anders: apps = allowedApps(...); zijn die er niet (ook bij allowedIds null/undefined): { kind: "empty", message: MSG_NO_APPS, apps: [] }.
 * - anders { kind: "apps", message: "", apps }.
 * Een app die niet in allowedIds staat komt nooit in apps, ook al staat hij in het register.
 */
export function appMenuState(input: AppsInput): AppMenuState {
  if (input.loadFailed === true) {
    return { kind: "error", message: MSG_APPS_FAILED, apps: [] };
  }
  const apps = allowedApps(input.registry, input.allowedIds);
  if (apps.length === 0) {
    return { kind: "empty", message: MSG_NO_APPS, apps: [] };
  }
  return { kind: "apps", message: "", apps };
}

/**
 * Toetsenbordnavigatie in een menu. `key` is KeyboardEvent.key, `current` de index van het gefocuste item
 * (-1 = geen item gefocust), `count` het aantal items. Geeft de nieuwe index.
 * ArrowDown: current+1, na het laatste item terug naar 0. ArrowUp: current-1; bij current <= 0 het laatste item.
 * Home: 0. End: count-1. Andere toets: current ongewijzigd. count 0: altijd -1.
 */
export function nextIndex(key: string, current: number, count: number): number {
  if (count === 0) {
    return -1;
  }
  switch (key) {
    case "ArrowDown":
      if (current < 0) {
        return 0;
      }
      return (current + 1) % count;
    case "ArrowUp":
      if (current <= 0) {
        return count - 1;
      }
      return current - 1;
    case "Home":
      return 0;
    case "End":
      return count - 1;
    default:
      return current;
  }
}

/**
 * Controleert verplichte velden. `required` koppelt veldnaam aan het label, bv. { name: "Naam" }.
 * Een veld ontbreekt of bestaat alleen uit witruimte: errors[veld] = `${label} is verplicht`.
 * Geen fouten geeft een leeg object. Volgorde van `required` blijft behouden.
 */
export function validateRequired(values: Record<string, string>, required: Record<string, string>): Record<string, string> {
  const errors: Record<string, string> = {};
  for (const [field, label] of Object.entries(required)) {
    const val = values[field];
    if (val === undefined || val.trim() === "") {
      errors[field] = `${label} is verplicht`;
    }
  }
  return errors;
}

/**
 * Maakt zijmenu-items schoon: label en id getrimd; items zonder id, label of href vervallen;
 * dubbele ids: eerste wint; volgorde blijft; `current` wordt een echte boolean (alleen true blijft true).
 */
export function normalizeSideItems(items: SideItem[]): SideItem[] {
  const seen = new Set<string>();
  const result: SideItem[] = [];
  for (const item of items) {
    const id = (item.id ?? "").trim();
    const label = (item.label ?? "").trim();
    const href = (item.href ?? "").trim();
    if (id === "" || label === "" || href === "" || seen.has(id)) {
      continue;
    }
    seen.add(id);
    result.push({ id, label, href, current: item.current === true });
  }
  return result;
}

/**
 * Laat alleen veilige links door: begint met "/" (maar niet "//"), met "#", "http://" of "https://".
 * Alles anders (javascript:, data:, lege tekst) geeft "". Getrimd resultaat.
 */
export function safeHref(href: string): string {
  const trimmed = href.trim();
  if (!trimmed) {
    return "";
  }
  if (trimmed.startsWith("/") && !trimmed.startsWith("//")) {
    return trimmed;
  }
  if (trimmed.startsWith("#")) {
    return trimmed;
  }
  const lower = trimmed.toLowerCase();
  if (lower.startsWith("http://") || lower.startsWith("https://")) {
    return trimmed;
  }
  return "";
}

/** Kiest het thema: stored "light" of "dark" wint; anders dark als systemDark, anders light. */
export function themeFor(stored: string | null, systemDark: boolean): "light" | "dark" {
  if (stored === "light") {
    return "light";
  }
  if (stored === "dark") {
    return "dark";
  }
  return systemDark ? "dark" : "light";
}
