---
translates: examples
title: Beispiele
description: Zwei lauffähige Beispiele einer ersten Venom-Pluries-Suite: eine HTTP-API und ein gRPC-Dienst.
fingerprint: c368a4530c7e868bc76a3aa3c2c5fbb717ab66100a9bc375fe48d5bd7f42fcd7
drafted_by: claude
drafted_on: 2026-11-28
status: machine-drafted
---
Zwei kleine Beispiele zeigen, wie eine erste Venom-Pluries-Suite aussieht. Jedes ist ein eigenes Go-Modul mit dem zu testenden Dienst, einer ersten Suite und einer README, die erklärt, wie man es ausführt. Die Daten sind erfunden.

## Eine HTTP-API {#an-http-api}

Eine winzige HTTP-API mit zwei Endpunkten und ohne Datenbank. `GET /health` antwortet mit 200 und dem Status ok. `GET /items` braucht ein Bearer-Token und antwortet mit einer Liste aus zwei Einträgen, ohne das Token mit 401. Die Suite erhält Adresse und Token als Variablen, deklariert das Token unter `secrets:`, damit Berichte es verbergen, und benutzt nur lesende Aufrufe. Die Datei `.venomrc` schaltet `strict_variables` ein, ein Tippfehler in einem Variablennamen lässt den Schritt also fehlschlagen.

Starten Sie es im Ordner des Beispiels. [Das Beispiel auf GitHub öffnen](https://github.com/pluries/venom/tree/master/examples/http-api).

```bash
$ go run .
$ export VENOM_VAR_token=sample-token
$ venom run tests/venom/first.yml --var base_url=http://127.0.0.1:8080
```

Das Token ist ein erfundener Wert für das Beispiel. Schreiben Sie nie echte Zugangsdaten in eine Suite.

## Ein gRPC-Dienst {#a-grpc-service}

Ein winziger gRPC-Server, der den Standard-Gesundheitsdienst `grpc.health.v1.Health` mit eingeschalteter Reflection anbietet. Der grpc-Executor erreicht einen Server über Reflection, der Server muss sie also aktiviert haben. Der erste Test prüft, dass `Check` mit leerem Dienstnamen `SERVING` antwortet, der zweite, dass ein unbekannter Dienstname den Status `NotFound` liefert.

Starten Sie es im Ordner des Beispiels. [Das Beispiel auf GitHub öffnen](https://github.com/pluries/venom/tree/master/examples/grpc-service).

```bash
$ go run .
$ venom run tests/venom/first.yml --var grpc_address=127.0.0.1:50051
```

## In Ihrem eigenen Projekt einrichten {#set-it-up-in-your-own-project}

Damit Claude Code eine erste Suite wie diese für Ihren eigenen Dienst schreibt, installieren Sie den Skill `venom-pluries`. Die Seite [Aus Claude Code nutzen](skill.html) zeigt, wie.
