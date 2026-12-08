import { renderDetail } from "./detail_view";
import { renderOverview } from "./overview_view";
import { renderWizard } from "./wizard_view";

type Page = {
  path: string;
  title: string;
  roles?: string[];
  render(el: HTMLElement, params: Record<string, string>): void | Promise<void>;
};

export const pages: Page[] = [
  { path: "/databases", title: "Databases", roles: ["admin"], render: (el) => renderOverview(el) },
  { path: "/databases/new", title: "Nieuw cluster", roles: ["admin"], render: (el) => renderWizard(el) },
  { path: "/databases/cluster", title: "Cluster", roles: ["admin"], render: (el) => renderDetail(el) },
];
