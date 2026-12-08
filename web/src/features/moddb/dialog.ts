import "./moddb.css";
import { moddb } from "../../gen/api";
import { confirmLabel, errorText, warningText } from "./logic";
import type { RemoveAction, RemovedDetail } from "./types";

type Failure = { status?: number; message?: string };

function el<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function option(value: RemoveAction, label: string, checked: boolean): { row: HTMLLabelElement; input: HTMLInputElement } {
  const row = el("label", "moddb-option");
  const input = el("input");
  input.type = "radio";
  input.name = "moddb-actie";
  input.value = value;
  input.checked = checked;
  row.append(input, el("span", "", label));
  return { row, input };
}

/** Opent de bevestigingsdialoog voor het verwijderen van de database van module `naam` (alleen admin). */
export function openRemoveDialog(naam: string, opener?: HTMLElement): void {
  const dlg = el("dialog", "moddb-dialog");
  dlg.setAttribute("aria-labelledby", "moddb-title");
  const form = el("form");
  form.method = "dialog";
  const title = el("h2", "", `Database van ${naam}`);
  title.id = "moddb-title";
  const set = el("fieldset");
  set.append(el("legend", "", "Wat gebeurt er met de database?"));
  const keep = option("bewaren", "Database bewaren", true);
  const drop = option("verwijderen", "Database verwijderen", false);
  set.append(keep.row, drop.row);
  const note = el("p", "moddb-note");
  note.setAttribute("role", "status");
  const err = el("p", "moddb-note");
  err.dataset.kind = "error";
  err.setAttribute("role", "alert");
  err.hidden = true;
  const cancel = el("button", "", "Annuleren");
  cancel.type = "button";
  const ok = el("button", "btn-primary");
  ok.type = "submit";
  const actions = el("div", "moddb-actions");
  actions.append(cancel, ok);
  form.append(title, set, note, err, actions);
  dlg.append(form);

  const chosen = (): RemoveAction => (drop.input.checked ? "verwijderen" : "bewaren");
  let busy = false;
  const refresh = (): void => {
    const actie = chosen();
    note.textContent = warningText(actie, naam);
    note.dataset.kind = actie === "verwijderen" ? "warn" : "info";
    ok.textContent = confirmLabel(actie, busy);
    ok.dataset.danger = String(actie === "verwijderen");
  };
  const setBusy = (b: boolean): void => {
    busy = b;
    ok.disabled = b;
    cancel.disabled = b;
    keep.input.disabled = b;
    drop.input.disabled = b;
    ok.setAttribute("aria-busy", String(b));
    refresh();
  };
  const close = (): void => {
    dlg.close();
    dlg.remove();
    opener?.focus();
  };

  keep.input.addEventListener("change", refresh);
  drop.input.addEventListener("change", refresh);
  cancel.addEventListener("click", close);
  dlg.addEventListener("cancel", (e) => { if (busy) e.preventDefault(); });
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    void submit();
  });

  async function submit(): Promise<void> {
    const actie = chosen();
    err.hidden = true;
    setBusy(true);
    try {
      await moddb.removeModuleDatabase({ naam, actie, bevestig: true });
      close();
      const detail: RemovedDetail = { naam, actie };
      window.dispatchEvent(new CustomEvent<RemovedDetail>("moddb:removed", { detail }));
    } catch (e) {
      const f = e as Failure;
      err.textContent = errorText(f.status ?? 0, f.message);
      err.hidden = false;
      setBusy(false);
    }
  }

  refresh();
  document.body.append(dlg);
  dlg.showModal();
  keep.input.focus();
}

/** Hangt de knop "Database beheren" aan elke kaart van een geïnstalleerde module die er nog geen heeft. Idempotent. */
export function attachRemoveButtons(root: HTMLElement): void {
  const cards = root.querySelectorAll<HTMLElement>('article.mods-card[data-status="geinstalleerd"]');
  cards.forEach((card) => {
    const naam = card.dataset.module;
    if (!naam || card.querySelector("button[data-moddb]")) return;
    const b = el("button", "moddb-btn", "Database beheren");
    b.type = "button";
    b.dataset.moddb = "1";
    b.addEventListener("click", () => openRemoveDialog(naam, b));
    card.append(b);
  });
}
