# Testdateien

`referenz.wav` ist die Referenzdatei aus `SPEC-050`. Geschrieben hat sie das Modul `wave` der Standardbibliothek von
Python, nicht der Go-Code dieses Repos.

```python
w = wave.open("referenz.wav", "wb")
w.setnchannels(1)
w.setsampwidth(2)
w.setframerate(48000)
w.writeframes(struct.pack("<1025h", *([-16384, 0, 16384, 0] * 256 + [0])))
w.close()
```
