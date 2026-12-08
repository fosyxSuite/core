import { renderOperations } from "./operations_view";

type Page = {
  path: string;
  title: string;
  roles?: string[];
  render(el: HTMLElement, params: Record<string, string>): void | Promise<void>;
};

export const pages: Page[] = [
  {
    path: "/operations",
    title: "Operaties",
    roles: ["admin", "user"],
    render(el: HTMLElement): Promise<void> {
      return renderOperations(el);
    },
  },
];
