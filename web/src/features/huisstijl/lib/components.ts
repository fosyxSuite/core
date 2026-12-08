import "./components.css";
import { el, uid } from "./dom";
import { appIconSvg, logoSvg, svgNode } from "./icons";
import { FxMenu, type MenuEntry, type MenuNote } from "./menu";
import {
  appMenuState, normalizeSideItems, safeHref, userMenuItems, MSG_NO_APPS,
  type AppMenuState, type AppsInput, type SideItem, type UserActionId,
} from "../logic";

export type UserActions = Partial<Record<UserActionId, () => void>>;
export type HeaderConfig = {
  apps: AppsInput;
  userName: string;
  userActions: UserActions;
  appName?: string;
  homeHref?: string;
};
export type TableColumn = { key: string; label: string };
export type NoticeKind = "info" | "success" | "warning" | "error";

/** Knop "Apps": toont alleen de toegestane apps, of een lege toestand / foutmelding zonder links. */
export class FxAppMenu extends FxMenu {
  private _state: AppMenuState | null = null;
  set state(s: AppMenuState) { this._state = s; this.render(); }
  protected triggerContent(): (Node | string)[] { return ["Apps"]; }
  protected entries(): MenuEntry[] {
    return (this._state?.apps ?? []).map((a) => ({ id: a.id, label: a.name, href: a.href, icon: true }));
  }
  protected note(): MenuNote | null {
    const s = this._state;
    if (!s) return { kind: "empty", text: MSG_NO_APPS };
    return s.kind === "apps" ? null : { kind: s.kind, text: s.message };
  }
  protected choose(): void { /* apps zijn links */ }
}

/** Gebruikersmenu: Profiel, Taal, Tijdzone, Tenant, Uitloggen; roept de actie van de host aan. */
export class FxUserMenu extends FxMenu {
  private _name = "";
  private _actions: UserActions = {};
  set userName(v: string) { this._name = v; this.render(); }
  set actions(v: UserActions) { this._actions = v; }
  protected triggerContent(): (Node | string)[] {
    const initial = (this._name.trim()[0] ?? "?").toUpperCase();
    return [el("span", { class: "fx-avatar", "aria-hidden": "true" }, initial), el("span", { class: "fx-user-name" }, this._name)];
  }
  protected entries(): MenuEntry[] { return userMenuItems().map((i) => ({ id: i.id, label: i.label })); }
  protected note(): MenuNote | null { return null; }
  protected choose(entry: MenuEntry): void {
    const id = entry.id as UserActionId;
    this._actions[id]?.();
    this.dispatchEvent(new CustomEvent("fx-user-action", { bubbles: true, detail: { id } }));
  }
}

/** Kopbalk met logo, appnaam, app-menu en gebruikersmenu. */
export class FxHeader extends HTMLElement {
  private appMenu?: FxAppMenu;
  set config(c: HeaderConfig) {
    const logo = el("a", { class: "fx-logo-link", href: safeHref(c.homeHref ?? "/") || "/", "aria-label": "Fosyx, naar de startpagina" });
    logo.append(svgNode(logoSvg()));
    this.appMenu = document.createElement("fx-app-menu");
    this.appMenu.state = appMenuState(c.apps);
    const user = document.createElement("fx-user-menu");
    user.userName = c.userName;
    user.actions = c.userActions;
    const nav = el("nav", { class: "fx-header-nav", "aria-label": "Hoofdmenu" }, this.appMenu, user);
    const bar = el("header", { class: "fx-header" }, logo);
    if (c.appName) bar.append(el("span", { class: "fx-header-app" }, c.appName));
    bar.append(el("span", { class: "fx-header-spacer" }), nav);
    this.replaceChildren(bar);
  }
  /** Werkt het app-menu bij, bv. na het (niet) kunnen laden van de apprechten. */
  updateApps(input: AppsInput): void {
    if (this.appMenu) this.appMenu.state = appMenuState(input);
  }
}

/** Zijmenu met items die de host-app aanlevert. */
export class FxSidebar extends HTMLElement {
  private _items: SideItem[] = [];
  private _label = "Menu";
  set items(v: SideItem[]) { this._items = normalizeSideItems(v); this.paint(); }
  set label(v: string) { this._label = v; this.paint(); }
  connectedCallback(): void { this.paint(); }
  private paint(): void {
    if (!this.isConnected) return;
    const nav = el("nav", { class: "fx-sidebar", "aria-label": "Zijmenu" }, el("p", { class: "fx-side-title" }, this._label));
    if (this._items.length === 0) {
      const empty = document.createElement("fx-empty");
      empty.setAttribute("heading", "Geen menu-items");
      nav.append(empty);
    } else {
      const ul = el("ul", { class: "fx-side-list" });
      for (const it of this._items) {
        const a = el("a", { class: "fx-side-link", href: safeHref(it.href) || "#", "aria-current": it.current ? "page" : undefined }, it.label);
        ul.append(el("li", {}, a));
      }
      nav.append(ul);
    }
    this.replaceChildren(nav);
  }
}

/** Knop met varianten primary, secondary, danger; attribuut busy toont bezig-status. */
export class FxButton extends HTMLElement {
  static observedAttributes = ["busy", "disabled"];
  private btn?: HTMLButtonElement;
  connectedCallback(): void {
    if (this.btn) return;
    const label = this.getAttribute("label") ?? this.textContent ?? "";
    const variant = this.getAttribute("variant") ?? "secondary";
    this.btn = el("button", { class: `fx-btn fx-btn-${variant}`, type: this.getAttribute("type") ?? "button" }, label);
    this.replaceChildren(this.btn);
    this.sync();
  }
  attributeChangedCallback(): void { this.sync(); }
  private sync(): void {
    if (!this.btn) return;
    const busy = this.hasAttribute("busy");
    this.btn.disabled = this.hasAttribute("disabled") || busy;
    this.btn.setAttribute("aria-busy", String(busy));
  }
}

