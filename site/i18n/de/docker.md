---
translates: docker
title: Docker-Image
description: So führen Sie venom aus einem Docker-Image aus.
fingerprint: 2a582d8f313a62df7f52aa3c1d0c781d3e9055563c3341da4603d4c31d0b18ed
drafted_by: claude
drafted_on: 2026-11-28
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-11-28
reviewed_fingerprint: 2a582d8f313a62df7f52aa3c1d0c781d3e9055563c3341da4603d4c31d0b18ed
---
# Docker-Image {#docker-image}

Statt Venom lokal zu installieren (und zu aktualisieren), können Sie es mit den folgenden Befehlen als Docker-Image starten.
Das Image dieses Forks heißt `ghcr.io/pluries/venom`.

Angenommen, Ihre Testsuites liegen im Verzeichnis `./tests` Ihres aktuellen Verzeichnisses und Ihre Testbibliothek unter `./tests/lib`, dann stehen die Ergebnisse im Verzeichnis `results` bereit.

```bash
$ mkdir -p results
$ docker run --mount type=bind,source=$(pwd)/tests,target=/workdir/tests --mount type=bind,source=$(pwd)/results,target=/workdir/results ghcr.io/pluries/venom:latest
```

Jedes Release hat außerdem ein eigenes Image-Tag, zum Beispiel `ghcr.io/pluries/venom:v1.5.0-pluries.1`. Verwenden Sie in einer Pipeline ein Release-Tag, damit sich das Image nicht unter Ihnen ändert.

Das Image läuft absichtlich als root. Die Ordner `tests` und `results` werden von Ihrem Rechner eingebunden (bind mount), und ein Benutzer ohne root-Rechte könnte nicht in einen Ordner schreiben, der ihm nicht gehört.
