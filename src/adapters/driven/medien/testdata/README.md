# Testdateien

Die fünf Dateien hat ffmpeg 6.1.1 aus denselben Samples in 16-Bit-PCM geschrieben, Stereo mit 44,1 kHz und 301 Frames.
Sample `i` in Kanal `k` hat den Code `(i · 257 + k · 7919) mod 65536 − 32768`. Der Aufruf je Datei war:

```text
ffmpeg -f s16le -ar 44100 -ac 2 -i roh.s16 -c:a pcm_<Format> ffmpeg-<Format>.wav
```

| Datei | Format im Container | Zusätzliche Abschnitte |
|---|---|---|
| `ffmpeg-s16le.wav` | PCM, 16 Bit | `LIST` |
| `ffmpeg-s24le.wav` | Extensible, PCM, 24 Bit | `LIST` |
| `ffmpeg-s32le.wav` | Extensible, PCM, 32 Bit | `LIST` |
| `ffmpeg-f32le.wav` | Extensible, Float32 | `fact`, `LIST` |
| `ffmpeg-pipe-s24le.wav` | wie `ffmpeg-s24le.wav`, mit `-f wav pipe:1` in eine Pipe geschrieben, beide Größen 0xFFFFFFFF | `LIST` |
