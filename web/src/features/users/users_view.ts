import "./users.css";
import { mountShell, shellConfig } from "../huisstijl/shell";
import { UsersApiError, usersApi } from "./client";
import {
  PAGE_SIZE, SEARCH_DELAY_MS, apiFieldErrors, buildListQuery, keyStatusLabel, pageInfo, roleLabel, userStatusLabel,
  validateKeyName, validateNewUser,
} from "./logic";
import type { KeyCreated, KeyRow, UserRow } from "./types";

function node<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function btn(label: string, cls: string, onClick: () => void, testid = ""): HTMLButtonElement {
  const b = node("button", `us-btn ${cls}`.trim(), label);
  b.type = "button";
  if (testid) b.dataset.testid = testid;
  b.addEventListener("click", onClick);
  return b;
}

function errMsg(e: unknown): string {
  if (e instanceof UsersApiError) return e.status === 403 ? "Je hebt hier geen toegang toe." : e.message;
  return "Er ging iets mis. Probeer het opnieuw.";
}

function formatDate(iso: string): string {
  const d = new Date(iso);
  return Number.isNaN(d.getTime()) ? "" : d.toLocaleDateString("nl-NL", { day: "numeric", month: "short", year: "numeric" });
}

/** Veld met label, invoer en foutregel; geeft het element en een functie om de fout te zetten. */
function field(label: string, name: string, input: HTMLElement): { el: HTMLElement; setError: (m: string) => void } {
  const wrap = node("label", "us-field");
  wrap.append(node("span", "", label), input);
  const err = node("p", "us-err");
  err.dataset.testid = `error-${name}`;
  err.setAttribute("role", "alert");
  wrap.append(err);
  return {
    el: wrap,
    setError: (m) => {
      err.textContent = m;
      if (m) input.setAttribute("aria-invalid", "true"); else input.removeAttribute("aria-invalid");
    },
  };
}

function textInput(name: string, type = "text", autocomplete: AutoFill = "off"): HTMLInputElement {
  const i = node("input");
  i.type = type;
  i.name = name;
  i.autocomplete = autocomplete;
  return i;
}

function roleSelect(name: string, withEmpty: boolean): HTMLSelectElement {
  const s = node("select");
  s.name = name;
  if (withEmpty) s.append(new Option("Alle rollen", ""));
  else s.append(new Option("Kies een rol", ""));
  s.append(new Option("Beheerder (admin)", "admin"), new Option("Gebruiker (user)", "user"));
  return s;
}

/** Bevestigingsdialoog; geeft true bij bevestigen. */
function confirmDialog(title: string, text: string, okLabel: string): Promise<boolean> {
  return new Promise((resolve) => {
    const dlg = node("dialog", "us-dialog");
    dlg.dataset.testid = "confirm-dialog";
    dlg.append(node("h2", "", title), node("p", "", text));
    const row = node("div", "us-actions");
    const done = (v: boolean): void => { dlg.close(); dlg.remove(); resolve(v); };
    row.append(btn("Annuleren", "", () => done(false), "confirm-cancel"), btn(okLabel, "danger", () => done(true), "confirm-ok"));
    dlg.append(row);
    dlg.addEventListener("cancel", () => { dlg.remove(); resolve(false); });
    document.body.append(dlg);
    dlg.showModal();
  });
}

