import "./hosts.css";
import "./overview.css";
import { hostsApi } from "./client";
import { mountHostsShell } from "./hosts_view";
import { statusLabel } from "./logic";
import type { HostDetail } from "./types";

function node<K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", text = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function badgeText(status: string): string {
  const s = status.toLowerCase();
  return s === "online" || s === "offline" ? s : statusLabel(status);
}

function alertBox(text: string): HTMLElement {
  const p = node("p", "hosts-alert", text);
  p.setAttribute("role", "alert");
  return p;
}

function plainError(e: unknown): string {
  const m = e instanceof Error ? e.message : "Er ging iets mis. Probeer het opnieuw.";
  return /^[a-z0-9_]+: /.test(m) ? m.replace(/^[a-z0-9_]+: /, "") : m;
}

/** Hostdetail /#/hosts/<id>: naam, adres, status en de acties verwijderen en opnieuw testen. */
export async function renderHostDetail(target: HTMLElement, idRaw: string): Promise<void> {
  const { content } = mountHostsShell(target);
  const page = node("div", "hosts-page hosts-detail");
  const back = node("a", "hosts-link", "← Alle hosts");
  back.href = "#/hosts";
  page.append(back);
  content.replaceChildren(page);
  const id = Number(idRaw);
  if (!Number.isInteger(id) || id <= 0) {
    page.append(alertBox("Deze host bestaat niet."));
    return;
  }
  let current: HostDetail;
  try {
    current = await hostsApi.get(id);
  } catch (e) {
    page.append(alertBox(plainError(e)));
    return;
  }

  const card = node("section", "hosts-card hosts-detail-card");
  const h1 = node("h1", "", current.naam);
  const meta = node("p", "hosts-meta", current.adres);
  const badge = node("span", "hosts-badge", badgeText(current.status));
  badge.dataset.status = current.status;
  const note = node("p", "hosts-note", "");
  note.hidden = true;
  const actions = node("div", "hosts-actions");
  const again = node("button", "fx-btn fx-btn-primary", "Opnieuw testen");
  again.type = "button";
  const remove = node("button", "fx-btn fx-btn-danger", "Verwijderen");
  remove.type = "button";
  actions.append(again, remove);
  card.append(h1, meta, badge, note, actions);
  page.append(card);

  const paint = (d: HostDetail): void => {
    current = d;
    h1.textContent = d.naam;
    meta.textContent = d.adres;
    badge.textContent = badgeText(d.status);
    badge.dataset.status = d.status;
    card.dataset.status = d.status;
  };

  again.addEventListener("click", () => {
    if (again.disabled) return;
    again.disabled = true;
    again.textContent = "Testen…";
    note.hidden = true;
    void hostsApi.get(id).then((d) => {
      paint(d);
      note.hidden = false;
      note.textContent = d.status === "online"
        ? "Verbinding gelukt. De host is online."
        : "Host onbereikbaar. Controleer of Proxmox draait.";
    }).catch((e: unknown) => {
      note.hidden = false;
      note.textContent = plainError(e);
    }).finally(() => {
      again.disabled = false;
      again.textContent = "Opnieuw testen";
    });
  });

  remove.addEventListener("click", () => {
    actions.replaceChildren(
      node("span", "hosts-note", "De containers op de Proxmox-host blijven bestaan."),
      (() => {
        const yes = node("button", "fx-btn fx-btn-danger", "Ja, verwijderen");
        yes.type = "button";
        yes.addEventListener("click", () => {
          yes.disabled = true;
          void hostsApi.remove(id).then(() => { window.location.hash = "#/hosts"; }).catch((e: unknown) => {
            note.hidden = false;
            note.textContent = plainError(e);
            yes.disabled = false;
          });
        });
        return yes;
      })(),
      (() => {
        const no = node("button", "fx-btn fx-btn-secondary", "Annuleren");
        no.type = "button";
        no.addEventListener("click", () => actions.replaceChildren(again, remove));
        return no;
      })(),
    );
  });
}
