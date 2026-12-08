import type { ApiErrorBody, HostCheckResult, HostInput, HostView, TokenSetupInput, TokenSetupResult } from "./types";

/** Ruwe waarden van het formulier 'Host toevoegen' (één stap). */
export type LinkValues = {
  adres: string;
  wachtwoord: string;
  naam: string;
  /** Beheerdersnaam uit 'Geavanceerd'; leeg = standaard root@pam (dan weglaten uit de aanvraag). */
  adminUser: string;
  /** Alleen bij handmatig koppelen met een eigen token ('Geavanceerd'). */
  manual?: { tokenId: string; tokenSecret: string };
};

/** De drie bestaande endpoints, zoals hostsApi ze levert. Fouten zijn objecten met { status, body }. */
export type LinkApi = {
  tokenSetup(i: TokenSetupInput): Promise<TokenSetupResult>;
  check(i: HostInput): Promise<HostCheckResult>;
  create(i: HostInput): Promise<HostView>;
};

/** Vragen aan de gebruiker; true = ja. */
export type LinkAsk = {
  trustCertificate(fingerprint: string): Promise<boolean>;
  replaceToken(): Promise<boolean>;
};

export type LinkOutcome =
  | { ok: true; host: HostView }
  | { ok: false; cancelled: boolean; message: string; field?: "adres" | "wachtwoord" };

/** Foutcode van een API-fout: body.code, anders het voorvoegsel "code: " van body.error (de server zet de code soms alleen in de tekst). */
export function errorCode(body: ApiErrorBody | null | undefined): string {
  if (body?.code) return body.code;
  const m = /^([a-z0-9_]+):/.exec(body?.error ?? "");
  return m?.[1] ?? "";
}

/**
 * Zet het ingevulde adres om naar de te proberen host-URL's (volgorde = probeervolgorde). Accepteert "host",
 * "host:poort", "https://host:poort/pad#hash" (pad, query en hash worden genegeerd; spaties rondom getrimd), ook IPv4.
 * Schema http blijft http, anders https. Met poort (1..65535): precies één URL "https://host:poort". Zonder poort twee URL's:
 * eerst :8006, dan :443. Hostnaam in kleine letters. Leeg, spaties binnenin, ander schema (ftp://) of ongeldige host of poort: [].
 * Voorbeeld: "https://192.168.1.10:8006/#v1:0:18:4" -> ["https://192.168.1.10:8006"]; "pve.nl" -> ["https://pve.nl:8006","https://pve.nl:443"].
 */
