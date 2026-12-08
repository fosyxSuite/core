import { attachRemoveButtons } from "../moddb/dialog";
import { renderModules } from "./modules_view";

type Page = {
  path: string;
  title: string;
  roles?: string[];
  render(el: HTMLElement, params: Record<string, string>): void | Promise<void>;
};

/** Houdt de knop "Database beheren" op geïnstalleerde kaarten, ook na een herschildering van de pagina. */
function watchCards(el: HTMLElement): void {
  const obs = new MutationObserver(() => {
    if (!document.body.contains(el)) { obs.disconnect(); return; }
    attachRemoveButtons(el);
  });
  obs.observe(el, { childList: true, subtree: true });
  attachRemoveButtons(el);
}

export const pages: Page[] = [
  {
    path: "/modules",
    title: "Modules",
    roles: ["admin"],
    async render(el: HTMLElement): Promise<void> {
      await renderModules(el);
      watchCards(el);
    },
  },
];
