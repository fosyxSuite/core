type Page = {
  path: string;
  title: string;
  roles?: string[];
  render(el: HTMLElement, params: Record<string, string>): void | Promise<void>;
};

/** De dialoog is geen eigen scherm; hij wordt door de modulepagina aan de kaarten gehangen. */
export const pages: Page[] = [];
