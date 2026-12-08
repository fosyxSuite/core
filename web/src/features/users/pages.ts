import { renderUsers } from "./users_view";

type Page = {
  path: string;
  title: string;
  roles?: string[];
  render(el: HTMLElement, params: Record<string, string>): void | Promise<void>;
};

export const pages: Page[] = [
  {
    path: "/users",
    title: "Gebruikers",
    roles: ["admin"],
    render(el: HTMLElement): Promise<void> {
      return renderUsers(el);
    },
  },
];
