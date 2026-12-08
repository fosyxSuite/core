import { themeFor } from "../logic";

const STYLESHEETS = ["/assets/fosyx-fonts.css", "/assets/fosyx-tokens.css"];
const THEME_KEY = "fosyx-theme";

/** Laadt de gedeelde token- en lettertype-CSS (van dezelfde origin) en zet het thema. */
export function loadHuisstijl(): void {
  for (const href of STYLESHEETS) {
    if (document.querySelector(`link[rel="stylesheet"][href="${href}"]`)) continue;
    const link = document.createElement("link");
    link.rel = "stylesheet";
    link.href = href;
    document.head.append(link);
  }
  if (!document.documentElement.dataset.fosyxTheme) {
    let stored: string | null = null;
    try { stored = localStorage.getItem(THEME_KEY); } catch { /* opslag niet beschikbaar */ }
    const dark = typeof matchMedia === "function" && matchMedia("(prefers-color-scheme: dark)").matches;
    document.documentElement.dataset.fosyxTheme = themeFor(stored, dark);
  }
}

export function currentTheme(): "light" | "dark" {
  return document.documentElement.dataset.fosyxTheme === "dark" ? "dark" : "light";
}

export function setTheme(theme: "light" | "dark"): void {
  document.documentElement.dataset.fosyxTheme = theme;
  try { localStorage.setItem(THEME_KEY, theme); } catch { /* opslag niet beschikbaar */ }
}
