import { renderStart } from "./start_view";
import { renderVoorbeeld } from "./voorbeeld_view";

type Page = {
  path: string;
  title: string;
  roles?: string[];
  render(el: HTMLElement, params: Record<string, string>): void | Promise<void>;
};

export const pages: Page[] = [
  {
    path: "/",
    title: "Start",
    roles: ["admin", "user"],
    render(el: HTMLElement): void {
      renderStart(el);
    },
  },
  {
    path: "/voorbeeld",
    title: "Huisstijl",
    roles: ["admin", "user"],
    render(el: HTMLElement): void {
      renderVoorbeeld(el);
    },
  },
];
