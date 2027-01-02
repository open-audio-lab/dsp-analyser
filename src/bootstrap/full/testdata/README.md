# Testdateien

Diese WAV-Dateien messen der Go-Test `testdateien_test.go` und der Browsertest. Von Hand lassen sie sich ebenso über
„Datei auswählen“ in der Web-Oberfläche messen. Alle haben 48 kHz. Die Fenster umfassen in der Vorgabe 1024 Frames.

| Datei | Inhalt | Erwartetes Ergebnis | SHA-256 |
|---|---|---|---|
| `referenz.wav` | Mono, 16 Bit, 1025 Frames, 256-mal (−16384, 0, 16384, 0) und ein Frame Stille, Referenzdatei aus `SPEC-050` | Fenster 1: RMS 0,353553 FS, Spitzenwert 0,5 FS, −9,03090 dBFS. Fenster 2: Stille | `325e5ac7bacf3b916754546ab220d44811b022878e31d3112a8467c01c87f3bb` |
| `sinus-stereo.wav` | Stereo, 16 Bit, 98.304 Frames (2,048 s), hörbar: Kanal 0 mit 750 Hz und Spitze 0,5, Kanal 1 mit 1500 Hz und Spitze 0,25 | In allen 96 Fenstern Kanal 0: 0,353552 FS und −9,03093 dBFS, Kanal 1: 0,176776 FS und −15,05155 dBFS | `65a328229c7567adcf07589608ea2cc4f181bf2b617da780caaea312e219e61d` |
| `stille.wav` | Stereo, 16 Bit, 1024 Frames Stille | Beide Kanäle: 0 FS, Pegel „Nicht definiert: Stille“ | `b363609677a1ee4585b74bed6b125b998ba2e9fada81e2d5c110b47b372f6c3d` |
| `leer.wav` | Mono, 16 Bit, kein Frame | Vollständig, ohne Messwert | `531cd597b25052b4845ef2f3887dec2183240802a93b6e044960de8ba017caa0` |
| `abgeschnitten.wav` | Die ersten 1000 Bytes von `referenz.wav` | Abgelehnt, die Messung beginnt nicht | `22cafa852841725025c99a22c2462f249f0fcb5c6b245b8910b550914c4e3cb9` |
| `ungueltiger-wert.wav` | Mono, Float32, 8000 Frames mit 0,25, Frame 5000 ist keine Zahl (NaN) | Messung fehlgeschlagen bei Frame 5000, vier Fenster mit RMS 0,25 FS davor | `d6b3c28b7f92e76b19740255393bf09c6da2aab97077a8dbf90934df5a6cc9bd` |

Die Werte zu `sinus-stereo.wav` gelten für die auf 16 Bit gerundeten Samples. Ein idealer Sinus hätte 0,353553 und
0,176777 FS.

Die Dateien sind künstlich erzeugt und enthalten keine fremde Aufnahme. Geschrieben hat sie Python mit dem folgenden
Skript, nicht der Go-Code dieses Repos.

```python
import math, struct, wave

def pcm(name, kanaele, codes):
    with wave.open(name, "wb") as w:
        w.setnchannels(kanaele)
        w.setsampwidth(2)
        w.setframerate(48000)
        w.writeframes(struct.pack(f"<{len(codes)}h", *codes))

def sinus(i, hertz, spitze):
    return round(32768 * spitze * math.sin(2 * math.pi * hertz * i / 48000))

pcm("referenz.wav", 1, [-16384, 0, 16384, 0] * 256 + [0])
pcm("sinus-stereo.wav", 2, [c for i in range(98304) for c in (sinus(i, 750, 0.5), sinus(i, 1500, 0.25))])
pcm("stille.wav", 2, [0] * 2048)
pcm("leer.wav", 1, [])
with open("referenz.wav", "rb") as quelle, open("abgeschnitten.wav", "wb") as ziel:
    ziel.write(quelle.read(1000))

werte = [0.25] * 8000
werte[5000] = math.nan
daten = struct.pack("<8000f", *werte)
with open("ungueltiger-wert.wav", "wb") as ziel:
    ziel.write(struct.pack("<4sI4s4sIHHIIHH4sI", b"RIFF", 36 + len(daten), b"WAVE", b"fmt ", 16, 3, 1,
                           48000, 192000, 4, 32, b"data", len(daten)) + daten)
```
