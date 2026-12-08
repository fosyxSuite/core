import { renderHostDetail } from "./host_detail_view";
import { renderHostMonitor } from "./host_monitor_view";
import { renderHosts } from "./hosts_view";
import { attachSetupHelp } from "./setup_view";

type Page = {
  path: string;
  title: string;
  roles?: string[];
  render(el: HTMLElement, params: Record<string, string>): void | Promise<void>;
};

export const pages: Page[] = [
  {
    path: "/hosts",
    title: "Hosts",
    roles: ["admin"],
    async render(el: HTMLElement): Promise<void> {
      await renderHosts(el);
      attachSetupHelp(el);
    },
  },
  {
    path: "/hosts/:id",
    title: "Host",
    roles: ["admin"],
    async render(el: HTMLElement, params: Record<string, string>): Promise<void> {
      await renderHostDetail(el, params.id ?? "");
    },
  },
  {
    path: "/host-monitoring",
    title: "Hostmonitoring",
    roles: ["admin"],
    async render(el: HTMLElement): Promise<void> {
      await renderHostMonitor(el);
      attachSetupHelp(el);
    },
  },
];
