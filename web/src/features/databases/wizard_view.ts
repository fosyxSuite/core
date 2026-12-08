import { hostsApi } from "../hosts/client";
import { operationsApi } from "../operations/client";
import { stepSummary } from "../operations/logic";
import type { LogView, OperationDetail } from "../operations/types";
import { DbApiError, databasesApi } from "./client";
import { badge, button, card, errorText, link, mountDbPage, node, pageHead, setBusy, showError, type Ctx } from "./dom";
import { failureDetail } from "./failure_logic";
import { buildClusterInput, buildProposalInput, failedStep, formatMb, validateWizard } from "./logic";
import { isFailedStatus, operationFailed, operationFinished, stepStatusLabel } from "./steps_logic";
import type { HostCapacity, Proposal, WizardForm } from "./types";
import { NO_HOST_MESSAGE, nodesDefault, resolveDefault, shortageText, validateNodes } from "./wizard_logic";

function field(label: string, name: string, input: HTMLElement): { wrap: HTMLElement; error: HTMLElement } {
  const wrap = node("label", "db-field");
  const error = node("span", "db-field-error");
  error.setAttribute("role", "alert");
  input.setAttribute("name", name);
  wrap.append(node("span", "db-field-label", label), input, error);
  return { wrap, error };
}

function select(options: Array<[string, string]>, placeholder: string): HTMLSelectElement {
  const s = node("select", "db-input");
  s.append(new Option(placeholder, ""), ...options.map(([v, l]) => new Option(l, v)));
  return s;
}

function proposalCard(p: Proposal): HTMLElement {
  const dl = node("dl", "db-dl");
  const rows: Array<[string, string]> = [
    ["Nodes", `${p.nodes} (replicatiefactor ${p.replicationFactor})`],
    ["Per node", `${p.perNode.vcpu} vCPU · ${formatMb(p.perNode.memoryMb)} geheugen · ${p.perNode.diskGb} GB schijf`],
    ["Opslag", p.storage],
    ["Netwerk", `${p.network.bridge} (${p.network.mode})`],
  ];
  for (const [k, v] of rows) { const d = node("div"); d.append(node("dt", "", k), node("dd", "", v)); dl.append(d); }
  const c = card("Voorstel", dl);
  for (const w of p.warnings ?? []) c.append(node("p", "db-note", w));
  return c;
}

function stepList(op: OperationDetail, logs: LogView[]): HTMLElement {
  const ol = node("ol", "db-steps");
  for (const s of op.steps) {
    const li = node("li", "db-step");
    const failed = isFailedStatus(s.status);
    li.dataset.status = failed ? "failed" : String(s.status ?? "").toLowerCase();
    li.append(node("span", "db-step-name", s.name), badge(stepStatusLabel(s.status), failed ? "failed" : String(s.status ?? "")));
    const text = failed ? failureDetail(logs, s.seq, s.lastLog) : s.lastLog;
    if (text) li.append(node("small", failed ? "db-error" : "db-note", text));
    ol.append(li);
  }
  return ol;
}

function logBox(lines: LogView[]): HTMLElement {
  const pre = node("pre", "db-log");
  pre.tabIndex = 0;
  pre.textContent = lines.length ? lines.map((l) => `[${l.level}] ${l.message}`).join("\n") : "Nog geen logregels.";
  return pre;
}

async function progress(ctx: Ctx, out: HTMLElement, opId: string, clusterId: number): Promise<void> {
  const draw = async (): Promise<boolean> => {
    const raw = await operationsApi.get(opId);
    const op: OperationDetail = { ...raw, steps: raw.steps ?? [] };
    const logs = (await operationsApi.logs(opId, 0, "")).items ?? [];
    out.replaceChildren(progressCard(ctx, out, op, logs, clusterId));
    return operationFinished(op);
  };
  const tick = async (): Promise<void> => {
    let done = false;
    try { done = await draw(); } catch (e) { showError(ctx, e); }
    if (!done && out.isConnected) window.setTimeout(() => void tick(), 2000);
  };
  await tick();
}

function resultCard(text: string): HTMLElement {
  return card("Resultaat", node("p", "db-lead", text), link("Terug naar overzicht", "#/databases", "db-btn"));
}