/** Het scherm Gebruikers (alleen admin): lijst, zoeken, rolfilter, formulier, blokkeren, verwijderen en API-sleutels. */
export async function renderUsers(target: HTMLElement): Promise<void> {
  const cfg = shellConfig();
  if (!cfg) return;
  const shell = mountShell(target, cfg);
  const page = node("div", "us-page");
  shell.content.replaceChildren(page);

  const state = { q: "", role: "", offset: 0 };
  const notice = node("div", "us-notice");
  notice.hidden = true;
  notice.setAttribute("role", "status");
  const say = (kind: "error" | "success", text: string): void => {
    notice.className = `us-notice ${kind}`;
    notice.textContent = text;
    notice.hidden = false;
  };
  const clearNotice = (): void => { notice.hidden = true; };

  const search = textInput("q", "search");
  search.placeholder = "Gebruikersnaam of e-mail";
  search.dataset.testid = "search";
  const roleFilter = roleSelect("role", true);
  roleFilter.dataset.testid = "role-filter";
  const bar = node("div", "us-bar");
  const sWrap = field("Zoeken", "q", search);
  sWrap.el.classList.add("us-grow");
  const rWrap = field("Rol", "role", roleFilter);
  bar.append(sWrap.el, rWrap.el, btn("Gebruiker toevoegen", "primary", () => toggleForm(), "add-user"));

  const formHost = node("section", "us-card");
  formHost.hidden = true;
  const listHost = node("section", "us-card");
  const keysHost = node("section", "us-card");
  keysHost.hidden = true;

  const head = node("div", "stack");
  head.append(node("h1", "", "Gebruikers"), node("p", "us-lead", "Beheer wie er bij Fosyx Core kan inloggen, met welke rol en welke API-sleutels."));
  page.append(head, notice, bar, formHost, listHost, keysHost);

  async function load(): Promise<void> {
    try {
      const data = await usersApi.list(buildListQuery({ q: state.q, role: state.role, limit: PAGE_SIZE, offset: state.offset }));
      paintList(data.items, data.total);
    } catch (e) {
      say("error", errMsg(e));
    }
  }

  function paintList(items: UserRow[], total: number): void {
    const info = pageInfo(total, PAGE_SIZE, state.offset);
    if (items.length === 0) {
      const empty = node("p", "us-empty", state.q || state.role ? "Geen gebruikers gevonden" : "Nog geen gebruikers");
      empty.dataset.testid = "empty";
      listHost.replaceChildren(empty);
      return;
    }
    const table = node("table", "us-table");
    table.dataset.testid = "users-table";
    const hr = node("tr");
    for (const h of ["Gebruikersnaam", "E-mail", "Rol", "Status", "Aangemaakt", "Acties"]) {
      const th = node("th", "", h);
      th.scope = "col";
      hr.append(th);
    }
    const thead = node("thead");
    thead.append(hr);
    const tbody = node("tbody");
    for (const u of items) tbody.append(userRow(u));
    table.append(thead, tbody);
    const scroll = node("div", "us-scroll");
    scroll.append(table);
    const pager = node("div", "us-pager");
    const count = node("span", "", `${info.from}–${info.to} van ${total}`);
    count.dataset.testid = "total";
    const prev = btn("Vorige", "", () => { state.offset -= PAGE_SIZE; void load(); });
    const next = btn("Volgende", "", () => { state.offset += PAGE_SIZE; void load(); });
    prev.disabled = !info.hasPrev;
    next.disabled = !info.hasNext;
    pager.append(count, node("span", "us-actions"));
    pager.lastElementChild?.append(prev, next);
    listHost.replaceChildren(scroll, pager);
  }

  function userRow(u: UserRow): HTMLElement {
    const tr = node("tr");
    tr.dataset.testid = `user-${u.username}`;
    const status = node("span", `us-badge${u.blocked ? " off" : ""}`, userStatusLabel(u.blocked));
    status.dataset.testid = "status";
    const cells = [node("td", "", u.username), node("td", "", u.email), node("td", "", roleLabel(u.role)), node("td"), node("td", "", formatDate(u.created_at)), node("td")];
    cells[3]?.append(status);
    const acts = node("div", "us-actions");
    acts.append(
      btn("Wijzigen", "", () => openForm(u), "edit"),
      btn(u.blocked ? "Deblokkeren" : "Blokkeren", "", () => void setActive(u, u.blocked), "block"),
      btn("API-sleutels", "", () => void openKeys(u), "keys"),
      btn("Verwijderen", "danger", () => void removeUser(u), "delete"),
    );
    cells[5]?.append(acts);
    tr.append(...cells);
    return tr;
  }

  async function setActive(u: UserRow, active: boolean): Promise<void> {
    clearNotice();
    try {
      await usersApi.patch(u.id, { active });
      say("success", active ? `${u.username} is gedeblokkeerd.` : `${u.username} is geblokkeerd.`);
      await load();
    } catch (e) {
      say("error", errMsg(e));
    }
  }

  async function removeUser(u: UserRow): Promise<void> {
    clearNotice();
    if (!(await confirmDialog("Gebruiker verwijderen?", `${u.username} wordt definitief verwijderd.`, "Verwijderen"))) return;
    try {
      await usersApi.remove(u.id);
      keysHost.hidden = true;
      say("success", `${u.username} is verwijderd.`);
      await load();
    } catch (e) {
      say("error", errMsg(e));
    }
  }

  function toggleForm(): void {
    if (formHost.hidden) openForm(null); else formHost.hidden = true;
  }

  function openForm(u: UserRow | null): void {
    clearNotice();
    const username = textInput("username", "text", "off");
    const email = textInput("email", "email", "off");
    const password = textInput("password", "password", "new-password");
    const role = roleSelect("role", false);
    if (u) { username.value = u.username; username.disabled = true; email.value = u.email; role.value = u.role; }
    const fields = {
      username: field("Gebruikersnaam", "username", username),
      email: field("E-mail", "email", email),
      password: field("Wachtwoord (minimaal 12 tekens)", "password", password),
      role: field("Rol", "role", role),
    };
    const form = node("form", "stack");
    form.noValidate = true;
    const grid = node("div", "us-form");
    grid.append(fields.username.el, fields.email.el, ...(u ? [] : [fields.password.el]), fields.role.el);
    const general = node("p", "us-err");
    general.dataset.testid = "error-general";
    const submit = node("button", "us-btn primary", u ? "Opslaan" : "Aanmaken");
    submit.type = "submit";
    submit.dataset.testid = "form-submit";
    const actions = node("div", "us-actions");
    actions.append(submit, btn("Annuleren", "", () => { formHost.hidden = true; }));
    form.append(grid, general, actions);
    const setErrors = (errs: Record<string, string>): void => {
      for (const [k, f] of Object.entries(fields)) f.setError(errs[k] ?? "");
      general.textContent = errs._ ?? "";
    };
    form.addEventListener("submit", (ev) => {
      ev.preventDefault();
      void submitForm(u, { username: username.value, email: email.value, password: password.value, role: role.value }, setErrors, submit);
    });
    formHost.replaceChildren(node("h2", "", u ? `Wijzig ${u.username}` : "Gebruiker aanmaken"), form);
    formHost.hidden = false;
    (u ? email : username).focus();
  }

  async function submitForm(
    u: UserRow | null, v: { username: string; email: string; password: string; role: string },
    setErrors: (e: Record<string, string>) => void, submit: HTMLButtonElement,
  ): Promise<void> {
    const local = u ? {} : validateNewUser(v);
    setErrors(local);
    if (Object.keys(local).length > 0) return;
    submit.disabled = true;
    try {
      if (u) await usersApi.patch(u.id, { email: v.email, role: v.role });
      else await usersApi.create(v);
      formHost.hidden = true;
      say("success", u ? `${u.username} is bijgewerkt.` : `${v.username.trim()} is aangemaakt.`);
      await load();
    } catch (e) {
      if (e instanceof UsersApiError) setErrors(apiFieldErrors(e.message, e.body.fields));
      else setErrors({ _: errMsg(e) });
    } finally {
      submit.disabled = false;
    }
  }

  async function openKeys(u: UserRow): Promise<void> {
    clearNotice();
    keysHost.hidden = false;
    let keys: KeyRow[] = [];
    try { keys = await usersApi.keys(u.id); } catch (e) { say("error", errMsg(e)); return; }
    paintKeys(u, keys, null);
  }

  function paintKeys(u: UserRow, keys: KeyRow[], created: KeyCreated | null): void {
    const name = textInput("keyname");
    name.maxLength = 64;
    name.dataset.testid = "key-name";
    const nameField = field("Naam van de sleutel", "keyname", name);
    const create = btn("Sleutel aanmaken", "primary", () => {
      const msg = validateKeyName(name.value);
      nameField.setError(msg);
      if (msg) return;
      void usersApi.createKey(u.id, name.value.trim()).then(
        async (k) => paintKeys(u, await usersApi.keys(u.id), k),
        (e: unknown) => nameField.setError(errMsg(e)),
      );
    }, "key-create");
    const row = node("div", "us-bar");
    row.append(nameField.el, create);
    const parts: HTMLElement[] = [node("h2", "", `API-sleutels van ${u.username}`)];
    if (created) {
      const box = node("div", "us-notice success");
      const code = node("code", "", created.secret);
      code.dataset.testid = "key-secret";
      const copy = btn("Kopiëren", "", () => {
        void navigator.clipboard?.writeText(created.secret).then(() => { copy.textContent = "Gekopieerd"; });
      }, "key-copy");
      const line = node("div", "us-secret");
      line.append(code, copy);
      box.append(node("p", "", "Kopieer deze sleutel nu: hij wordt maar één keer getoond."), line);
      parts.push(box);
    }
    parts.push(row, keysTable(u, keys));
    parts.push(btn("Sluiten", "", () => { keysHost.hidden = true; }));
    keysHost.replaceChildren(...parts);
  }

  function keysTable(u: UserRow, keys: KeyRow[]): HTMLElement {
    if (keys.length === 0) return node("p", "us-empty", "Nog geen API-sleutels");
    const table = node("table", "us-table");
    table.dataset.testid = "keys-table";
    const hr = node("tr");
    for (const h of ["Naam", "Prefix", "Aangemaakt", "Status", "Acties"]) { const th = node("th", "", h); th.scope = "col"; hr.append(th); }
    const thead = node("thead");
    thead.append(hr);
    const tbody = node("tbody");
    for (const k of keys) {
      const tr = node("tr");
      const status = node("td");
      status.append(node("span", `us-badge${k.revoked ? " off" : ""}`, keyStatusLabel(k.revoked)));
      const act = node("td");
      if (!k.revoked) act.append(btn("Intrekken", "danger", () => void revokeKey(u, k), "key-revoke"));
      tr.append(node("td", "", k.name), node("td", "", k.prefix), node("td", "", formatDate(k.created_at)), status, act);
      tbody.append(tr);
    }
    table.append(thead, tbody);
    const scroll = node("div", "us-scroll");
    scroll.append(table);
    return scroll;
  }

  async function revokeKey(u: UserRow, k: KeyRow): Promise<void> {
    if (!(await confirmDialog("Sleutel intrekken?", `De sleutel "${k.name}" werkt daarna niet meer.`, "Intrekken"))) return;
    try {
      await usersApi.revokeKey(u.id, k.id);
      paintKeys(u, await usersApi.keys(u.id), null);
    } catch (e) {
      say("error", errMsg(e));
    }
  }

  let timer: number | undefined;
  search.addEventListener("input", () => {
    window.clearTimeout(timer);
    timer = window.setTimeout(() => { state.q = search.value; state.offset = 0; void load(); }, SEARCH_DELAY_MS);
  });
  roleFilter.addEventListener("change", () => { state.role = roleFilter.value; state.offset = 0; void load(); });

  await load();
}
