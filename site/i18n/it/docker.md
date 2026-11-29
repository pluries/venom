---
translates: docker
title: Immagine Docker
description: Come eseguire venom da un'immagine Docker.
fingerprint: 2a582d8f313a62df7f52aa3c1d0c781d3e9055563c3341da4603d4c31d0b18ed
drafted_by: claude
drafted_on: 2026-11-28
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-11-28
reviewed_fingerprint: 2a582d8f313a62df7f52aa3c1d0c781d3e9055563c3341da4603d4c31d0b18ed
---
# Immagine Docker {#docker-image}

Invece di installare (e aggiornare) Venom in locale, puoi avviarlo come immagine Docker con i comandi seguenti.
L'immagine di questo fork è `ghcr.io/pluries/venom`.

Supponendo che le tue testsuite siano nella cartella `./tests` della directory corrente e che la tua libreria di test sia in `./tests/lib`, i risultati saranno disponibili nella cartella `results`.

```bash
$ mkdir -p results
$ docker run --mount type=bind,source=$(pwd)/tests,target=/workdir/tests --mount type=bind,source=$(pwd)/results,target=/workdir/results ghcr.io/pluries/venom:latest
```

Ogni release ha anche un proprio tag di immagine, ad esempio `ghcr.io/pluries/venom:v1.5.0-pluries.1`. Usa un tag di release in una pipeline, così l'immagine non cambia sotto i tuoi piedi.

L'immagine gira come root di proposito. Le cartelle `tests` e `results` sono montate dalla vostra macchina (bind mount), e un utente senza diritti di root non potrebbe scrivere in una cartella che non gli appartiene.