function progressCard(ctx: Ctx, out: HTMLElement, op: OperationDetail, logs: LogView[], clusterId: number): HTMLElement {
  const failed = operationFailed(op);
  const label = failed ? "Mislukt" : stepStatusLabel(op.status);
  const c = card("Installatie", node("p", "db-lead", `${label} · ${stepSummary(op.steps)}`), stepList(op, logs), logBox(logs));
  const bad = failedStep(op.steps) ?? op.steps.find((s) => isFailedStatus(s.status)) ?? null;
  if (failed) {
    const detail = failureDetail(logs, bad?.seq ?? 0, op.reason || bad?.lastLog || "onbekende reden");
    const err = node("p", "db-error", `Stap "${bad?.name ?? "onbekend"}" mislukt: ${detail}`);
    err.setAttribute("role", "alert");
    c.append(err);
  }
  const acts = node("div", "db-actions");
  if (failed) {
    const run = (fn: () => Promise<unknown>, ok: string, again: boolean): void => {
      setBusy(acts, true);
      fn().then(() => {
        ctx.notice.show("success", ok);
        if (again) return progress(ctx, out, op.id, clusterId);
        out.replaceChildren(resultCard(ok));
        return undefined;
      }).catch((e: unknown) => { showError(ctx, e); setBusy(acts, false); });
    };
    acts.append(
      button("Opnieuw proberen", "primary", () => run(() => operationsApi.retry(op.id), "Installatie wordt hervat.", true)),
      button("Opruimen", "danger", () => run(() => databasesApi.cleanup(op.id), "Mislukte installatie opgeruimd.", false)),
      button("Behouden", "secondary", () => run(() => databasesApi.keep(op.id), "Containers blijven bewaard.", false)),
    );
  }
  if (String(op.status ?? "").toUpperCase() === "DONE") acts.append(link("Open cluster", `#/databases/cluster?id=${clusterId}`, "db-btn db-btn-primary"));
  c.append(acts);
  return c;
}

/** Stap 2: gekozen host en nodes (alleen-lezen), naam en Installeren (uitgeschakeld zolang de naam ontbreekt). */
function installCard(chosen: { host: string; hostLabel: string; nodes: string }, p: Proposal, version: string, onInstall: (v: WizardForm) => void): HTMLElement {
  const naam = node("input", "db-input");
  naam.autocomplete = "off";
  const f = { naam: field("Naam van het cluster", "naam", naam) };
  const values = (): WizardForm => ({ host: chosen.host, naam: naam.value, nodes: chosen.nodes, version });
  const submit = button("Installeren", "primary", () => {}, "submit");
  const sync = (): void => {
    if (naam.value.trim() === "") submit.setAttribute("disabled", ""); else submit.removeAttribute("disabled");
  };
  naam.addEventListener("input", sync);
  sync();
  const form = node("form", "db-form");
  form.noValidate = true;
  form.append(f.naam.wrap, submit);
  form.addEventListener("submit", (ev) => {
    ev.preventDefault();
    const errs = validateWizard(values());
    f.naam.error.textContent = errs.naam ?? "";
    if (Object.keys(errs).length === 0) onInstall(values());
  });
  const dl = node("dl", "db-dl");
  for (const [k, v] of [["Host", chosen.hostLabel], ["Aantal nodes", chosen.nodes]] as Array<[string, string]>) {
    const d = node("div"); d.append(node("dt", "", k), node("dd", "", v)); dl.append(d);
  }
  const c = proposalCard(p);
  c.append(dl, form);
  return c;
}

/** Verbergt de meldingsbalk tot er een melding in staat. */
function hideNoticeUntilShown(ctx: Ctx): void {
  const n = ctx.notice;
  n.style.display = "none";
  const orig = n.show.bind(n);
  n.show = ((...a: Parameters<typeof orig>) => { n.style.display = ""; return orig(...a); }) as typeof n.show;
}

