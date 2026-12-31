// Das Sitzungstoken liegt im Speicher des Tabs und übersteht das Neuladen (SPEC-067). Sperrt der
// Browser diesen Speicher, gilt der Zugang bis zum Neuladen.
const schluessel = 'dsp-analyser-token';

export function leseToken(): string | null {
  try {
    return sessionStorage.getItem(schluessel);
  } catch {
    return null;
  }
}

export function merkeToken(token: string): void {
  try {
    sessionStorage.setItem(schluessel, token);
  } catch {
    // Das Token bleibt in der Ansicht.
  }
}

export function vergissToken(): void {
  try {
    sessionStorage.removeItem(schluessel);
  } catch {
    // Ohne Speicher ist nichts zu entfernen.
  }
}
