import { el } from "./dom";
import { uid } from "./dom";
import { appIconSvg, caretSvg, svgNode } from "./icons";
import { nextIndex, safeHref } from "../logic";

export type MenuEntry = { id: string; label: string; href?: string; icon?: boolean };
export type MenuNote = { kind: "empty" | "error"; text: string };

/**
 * Basis van app-menu en gebruikersmenu: een knop die een paneel opent.
 * Escape sluit en zet de focus terug op de knop; pijltjes/Home/End bewegen door de items.
 */
export abstract class FxMenu extends HTMLElement {
  protected button!: HTMLButtonElement;
  protected panel!: HTMLElement;

  protected abstract triggerContent(): (Node | string)[];
  protected abstract entries(): MenuEntry[];
  protected abstract note(): MenuNote | null;
  protected abstract choose(entry: MenuEntry): void;

  private onDocClick = (ev: MouseEvent): void => {
    if (!this.contains(ev.target as Node)) this.close(false);
  };
  private onFocusOut = (ev: FocusEvent): void => {
    const to = ev.relatedTarget as Node | null;
    if (to && !this.contains(to)) this.close(false);
  };
  private onKey = (ev: KeyboardEvent): void => this.handleKey(ev);

  connectedCallback(): void {
    this.render();
    document.addEventListener("click", this.onDocClick);
    this.addEventListener("keydown", this.onKey);
    this.addEventListener("focusout", this.onFocusOut);
  }

  disconnectedCallback(): void {
    document.removeEventListener("click", this.onDocClick);
    this.removeEventListener("keydown", this.onKey);
    this.removeEventListener("focusout", this.onFocusOut);
  }

  protected isOpen(): boolean {
    return this.panel !== undefined && !this.panel.hidden;
  }

  protected render(): void {
    if (!this.isConnected) return;
    const wasOpen = this.isOpen();
    const id = this.panel?.id || uid("fx-menu");
    this.button = el("button", { class: "fx-menu-trigger", type: "button", "aria-expanded": String(wasOpen), "aria-controls": id },
      ...this.triggerContent(), svgNode(caretSvg()));
    this.panel = el("div", { class: "fx-menu-panel", id });
    this.panel.hidden = !wasOpen;
    this.fillPanel();
    this.button.addEventListener("click", () => (this.isOpen() ? this.close(true) : this.open(false)));
    this.replaceChildren(this.button, this.panel);
  }

  private fillPanel(): void {
    const note = this.note();
    if (note) {
      this.panel.append(el("p", { class: `fx-menu-note fx-menu-note-${note.kind}`, role: note.kind === "error" ? "alert" : "status" }, note.text));
      return;
    }
    const list = el("ul", { class: "fx-menu-list" });
    for (const entry of this.entries()) {
      const item = this.itemFor(entry);
      if (item) list.append(el("li", {}, item));
    }
    this.panel.append(list);
  }

  private itemFor(entry: MenuEntry): HTMLElement | null {
    const content: (Node | string)[] = [];
    if (entry.icon) content.push(svgNode(appIconSvg()));
    content.push(el("span", {}, entry.label));
    if (entry.href !== undefined) {
      const href = safeHref(entry.href);
      if (href === "") return null;
      const link = el("a", { class: "fx-menu-item", href }, ...content);
      link.addEventListener("click", () => this.close(false));
      return link;
    }
    const btn = el("button", { class: "fx-menu-item", type: "button" }, ...content);
    btn.addEventListener("click", () => {
      this.close(true);
      this.choose(entry);
    });
    return btn;
  }

  protected open(focusFirst: boolean): void {
    this.panel.hidden = false;
    this.button.setAttribute("aria-expanded", "true");
    if (focusFirst) this.items()[0]?.focus();
  }

  protected close(restoreFocus: boolean): void {
    if (!this.isOpen()) return;
    this.panel.hidden = true;
    this.button.setAttribute("aria-expanded", "false");
    if (restoreFocus) this.button.focus();
  }

  private items(): HTMLElement[] {
    return Array.from(this.panel.querySelectorAll<HTMLElement>(".fx-menu-item"));
  }

  private handleKey(ev: KeyboardEvent): void {
    if (!this.isOpen()) {
      if (ev.key === "ArrowDown" && ev.target === this.button) {
        ev.preventDefault();
        this.open(true);
      }
      return;
    }
    if (ev.key === "Escape") {
      ev.preventDefault();
      this.close(true);
      return;
    }
    const items = this.items();
    const current = items.indexOf(document.activeElement as HTMLElement);
    const next = nextIndex(ev.key, current, items.length);
    if (next !== current && next >= 0) {
      ev.preventDefault();
      items[next]?.focus();
    }
  }
}