async function build(ctx: Ctx): Promise<void> {
  hideNoticeUntilShown(ctx);
  const [hosts, versions] = await Promise.all([hostsApi.list(), databasesApi.versions()]);
  const out = node("div", "db-stack");
  let key = crypto.randomUUID();
  const hostOpts: Array<[string, string]> = hosts.map((h) => [String(h.id), `${h.naam} (${h.adres})`]);

  const host = select(hostOpts, "Kies een host");
  if (hostOpts[0]) host.value = hostOpts[0][0];
  const hf = field("Host", "host", host);
  const nodes = node("input", "db-input");
  nodes.type = "number"; nodes.min = "1"; nodes.max = "9"; nodes.inputMode = "numeric"; nodes.value = "1";
  const nf = field("Aantal nodes (1 of 3 of meer)", "nodes", nodes);
  const hint = node("small", "db-note");
  nf.wrap.append(hint);
  const version = select(versions.map((v) => [v, v]), "Kies een versie");
  if (versions[0]) version.value = versions[0];
  const vf = field("Versie", "version", version);
  const form = node("form", "db-form");
  form.noValidate = true;
  const proposeBtn = button("Voorstel tonen", "primary", () => {}, "submit");
  if (hosts.length === 0) proposeBtn.setAttribute("disabled", "");
  form.append(hf.wrap, nf.wrap, vf.wrap, proposeBtn);

  let cap: HostCapacity | null = null;
  let dirty = false;
  nodes.addEventListener("input", () => { dirty = true; });

  const applyDefault = async (): Promise<void> => {
    const d = await resolveDefault(host.value, (id) => databasesApi.hostCapacity(id));
    cap = d.cap;
    if (!dirty || d.failed) nodes.value = String(d.nodes);
    hint.textContent = d.text;
  };
  host.addEventListener("change", () => { out.replaceChildren(); void applyDefault(); });

  const install = async (values: WizardForm, p: Proposal): Promise<void> => {
    setBusy(out, true);
    try {
      const started = await databasesApi.create(buildClusterInput(values, p, key));
      key = crypto.randomUUID();
      form.hidden = true;
      const box = node("div");
      out.replaceChildren(box);
      await progress(ctx, box, started.id, started.cluster_id);
    } catch (e) { showError(ctx, e); setBusy(out, false); }
  };

  const propose = async (): Promise<void> => {
    vf.error.textContent = version.value ? "" : "Kies een versie";
    hf.error.textContent = host.value ? "" : "Kies een host";
    nf.error.textContent = validateNodes(nodes.value);
    out.replaceChildren();
    if (!version.value || !host.value || nf.error.textContent) return;
    setBusy(form, true);
    try {
      const input = buildProposalInput({ host: host.value, naam: "", nodes: nodes.value, version: version.value });
      const p = await databasesApi.proposal(input);
      const chosen = { host: host.value, hostLabel: host.selectedOptions[0]?.text ?? host.value, nodes: nodes.value };
      out.replaceChildren(installCard(chosen, p, version.value, (v) => void install(v, p)));
    } catch (e) {
      const short = e instanceof DbApiError && e.status === 422 && cap ? shortageText(Number(nodes.value), cap) : "";
      if (short) {
        nodes.value = "1";
        hint.textContent = nodesDefault(null).hint;
        out.replaceChildren(card("Voorstel", node("p", "db-error", short)));
      } else {
        out.replaceChildren(card("Voorstel", node("p", "db-error", errorText(e))));
      }
    } finally { setBusy(form, false); }
  };
  form.addEventListener("submit", (ev) => { ev.preventDefault(); void propose(); });

  const gegevens = card("Gegevens", form);
  if (hosts.length === 0) {
    nodes.value = "1";
    const msg = node("p", "db-error", NO_HOST_MESSAGE);
    msg.setAttribute("role", "alert");
    form.before(msg);
  }
  ctx.content.replaceChildren(
    pageHead("Nieuw cluster", "Kies de host en het aantal nodes en bekijk het voorstel voordat er iets wordt geïnstalleerd.", link("Annuleren", "#/databases", "db-btn")),
    ctx.notice,
    gegevens,
    out,
  );
  if (hosts.length > 0) await applyDefault();
}

/** Wizard 'Nieuw cluster' (alleen admin). */
export async function renderWizard(target: HTMLElement): Promise<void> {
  await mountDbPage(target, build);
}
