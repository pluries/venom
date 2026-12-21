---
translates: examples
title: Beispiele
description: Lauffähige Beispiele für Venom-Pluries-Suiten: eine HTTP-API, ein gRPC-Dienst, ein Web-Rezept, ein Rezept für eine Angular-App und ein Mobil-Rezept.
fingerprint: 42393b5e50e93ddfb2e66f1baa7d0e47f2d0e0f8276ddbd84197d66881261982
drafted_by: claude
drafted_on: 2026-12-17
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-21
reviewed_fingerprint: 42393b5e50e93ddfb2e66f1baa7d0e47f2d0e0f8276ddbd84197d66881261982
---
Kleine Beispiele zeigen, wie Venom-Pluries-Suiten aussehen: eine erste Suite für eine HTTP-API und für einen gRPC-Dienst sowie ein Rezept für eine Webseite, für eine Angular-Single-Page-App und für eine mobile App. Jedes ist ein eigener Ordner mit einer README, die erklärt, wie man es ausführt. Die Daten sind erfunden.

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

## Eine Angular-App {#an-angular-app}

Eine kleine Angular-Single-Page-App mit zwei Routen und einer Aufgabenliste, die nach dem Öffnen der Seite eintrifft, ihre sechs Szenarien in einer Spec und ein Rezept, das sie beweist. Der Inhalt wird im Browser gezeichnet, daher wartet das Rezept mit `waitFor` auf die Daten, findet Elemente über Rolle, zugänglichen Namen und Test-Kennung, folgt dem Router der App, prüft Adresse und Titel und geht in der Historie zurück. Sie brauchen Node 22.22.3 oder neuer, wie es die Angular-22-Befehlszeile verlangt, und einen Playwright-Browser. [Das Beispiel auf GitHub öffnen](https://github.com/pluries/venom/tree/master/examples/angular-recipe).

```bash
$ npm install
$ npx ng serve
$ venom run tests/venom/tasks-app.yml --var appUrl=http://127.0.0.1:4200
$ venom recipe check --specs-dir specs --coverage tasks-app tests/venom
```

Jeder der sechs Fälle ist an seiner eigenen negativen Kontrolle gescheitert, und die Prüfung listet jedes Szenario als bewiesen. Die README sagt, was ausgeführt wurde und an welchem Datum.

## Ein Mobil-Rezept {#a-mobile-recipe}

Das Rezept der Flutter-Zähler-App, mit seinen zwei Szenarien und Variablenbeispielen für Android und iOS. Der Executor `mobile` steuert die App über einen Appium-3-Server. Sie stellen den Server, das Gerät und für einen iOS-Simulator einen per SSH erreichten Mac bereit; venom installiert und startet nichts davon. [Das Beispiel auf GitHub öffnen](https://github.com/pluries/venom/tree/master/examples/mobile-recipe).

```bash
$ venom recipe check --specs-dir specs --coverage counter-app tests/venom
$ venom run --var-from-file ios.vars.yml tests/venom/counter.yml
```

Die Prüfung braucht kein Gerät. Das Rezept lief am 2026-11-18 auf iOS 26.5 und Android 14 und wurde am 2026-12-13 für dieses Beispiel erneut ausgeführt, auf einem Android-14-Emulator und einem iOS-26.5-Simulator: Beide Fälle bestanden. Die App wurde von Hand auf dem Gerät installiert, daher wurde das eigene Kopieren der App durch den Executor über `mobile.ssh` nicht geprüft.

Der Bericht dieses Laufs, mit geöffnetem Attachments-Tab eines Schritts (die View-Hierarchie des Bildschirms und ein Bild des Geräts):

![Der HTML-Bericht des Mobile-Rezepts: der Attachments-Tab eines Schritts, mit der View-Hierarchie und einem Bild des Geräts](../../examples/mobile-recipe/report.png)

Das Beispiel hat außerdem eine zweite App, eine kleine Notizliste: eine Add-Schaltfläche, einen Zähler sowie an jeder Notiz einen Erledigt-Schalter und eine Löschen-Schaltfläche, mit einer Spezifikation und einem Rezept aus fünf Fällen (`US2-AS1` bis `US2-AS5`). Am 2026-12-17 lief das Rezept auf einem Android-14-Emulator und einem iOS-26.5-Simulator durch, und fünf negative Kontrollen je Plattform schlugen jeweils an ihrem eigenen Fall fehl. Die App hat absichtlich kein Textfeld: Flutter zeigt Android ein Textfeld als Hinweis (hint) und nicht als Accessibility-ID, das Rezept kann es also nicht finden. Für dieses Rezept wurde kein Berichtsbild erstellt, und die App wurde von Hand installiert.

## Der HTML-Bericht {#the-html-report}

Venom kann sein Ergebnis in eine einzige HTML-Datei schreiben. Hängen Sie `--html-report --output-dir results` an den Startbefehl an und öffnen Sie `results/test_results.html` in einem Browser: links die Suiten, daneben die Fälle mit ihrem Ergebnis und die Reiter jedes Schritts. Eine einzelne Datei lässt sich leicht an Kollegen schicken oder mit einem Build aufbewahren. Die Hilfe von `--format` führt ihn nicht auf, und `--format html` wird abgelehnt: Der Bericht hat einen eigenen Schalter.

```bash
$ venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081 --html-report --output-dir results
```

![Der HTML-Bericht des Web-Rezepts: vier Fälle, alle bestanden](../../examples/web-recipe/report.png)

Das ist der Bericht des Web-Rezepts oben, aufgenommen am 2026-12-11 aus einem neutralen Ordner.

## In Ihrem eigenen Projekt einrichten {#set-it-up-in-your-own-project}

Damit Claude Code eine erste Suite wie diese für Ihren eigenen Dienst schreibt, installieren Sie den Skill `venom-pluries`. Die Seite [Aus Claude Code nutzen](skill.html) zeigt, wie. Claude Code kann außerdem ein neues Feature in der laufenden Anwendung prüfen und die Prüfung als Rezept behalten: siehe dieselbe Seite.
