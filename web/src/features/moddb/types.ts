/** Keuze in de dialoog: gelijk aan de query actie van de API. */
export type RemoveAction = "bewaren" | "verwijderen";

/** Detail van het event "moddb:removed". */
export type RemovedDetail = { naam: string; actie: RemoveAction };
