---
translates: examples
title: Beispiele
description: Lauffähige Beispiele für Venom-Pluries-Suiten: eine HTTP-API, ein gRPC-Dienst, ein Web-Rezept und ein Mobil-Rezept.
fingerprint: 32255f72fe5fccb81ce8d535b0b1fbf44d2962758cc8c676adb80982ecaf6683
drafted_by: claude
drafted_on: 2026-12-10
status: machine-drafted
---
Kleine Beispiele zeigen, wie Venom-Pluries-Suiten aussehen: eine erste Suite für eine HTTP-API und für einen gRPC-Dienst sowie ein Rezept für eine Webseite und für eine mobile App. Jedes ist ein eigener Ordner mit einer README, die erklärt, wie man es ausführt. Die Daten sind erfunden.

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

## Ein Web-Rezept {#a-web-recipe}

Eine winzige Webseite mit einer Überschrift, einem Eingabefeld, einer Schaltfläche Add und einer Liste, ihre vier Szenarien in einer Spec und ein Rezept, das sie mit dem Executor `web` beweist, der auf Playwright läuft. Jeder Testfall beginnt mit der Kennung seines Szenarios. Die Elemente werden über eine Test-Kennung gefunden, und die Adresse der Seite ist eine Variable. Sie brauchen Go und einen Playwright-Browser, einmal pro Maschine installiert. [Das Beispiel auf GitHub öffnen](https://github.com/pluries/venom/tree/master/examples/web-recipe).

```bash
$ go run .
$ venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081
$ venom recipe check --specs-dir specs --coverage items-page tests/venom
```

Der Lauf dauerte auf einer Maschine etwa 7 Sekunden. Um zu beweisen, dass das Rezept fehlschlagen kann, ändern Sie in einer Kopie einen erwarteten Wert und führen die Kopie aus; die README erklärt wie. Die Prüfung listet jedes Szenario als bewiesen.

## Ein Mobil-Rezept {#a-mobile-recipe}

Das Rezept der Flutter-Zähler-App, mit seinen zwei Szenarien und Variablenbeispielen für Android und iOS. Der Executor `mobile` steuert die App über einen Appium-3-Server. Sie stellen den Server, das Gerät und für einen iOS-Simulator einen per SSH erreichten Mac bereit; venom installiert und startet nichts davon. [Das Beispiel auf GitHub öffnen](https://github.com/pluries/venom/tree/master/examples/mobile-recipe).

```bash
$ venom recipe check --specs-dir specs --coverage counter-app tests/venom
$ venom run --var-from-file ios.vars.yml tests/venom/counter.yml
```

Die Prüfung braucht kein Gerät. Das Rezept lief am 2026-11-18 auf iOS 26.5 und Android 14 und wurde für dieses Beispiel nicht erneut ausgeführt.

## In Ihrem eigenen Projekt einrichten {#set-it-up-in-your-own-project}

Damit Claude Code eine erste Suite wie diese für Ihren eigenen Dienst schreibt, installieren Sie den Skill `venom-pluries`. Die Seite [Aus Claude Code nutzen](skill.html) zeigt, wie. Claude Code kann außerdem ein neues Feature in der laufenden Anwendung prüfen und die Prüfung als Rezept behalten: siehe dieselbe Seite.
