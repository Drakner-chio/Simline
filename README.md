<img src="docs/logo/simline.png" width="96" alt="">

# Simline

*Finds the best gear sets of your WoW Forever characters by simming what is in their bags and bank with [WoWSims](https://github.com/wowsims/forever). An addon, a Windows program and an optional server that does the computing. The addon speaks English and German, the rest German.*

Simline sucht aus allem, was dein Charakter besitzt, das beste Set für jede Skillung und zieht es auf Wunsch an.

| Teil | Aufgabe |
|---|---|
| `addon/Simline` | schreibt Ausrüstung, Taschen, Bank und Talente auf, zeigt die Ergebnisse (`/simline`), zieht Sets an |
| `tool` | `Simline.exe` für den PC und derselbe Code als Server |

- **Simuliert:** alle Schadens- und Tank-Skillungen auf Stufe 60.
- **Geschätzt nach Stat-Gewichten:** Heiler und Charaktere unter 60. WoWSims kann beides nicht. Effekte und Setboni zählen dabei nicht mit.

Einrichten auf dem PC: [docs/LIESMICH.txt](docs/LIESMICH.txt)

## Server (Docker)

Der Server rechnet einen Auftrag nach dem anderen und nutzt dafür alle Threads, die er sieht. Er holt sich WoWSims selbst aus dessen Releases, prüft die Prüfsumme und hält es aktuell. Webseite und Schnittstelle liegen auf Port 3345.

```sh
mkdir -p /mnt/user/appdata/simline && chown 99:100 /mnt/user/appdata/simline
docker run -d --name simline --restart unless-stopped \
  --cpuset-cpus 8-19,28-39 \
  -p 3345:3345 -v /mnt/user/appdata/simline:/data \
  ghcr.io/drakner-chio/simline:latest
```

- **Kerne begrenzen nur mit `--cpuset-cpus`** (Unraid: CPU Pinning). WoWSims zählt die zugewiesenen Threads, eine Grenze mit `--cpus` sieht es nicht.
- `SIMLINE_SIMS` (freiwillig): wie viele Sims nebeneinander laufen. Ohne Angabe eine je 6 Threads.
- `SIMLINE_TOKEN` (freiwillig): Nur wer den Schlüssel kennt, darf Aufträge schicken.
- `SIMLINE_SOURCE` und `SIMLINE_SOURCE_KEY` (freiwillig): Adresse und Schlüssel einer Webseite, deren Aufträge der Server abholt. Eigene Aufträge gehen vor. Der Server muss dafür nicht aus dem Internet erreichbar sein.
- Der Server ist fürs Heimnetz gedacht. Nicht ungeschützt ins Internet stellen.
- Unraid-Vorlage: [unraid/simline.xml](unraid/simline.xml)

`Simline.exe` rechnet auf dem Server statt auf dem PC, wenn in `simline.json` steht:

```json
"server": "http://IP-DES-SERVERS:3345"
```

Charaktername und Realm bleiben dabei auf dem PC. Der Server bekommt nur Items, Talente, Klasse, Volk, Stufe und Berufe.

### Schnittstelle

| | |
|---|---|
| `POST /api/jobs` | `{"export": "SIMLINE1;…", "fast": true, "ownOnly": false, "profiles": []}` → Auftrag mit `id` |
| `GET /api/jobs/{id}` | `state` (`waiting`, `running`, `done`, `error`), Fortschritt, Ergebnisse, `block` für `Results.lua` |
| `GET /api/status` | Version, Threads, Warteschlange |

Mit Schlüssel: `Authorization: Bearer …`. Gleiche Aufträge werden nur einmal gerechnet.

## Entwickeln

```sh
cd tool && go test . && go build .
python3 tests/test_addon.py addon tests/fixture   # braucht: pip install lupa
./package.sh                                      # dist/Simline.zip
```

Lizenz: MIT. Fremde Teile: [THIRD_PARTY.md](THIRD_PARTY.md). Fanprojekt, nicht mit Blizzard Entertainment verbunden.
