# Regeln für dieses Repo

- Das Repo ist **öffentlich**: keine IP-Adressen, Schlüssel, echten Charakternamen oder Interna.
- `CHANGELOG.md` auf **Englisch**, neueste Version oben. Die Version steht an drei Stellen gleich: `tool/main.go` (`toolVersion`), `addon/Simline/Simline.toc`, `CHANGELOG.md`.
- Kleine Änderungen sammeln und gebündelt veröffentlichen.
- Ein neues Release legt der Besitzer auf GitHub an (Tag `vX.Y.Z`); der Workflow hängt `Simline.zip` an.
- `tool/embed/bundle.json.gz` sind die Vorlagen aus der WoWSims-Seite. `tool/proto` ist aus deren `.proto`-Dateien erzeugt, nicht von Hand ändern.
- WoWSims nutzt `runtime.NumCPU()`: Kerne nur über `--cpuset-cpus` begrenzen.
- Der Server darf nie einen Charakternamen brauchen, speichern oder loggen.
