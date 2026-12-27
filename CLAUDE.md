# Regeln für dieses Repo

- Das Repo ist **öffentlich**: keine IP-Adressen, Schlüssel, echten Charakternamen oder Interna.
- `CHANGELOG.md` auf **Englisch**, neueste Version oben. Die Version steht an drei Stellen gleich: `tool/main.go` (`toolVersion`), `addon/Simline/Simline.toc`, `CHANGELOG.md`.
- Kleine Änderungen sammeln und gebündelt veröffentlichen.
- Ein neues Release legt der Besitzer auf GitHub an (Tag `vX.Y.Z`); der Workflow hängt `Simline.zip` an.
- `tool/embed/bundle.json.gz` sind die Vorlagen aus der WoWSims-Seite. `tool/proto` ist aus deren `.proto`-Dateien erzeugt, nicht von Hand ändern.
- WoWSims nutzt `runtime.NumCPU()`: Kerne nur über `--cpuset-cpus` begrenzen.
- Der Server darf nie einen Charakternamen brauchen, speichern oder loggen.

## Seit 0.4.0

- Ein Addon-Ordner: Ergebnisse stehen in `Simline/Results.lua` (`SimlineResults`), von Simline.exe oder von einer Begleit-App (`app = true`) geschrieben. Sets kommen als Tabelle Platz → Item oder als Liste mit `slot`; `Core.lua` macht beides gleich.
- Texte: Deutsch steht im Code (`L["…"]`), Englisch in `Locale.lua`. Neue Texte dort nachtragen.
- `tool/source.go`: Server holt Aufträge von einer Webseite (`/api/simline/worker/next|{id}/progress|{id}/result`). Nichts davon speichern oder mit Namen loggen.
- Release-Dateien: `Simline.zip`, `SimlineAddon.zip` + `.sha256` (Installer verlassen sich auf diese Namen und auf `## Version` in der TOC).
- `tool/scenes.go` (0.5.0): Dungeon-Boss und Dungeon-Cleave zu jeder simulierten Skillung („Überleben“ nur auf Wunsch), startet vom Raid-Set und braucht rund 60 % mehr Zeit. Ergebnisse unter `scenes.boss|pack` im Profil, das Profil selbst bleibt der Raid-Boss. Stufe, Rüstung und Schaden der Gegner sind eigene Annahmen.
- Seit 0.6.0 schreibt das Addon `SimlineDB.export` nur noch bei Klick auf „Simulieren“ (`ns.Request`), mit `n` (Klick), `want` (Skillungen), `fights` (raid, boss, pack). Der erste gewählte Kampf ist das Profil selbst (`fight`), weitere stehen in `scenes`. `want` im Ergebnis = `Skillungen|Kämpfe`, daran erkennt das Addon, ob der Klick erledigt ist.
- `addon/Simline/Specs.lua` muss zu den Profilen in `bundle.json.gz` passen (Test prüft das).
- Buffs (0.7.0): `tool/buffs.go` und `addon/Simline/Buffs.lua` haben dieselben Schlüssel (Test prüft das). Im Export `rb` (Raid, leer = Vorlage von WoWSims) und `db` (Dungeon), `none` = keine. `want` im Ergebnis hängt beide an. Schwächungszauber für einzelne Ziele zählen beim Cleave nicht.
- Set-Vorschläge (0.8.0): `tool/setups.go`, Ergebnis `setups` je Kampf; höchstens 3 fehlende Teile, für Dungeons nur bis Qualität selten. `v` im Export hochzählen, wenn die Sim etwas Neues kann, sonst kommt das alte Ergebnis zurück.
- Neu laden: WoW Forever blockt `ReloadUI()` aus Addons, auch nach einem Klick (`ADDON_ACTION_BLOCKED Reload()`). Darum `ReloadButton`/`Cover` in `Window.lua`: ein `SecureActionButtonTemplate` mit `/reload` liegt beim Überfahren genau über unserem Knopf, `PreClick` schreibt vorher den Auftrag. Nie `ReloadUI()` benutzen und den sicheren Knopf nie in unser Fenster hängen (sonst lässt es sich im Kampf nicht öffnen).
- Übersicht auf der Serverseite (0.8.2): `tool/activity.go`, `GET /api/activity`. Nur im Arbeitsspeicher, höchstens 30 Einträge, nie Namen, Items oder Ergebnisse (die Datenschutzerklärung der Webseite sagt, dass der Rechner nichts dauerhaft speichert).
- Hinweis „sollte fertig sein“ (0.9.0): einmal je Klick, Zeitpunkt aus `ns.DoneAt()`; `took` (Sekunden) im Ergebnis bringt dem Addon bei, wie schnell der Rechner ist (`SimlineDB.pace`). Lieber zu spät als zu früh.
- `talents` je Skillung im Ergebnis und `ic` (Symbol und Qualität der Items) im Export (0.9.0) sind nur für den Verlauf auf der Seite; `ic` zählt nicht zur Signatur.
