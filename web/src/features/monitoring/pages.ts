import { renderMonitoring } from "./monitoring_view";
import { attachDbPanel } from "./db_view";

type Page = {
  path: string;
  title: string;
  roles?: string[];
  render(el: HTMLElement, params: Record<string, string>): void | Promise<void>;
};

export const pages: Page[] = [
  {
    path: "/monitoring",
    title: "Monitoring",
    roles: ["admin"],
    async render(el: HTMLElement): Promise<void> {
      await renderMonitoring(el);
      attachDbPanel(el);
    },
  },
];
