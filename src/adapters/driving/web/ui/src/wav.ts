// Angaben aus dem Kopf einer WAV-Datei für die Vorschau. Über die Zulassung entscheidet allein das Programm.

export interface Medienangaben {
  format: string;
  kanaele: number;
  rate: number;
  // null, wenn der Kopf keine zur Datei passende Länge nennt.
  frames: number | null;
}

// So viele Abschnitte liest die Vorschau höchstens.
const hoechstens = 64;

// liesKopf liefert null, wenn die Datei kein lesbarer WAV-Kopf ist.
export async function liesKopf(datei: Blob): Promise<Medienangaben | null> {
  const lies = async (ab: number, laenge: number): Promise<DataView> =>
    new DataView(await datei.slice(ab, ab + laenge).arrayBuffer());
  const kennung = (sicht: DataView, ab: number): string =>
    String.fromCharCode(...[0, 1, 2, 3].map((i) => sicht.getUint8(ab + i)));

  try {
    const anfang = await lies(0, 12);
    if (kennung(anfang, 0) !== 'RIFF' || kennung(anfang, 8) !== 'WAVE') return null;
    let format: DataView | null = null;
    let ab = 12;
    for (let i = 0; i < hoechstens; i++) {
      const kopf = await lies(ab, 8);
      const [name, laenge] = [kennung(kopf, 0), kopf.getUint32(4, true)];
      if (name === 'fmt ') format = await lies(ab + 8, Math.min(laenge, 40));
      if (name === 'data') return format === null ? null : beschreibe(format, laenge, datei.size - ab - 8);
      ab += 8 + laenge + (laenge % 2);
    }
  } catch {
    // Die Datei endet im Kopf oder ist nicht lesbar.
  }
  return null;
}

function beschreibe(format: DataView, laenge: number, vorhanden: number): Medienangaben | null {
  const erweitert = format.getUint16(0, true) === 0xfffe;
  const code = format.getUint16(erweitert ? 24 : 0, true);
  const [kanaele, rate, framegroesse] = [format.getUint16(2, true), format.getUint32(4, true), format.getUint16(12, true)];
  const art = { 1: 'PCM', 3: 'Float' }[code];
  if (art === undefined || kanaele === 0 || rate === 0 || framegroesse === 0) return null;
  const passt = laenge <= vorhanden && laenge % framegroesse === 0;
  return {
    format: `WAV, ${art} ${format.getUint16(14, true)} Bit`,
    kanaele,
    rate,
    frames: passt ? laenge / framegroesse : null,
  };
}
