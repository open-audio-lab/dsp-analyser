// Zahlen, Einheiten und Zeiten als Anzeigetext.
import type { Bereich } from './module';

const zahl = new Intl.NumberFormat('de-DE', { maximumFractionDigits: 20 });
const kurz = new Intl.NumberFormat('de-DE', { maximumFractionDigits: 1 });

// Die Einheit 1 kennzeichnet einen Wert ohne Einheit.
const einheiten: Record<string, string> = { frames: 'Frames', '1': '' };

export const ganz = (wert: number): string => zahl.format(wert);

export const einheitstext = (einheit: string | null): string => (einheit === null ? '' : (einheiten[einheit] ?? einheit));

export function mitEinheit(wert: number | string, einheit: string): string {
  const text = typeof wert === 'number' ? zahl.format(wert) : wert;
  return `${text} ${einheitstext(einheit)}`.trimEnd();
}

export function bereichstext({ minimum, maximum }: Bereich, einheit = '1'): string {
  const text = minimum === maximum ? zahl.format(minimum) : `${zahl.format(minimum)} bis ${zahl.format(maximum)}`;
  return mitEinheit(text, einheit);
}

export function groesse(bytes: number): string {
  const stufen = ['KiB', 'MiB', 'GiB'];
  let [wert, einheit] = [bytes, 'Bytes'];
  for (const stufe of stufen) {
    if (wert < 1024) break;
    [wert, einheit] = [wert / 1024, stufe];
  }
  return `${kurz.format(wert)} ${einheit}`;
}

const nachkomma = (stellen: number): Intl.NumberFormat =>
  new Intl.NumberFormat('de-DE', { minimumFractionDigits: stellen, maximumFractionDigits: stellen });

const sekunden = nachkomma(3);
const genau = nachkomma(5);

// dauer nennt ab einer Minute auch Stunden und Minuten.
export function dauer(frames: number, rate: number): string {
  const s = frames / rate;
  if (s < 60) return `${sekunden.format(s)} s`;
  const rund = Math.round(s);
  const zwei = (n: number): string => String(n).padStart(2, '0');
  const [stunden, minuten] = [Math.floor(rund / 3600), Math.floor(rund / 60) % 60];
  return stunden > 0 ? `${stunden}:${zwei(minuten)}:${zwei(rund % 60)} h` : `${minuten}:${zwei(rund % 60)} min`;
}

export const zeitpunkt = (frame: number, rate: number): string => genau.format(frame / rate);

const messwertformen: Record<string, Intl.NumberFormat> = { dBFS: nachkomma(5) };
const ueblich = nachkomma(6);
const klein = new Intl.NumberFormat('de-DE', { notation: 'scientific', maximumSignificantDigits: 4 });

// messwert zeigt einen Wert ungleich null nie als null.
export function messwert(wert: number, einheit: string | null): string {
  if (wert !== 0 && Math.abs(wert) < 1e-5) return klein.format(wert);
  return ((einheit !== null && messwertformen[einheit]) || ueblich).format(wert);
}
