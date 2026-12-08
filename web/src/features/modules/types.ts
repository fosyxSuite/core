export type ModuleView = {
  naam: string;
  versie: string;
  beschrijving: string;
  edities: string[];
  afhankelijkheden: string[];
  mvp_klaar: boolean;
  geinstalleerd: boolean;
  installeerbaar: boolean;
  reden?: string;
  ontbrekend: string[];
  installatievolgorde: string[];
};
export type ModulePage = { items: ModuleView[]; total: number };
export type LogLine = { tijd: string; stap: string; niveau: string; tekst: string };
export type InstallView = {
  id: number;
  module: string;
  versie: string;
  host: number;
  status: string;
  stap: string;
  voortgang: number;
  log: LogLine[];
};
export type InstallStarted = { id: number; status: string; bestaand: boolean };
export type HostOption = { id: number; naam: string };
export type ApiErrorBody = { error?: string; code?: string };

/** Weergavestatus van een modulekaart. */
export type ModuleStatus = "niet" | "bezig" | "geinstalleerd" | "mislukt" | "binnenkort";

/** Besluit over de installatieknop. */
export type InstallDecision = { enabled: boolean; label: string; hint: string };
