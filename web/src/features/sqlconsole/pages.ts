import { renderConsole } from "./console_view";

type Page = {
  path: string;
  title: string;
  roles?: string[];
  render(el: HTMLElement, params: Record<string, string>): void | Promise<void>;
};

export const pages: Page[] = [
  {
    path: "/sql",
    title: "SQL-console",
    roles: ["admin"],
    render(el: HTMLElement): void {
      renderConsole(el);
    },
  },
];
