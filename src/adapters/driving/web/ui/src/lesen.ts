// Lesen von JSON-Werten unbekannter Form. null heißt, dass der Wert nicht die erwartete Form hat.

export type Roh = Record<string, unknown>;

export const alsObjekt = (wert: unknown): Roh | null =>
  typeof wert === 'object' && wert !== null && !Array.isArray(wert) ? (wert as Roh) : null;

export const alsText = (wert: unknown): string | null => (typeof wert === 'string' && wert !== '' ? wert : null);

// alsListe liefert null, wenn ein Eintrag nicht lesbar ist.
export function alsListe<T>(wert: unknown, lies: (eintrag: unknown) => T | null): T[] | null {
  if (!Array.isArray(wert)) return null;
  const liste: T[] = [];
  for (const eintrag of wert) {
    const gelesen = lies(eintrag);
    if (gelesen === null) return null;
    liste.push(gelesen);
  }
  return liste;
}