/** Formulierveld met label, hint en veldfout (aria-invalid + aria-describedby). */
export class FxField extends HTMLElement {
  private input?: HTMLInputElement;
  private err?: HTMLElement;
  connectedCallback(): void {
    if (this.input) return;
    const id = uid("fx-field");
    const required = this.hasAttribute("required");
    const label = this.getAttribute("label") ?? "";
    this.input = el("input", {
      class: "fx-input", id, name: this.getAttribute("name") ?? "", type: this.getAttribute("type") ?? "text",
      "aria-required": required ? "true" : undefined, "aria-describedby": `${id}-msg`, autocomplete: this.getAttribute("autocomplete") ?? "off",
    });
    this.err = el("p", { class: "fx-field-error", id: `${id}-msg`, role: "alert" });
    this.err.hidden = true;
    const hint = this.getAttribute("hint");
    this.replaceChildren(
      el("label", { class: "fx-label", for: id }, label, required ? el("span", { class: "fx-required" }, " (verplicht)") : ""),
      this.input,
      ...(hint ? [el("p", { class: "fx-hint" }, hint)] : []),
      this.err,
    );
  }
  get name(): string { return this.getAttribute("name") ?? ""; }
  get value(): string { return this.input?.value ?? ""; }
  set error(msg: string) {
    if (!this.input || !this.err) return;
    this.err.textContent = msg;
    this.err.hidden = msg === "";
    this.input.setAttribute("aria-invalid", msg === "" ? "false" : "true");
  }
  focusInput(): void { this.input?.focus(); }
}

/** Tabel; zonder rijen verschijnt een lege toestand. */
export class FxTable extends HTMLElement {
  private _cols: TableColumn[] = [];
  private _rows: Record<string, string>[] = [];
  set columns(v: TableColumn[]) { this._cols = v; this.paint(); }
  set rows(v: Record<string, string>[]) { this._rows = v; this.paint(); }
  connectedCallback(): void { this.paint(); }
  private paint(): void {
    if (!this.isConnected) return;
    const caption = this.getAttribute("caption") ?? "";
    if (this._rows.length === 0) {
      const empty = document.createElement("fx-empty");
      empty.setAttribute("heading", this.getAttribute("empty-heading") ?? "Geen gegevens");
      empty.setAttribute("text", this.getAttribute("empty-text") ?? "");
      this.replaceChildren(el("p", { class: "fx-table-caption" }, caption), empty);
      return;
    }
    const head = el("tr", {}, ...this._cols.map((c) => el("th", { scope: "col" }, c.label)));
    const body = this._rows.map((r) => el("tr", {}, ...this._cols.map((c) => el("td", {}, r[c.key] ?? ""))));
    const table = el("table", { class: "fx-table" }, el("caption", { class: "fx-table-caption" }, caption), el("thead", {}, head), el("tbody", {}, ...body));
    this.replaceChildren(el("div", { class: "fx-table-wrap", tabindex: "0", role: "region", "aria-label": caption || "Tabel" }, table));
  }
}

/** Melding (info, success, warning, error). */
export class FxNotice extends HTMLElement {
  connectedCallback(): void {
    if (this.firstElementChild) return;
    this.show((this.getAttribute("kind") as NoticeKind) ?? "info", this.getAttribute("message") ?? this.textContent ?? "");
  }
  show(kind: NoticeKind, message: string): void {
    this.setAttribute("role", kind === "error" ? "alert" : "status");
    const box = el("div", { class: `fx-notice fx-notice-${kind}` }, el("p", {}, message));
    this.replaceChildren(box);
  }
}

/** Lege toestand met kop en uitleg. */
export class FxEmpty extends HTMLElement {
  static observedAttributes = ["heading", "text"];
  connectedCallback(): void { this.paint(); }
  attributeChangedCallback(): void { this.paint(); }
  private paint(): void {
    if (!this.isConnected) return;
    const text = this.getAttribute("text");
    this.replaceChildren(el("div", { class: "fx-empty" },
      el("p", { class: "fx-empty-heading" }, this.getAttribute("heading") ?? ""),
      ...(text ? [el("p", { class: "fx-empty-text" }, text)] : [])));
  }
}

declare global {
  interface HTMLElementTagNameMap {
    "fx-app-menu": FxAppMenu; "fx-user-menu": FxUserMenu; "fx-header": FxHeader; "fx-sidebar": FxSidebar;
    "fx-button": FxButton; "fx-field": FxField; "fx-table": FxTable; "fx-notice": FxNotice; "fx-empty": FxEmpty;
  }
}

/** Registreert alle componenten (veilig om vaker aan te roepen). */
export function defineHuisstijl(): void {
  const all: [string, CustomElementConstructor][] = [
    ["fx-app-menu", FxAppMenu], ["fx-user-menu", FxUserMenu], ["fx-header", FxHeader], ["fx-sidebar", FxSidebar],
    ["fx-button", FxButton], ["fx-field", FxField], ["fx-table", FxTable], ["fx-notice", FxNotice], ["fx-empty", FxEmpty],
  ];
  for (const [name, ctor] of all) if (!customElements.get(name)) customElements.define(name, ctor);
}

export { appIconSvg };