export function addressCandidates(raw: string): string[] {
  const s = raw.trim();
  if (s === "" || /\s/.test(s)) return [];

  let scheme = "https";
  let rest = s;
  const schemeMatch = /^([a-zA-Z][a-zA-Z0-9+.-]*):\/\//.exec(s);
  if (schemeMatch) {
    const found = (schemeMatch[1] ?? "").toLowerCase();
    if (found !== "http" && found !== "https") return [];
    scheme = found;
    rest = s.slice(schemeMatch[0].length);
  }

  const hostPort = rest.split(/[/?#]/)[0] ?? "";
  const segs = hostPort.split(":");
  if (segs.length > 2) return [];
  const host = (segs[0] ?? "").toLowerCase();
  const portRaw = segs[1];

  let port: number | null = null;
  if (portRaw !== undefined) {
    if (!/^\d{1,5}$/.test(portRaw)) return [];
    port = Number(portRaw);
    if (port < 1 || port > 65535) return [];
  }

  const labels = host.split(".");
  const ipv4 =
    labels.length === 4 && labels.every((l) => /^\d{1,3}$/.test(l) && Number(l) <= 255);
  const lastLabel = labels[labels.length - 1] ?? "";
  const hostname =
    host.length <= 253 &&
    labels.every((l) => /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/.test(l)) &&
    !/^\d+$/.test(lastLabel);
  if (!ipv4 && !hostname) return [];

  if (port !== null) return [`${scheme}://${host}:${port}`];
  return [`${scheme}://${host}:8006`, `${scheme}://${host}:443`];
}

/**
 * Controleert het formulier. Leeg adres -> "Adres is verplicht"; ongeldig adres -> uitleg met voorbeeld; leeg wachtwoord ->
 * "Wachtwoord is verplicht". Bij handmatig koppelen (manual) is het wachtwoord niet nodig, maar zijn tokenId en tokenSecret verplicht.
 */
export function validateLinkForm(v: LinkValues): Record<string, string> {
  const errors: Record<string, string> = {};

  const adres = v.adres.trim();
  if (adres === "") {
    errors.adres = "Adres is verplicht";
  } else if (addressCandidates(adres).length === 0) {
    errors.adres = "Dit adres is niet geldig. Gebruik bv. proxmox.mijndomein.nl of 192.168.1.10.";
  }

  if (v.manual) {
    if (v.manual.tokenId.trim() === "") {
      errors.token_id = "Vul het token-ID in.";
    }
    if (v.manual.tokenSecret.trim() === "") {
      errors.token_secret = "Vul het token-geheim in.";
    }
  } else if (v.wachtwoord === "") {
    errors.wachtwoord = "Wachtwoord is verplicht";
  }

  return errors;
}

/**
 * Bouwt de HostInput voor check en create. naam = naam (getrimd), node = node, adres = url, token_id en token_secret
 * letterlijk; zelfondertekend_accepteren: true alleen als selfSigned. Geen label.
 */
export function buildLinkHostInput(url: string, naam: string, node: string, token: { id: string; secret: string }, selfSigned: boolean): HostInput {
  return {
    naam: naam.trim(),
    node,
    adres: url,
    token_id: token.id,
    token_secret: token.secret,
    ...(selfSigned ? { zelfondertekend_accepteren: true } : {}),
  };
}

const FIELD_LABELS: Record<string, string> = {
  adres: "Adres",
  naam: "Naam",
  node: "Node",
  token_id: "Token-ID",
  token_secret: "Token-geheim",
  wachtwoord: "Wachtwoord",
  label: "Label",
};

/** Melding bij een 400 met veldfouten: noemt het eerste veld, bv. "Adres klopt niet". Zonder velden: undefined. */
function fieldErrorInfo(body: ApiErrorBody | null | undefined): { message: string; field?: "adres" | "wachtwoord" } | undefined {
  const fields = body?.fields ?? {};
  const key = Object.keys(fields)[0];
  if (key === undefined) return undefined;
  const raw = fields[key] ?? "";
  if (key === "adres" || key === "host_url") {
    const message = raw.includes("Vul het adres van de Proxmox-host in") ? "Adres is verplicht" : "Adres klopt niet";
    return { message, field: "adres" };
  }
  if (key === "wachtwoord" || key === "admin_password") {
    const message = raw.includes("Vul het beheerderswachtwoord") || raw === "is verplicht" ? "Wachtwoord is verplicht" : "Wachtwoord klopt niet";
    return { message, field: "wachtwoord" };
  }
  const label = FIELD_LABELS[key] ?? key;
  return { message: `${label} klopt niet` };
}

/**
 * Gewone-taalmelding voor een mislukte stap, zonder codes, token-ID, geheim, gebruiker, rol, tokennaam of node, en zonder
 * invoerwaarden. De code komt uit errorCode(body). `ports` is de tekst voor de geprobeerde poorten (standaard "8006 en 443").
 * Bij status 400 met body.fields noemt de melding het veld ("Adres klopt niet"). Nooit de zin
 * "Koppelen is mislukt. Probeer het opnieuw."
 */
export function linkErrorInfo(
  body: ApiErrorBody | null | undefined,
  status: number,
  ports = "8006 en 443",
): { message: string; field?: "adres" | "wachtwoord" } {
  const raw = body?.error ?? "";
  if (raw.includes("Vul het adres van de Proxmox-host in")) {
    return { message: "Adres is verplicht", field: "adres" };
  }
  if (raw.includes("Vul het beheerderswachtwoord")) {
    return { message: "Wachtwoord is verplicht", field: "wachtwoord" };
  }

  if (status === 400) {
    const info = fieldErrorInfo(body);
    if (info) return info;
  }

  switch (errorCode(body)) {
    case "aanmelding_mislukt":
      return {
        message: "Wachtwoord onjuist. Controleer het wachtwoord van de Proxmox-beheerder en probeer opnieuw.",
        field: "wachtwoord",
      };
    case "host_onbereikbaar":
    case "geen_verbinding":
    case "host_niet_gevonden":
      return {
        message: `Host onbereikbaar op poort ${ports}. Controleer het adres en of Proxmox draait.`,
        field: "adres",
      };
    case "certificaat_onbetrouwbaar":
    case "certificaat_onbekend":
      return {
        message: "Het certificaat van de host wordt niet vertrouwd. Probeer het opnieuw en kies 'Ja' bij de vraag over het certificaat.",
        field: "adres",
      };
    case "token_geen_rechten":
    case "token_ongeldig":
    case "token_rechten":
      return {
        message: "Proxmox weigert de koppeling: het token heeft onvoldoende rechten. Probeer het opnieuw met het wachtwoord van de Proxmox-beheerder.",
      };
    case "max_een_host": {
      const tekst = raw.replace(/^[a-z_]+:\s*/, "").trim();
      return { message: tekst !== "" ? tekst : "Er is al een host geregistreerd. Verwijder die eerst." };
    }
  }

  if (status === 401 || status === 403) {
    return { message: "Je hebt hier geen rechten voor." };
  }
  return { message: "De verbinding met Proxmox is bij deze stap mislukt. Controleer het adres en het wachtwoord en probeer opnieuw." };
}

/**
 * De ene knop 'Koppelen'. Stappen:
 * 1. Validatie zonder api-aanroep. 2. Per url (8006 dan 443) tokenSetup; certificaat- en tokenvragen; netwerkfout -> volgende url.
 * 3. check, 4. create met naam of nodenaam. Bij elke fout wordt niets opgeslagen. Codes komen uit errorCode (ook uit de tekst).
 */
export async function linkHost(api: LinkApi, ask: LinkAsk, values: LinkValues): Promise<LinkOutcome> {
  type Fout = { status: number; body: ApiErrorBody | null };
  type Stap = { token: TokenSetupResult; trusted: boolean } | { fout: Fout } | { geannuleerd: true };

  const alsFout = (e: unknown): Fout => {
    if (typeof e === "object" && e !== null) {
      const o = e as { status?: unknown; body?: ApiErrorBody | null };
      return { status: typeof o.status === "number" ? o.status : 0, body: o.body ?? null };
    }
    return { status: 0, body: null };
  };

  const fingerprintVan = (tekst: string | undefined): string => {
    const m = /(?<![0-9A-Fa-f:])[0-9A-Fa-f]{2}(?::[0-9A-Fa-f]{2}){31}(?![0-9A-Fa-f:])/.exec(tekst ?? "");
    return m ? m[0] : "";
  };

  let ports = "8006 en 443";
  const mislukt = (f: Fout): LinkOutcome => {
    const info = linkErrorInfo(f.body, f.status, ports);
    return { ok: false, cancelled: false, ...info };
  };

  const isNet = (f: Fout): boolean => {
    const c = errorCode(f.body);
    return c === "geen_verbinding" || c === "host_onbereikbaar" || c === "host_niet_gevonden";
  };

  const errors = validateLinkForm(values);
  const eersteVeld = Object.keys(errors)[0];
  if (eersteVeld !== undefined) {
    const veld = eersteVeld === "adres" || eersteVeld === "wachtwoord" ? eersteVeld : undefined;
    return { ok: false, cancelled: false, message: errors[eersteVeld] ?? "", ...(veld ? { field: veld } : {}) };
  }

  const urls = addressCandidates(values.adres);
  ports = urls.map((u) => u.slice(u.lastIndexOf(":") + 1)).join(" en ");
  const adminUser = values.adminUser.trim();
  let replace = false;
  let replaceAsked = false;

  const setupAt = async (url: string): Promise<Stap> => {
    let trustFp: string | undefined;
    let certAsked = false;
    for (;;) {
      const input: TokenSetupInput = {
        host_url: url,
        admin_password: values.wachtwoord,
        ...(adminUser !== "" ? { admin_user: adminUser } : {}),
        ...(trustFp !== undefined ? { trust_fingerprint: trustFp } : {}),
        ...(replace ? { replace: true } : {}),
      };
      try {
        const token = await api.tokenSetup(input);
        return { token, trusted: trustFp !== undefined };
      } catch (e) {
        const f = alsFout(e);
        const code = errorCode(f.body);
        if (code === "certificaat_onbekend" && !certAsked) {
          certAsked = true;
          const fp = fingerprintVan(f.body?.error);
          if (fp === "") return { fout: f };
          if (!(await ask.trustCertificate(fp))) return { geannuleerd: true };
          trustFp = fp;
          continue;
        }
        if (code === "token_exists" && !replaceAsked) {
          replaceAsked = true;
          if (!(await ask.replaceToken())) return { geannuleerd: true };
          replace = true;
          continue;
        }
        return { fout: f };
      }
    }
  };

  let url = "";
  let token: { id: string; secret: string };
  let trusted = false;

  if (values.manual) {
    url = urls[0] ?? "";
    token = { id: values.manual.tokenId, secret: values.manual.tokenSecret };
  } else {
    let laatste: Fout = { status: 0, body: null };
    let gevonden: { url: string; token: TokenSetupResult; trusted: boolean } | null = null;
    for (const kandidaat of urls) {
      const stap = await setupAt(kandidaat);
      if ("geannuleerd" in stap) return { ok: false, cancelled: true, message: "" };
      if ("fout" in stap) {
        if (isNet(stap.fout)) {
          laatste = stap.fout;
          continue;
        }
        return mislukt(stap.fout);
      }
      gevonden = { url: kandidaat, token: stap.token, trusted: stap.trusted };
      break;
    }
    if (gevonden === null) return mislukt(laatste);
    const g: { url: string; token: TokenSetupResult; trusted: boolean } = gevonden;
    url = g.url;
    token = { id: g.token.token_id, secret: g.token.token_secret };
    trusted = g.trusted;
  }

  let res: HostCheckResult | undefined;
  let checkCertAsked = false;
  for (;;) {
    try {
      res = await api.check(buildLinkHostInput(url, "", "", token, trusted));
      break;
    } catch (e) {
      const f = alsFout(e);
      if (values.manual && errorCode(f.body) === "certificaat_onbetrouwbaar" && !checkCertAsked) {
        checkCertAsked = true;
        const fp = fingerprintVan(f.body?.error);
        if (fp === "") return mislukt(f);
        if (!(await ask.trustCertificate(fp))) return { ok: false, cancelled: true, message: "" };
        trusted = true;
        continue;
      }
      return mislukt(f);
    }
  }
  if (res === undefined) return mislukt({ status: 0, body: null });

  const naamGetrimd = values.naam.trim();
  const naam = naamGetrimd === "" ? res.node : naamGetrimd;
  try {
    const host = await api.create(buildLinkHostInput(url, naam, res.node, token, trusted));
    return { ok: true, host };
  } catch (e) {
    return mislukt(alsFout(e));
  }
}
