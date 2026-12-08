// Publieke ingang van @fosyx/ui. Importeer alleen hieruit.
export const UI_VERSION = "1.0.0";

export * from "./lib/index";

const STYLES = ["/assets/fosyx-tokens.css", "/assets/fosyx-fonts.css", "/assets/fosyx-components.css"];

/** Laadt de gedeelde token-, lettertype- en component-CSS (zelfde origin) één keer. */
export function ensureStyles(): void {
  for (const href of STYLES) {
    if (document.head.querySelector(`link[href="${href}"]`)) continue;
    const link = document.createElement("link");
    link.rel = "stylesheet";
    link.href = href;
    document.head.append(link);
  }
}
