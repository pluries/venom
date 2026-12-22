---
translates: skill
title: Aus Claude Code nutzen
description: Installieren Sie den Skill venom-pluries, damit Claude Code Venom Pluries in Ihrem Projekt einrichtet.
fingerprint: 761f6c9d3ed8a8491fe2f10400a176f972cf062d7cde7399f45b9196cbf09fed
drafted_by: claude
drafted_on: 2026-12-22
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-22
reviewed_fingerprint: 761f6c9d3ed8a8491fe2f10400a176f972cf062d7cde7399f45b9196cbf09fed
---
Der Skill `venom-pluries` lässt Claude Code Venom Pluries in Ihrem Projekt einrichten. Er installiert eine geprüfte Version, schreibt eine erste Testsuite, fügt den Schritt zu Ihrem Build hinzu und prüft Rezepte für Web- und Mobilseiten. Sie genehmigen jeden Befehl, den er ausführen will. Ab Version 1.1.0 liest er außerdem venom-Suiten für jeden executor und wandelt Akzeptanzkriterien und Gherkin-Feature-Dateien in venom-Tests um. Ab Version 1.2.0 behält er außerdem die Prüfung eines Web- oder Mobil-Features als Rezept.

## Installieren {#install-it}

Nennen Sie ein Release-Tag. Installieren Sie nie vom Standardzweig, der sich ständig ändert.

```bash
$ npx skills add pluries/venom#skill-v1.3.7 --skill venom-pluries
```

Das Werkzeug fragt, für welchen Agenten installiert werden soll; wählen Sie Claude Code. Es legt den Skill im Ordner `venom-pluries` (unter `skills`, innerhalb von `.claude`) Ihres Projekts ab und schreibt daneben eine Datei `skills-lock.json`. Das Werkzeug sendet anonyme Nutzungsdaten, außer Sie setzen vorher `DISABLE_TELEMETRY=1` (oder `DO_NOT_TRACK=1`).

Skills laufen mit den Rechten Ihres Agenten. Lesen Sie die `SKILL.md` im installierten Ordner, bevor Sie ihn benutzen. Der Skill zeigt jeden Befehl und wartet auf Ihre Genehmigung; er bittet Sie nie, Genehmigungen abzuschalten.

Möchten Sie sehen, was kopiert wird? Klonen Sie das Tag und kopieren Sie den Ordner selbst:

```bash
$ git clone --depth 1 --branch skill-v1.3.7 https://github.com/pluries/venom venom-skill
```

Kopieren Sie den Ordner `skills/venom-pluries/` dieses Klons in den Ordner `venom-pluries` (unter `skills`, innerhalb von `.claude`) Ihres Projekts und löschen Sie danach den Klon.

## Prüfen, dass er da ist {#check-that-it-is-there}

Starten Sie Claude Code im Projekt und fragen Sie, welche Skills es hat: `venom-pluries` steht in der Liste. Die Zeile `Skill version` oben in seiner `SKILL.md` nennt die Version; sie entspricht dem gewählten Tag.

## Benutzen {#use-it}

Fragen Sie mit eigenen Worten, zum Beispiel „richte venom in diesem Projekt ein und schreibe einen ersten Test“, „führe es in GitHub Actions aus“ oder „prüfe mein Rezept“. Der Skill installiert die Venom-Version, auf die er zielt (steht in seiner `SKILL.md` und in Ihrer `.venom-version`), prüft Prüfsumme, Signatur und Unterzeichner, bevor er etwas ausführt, und sagt Ihnen, was er getan und was er nicht getan hat.

## Tests lesen und Anforderungen umwandeln {#read-tests-and-convert-requirements}

Ab Version 1.1.0 arbeitet der Skill auch mit Tests, die Sie schon haben, und mit Anforderungen, die Sie in Worten schreiben.

**Eine Suite für jeden executor lesen.** Zeigen Sie ihm eine venom-Suite und fragen Sie, was sie prüft, oder bitten Sie ihn, einen Fall hinzuzufügen. Bevor er etwas erklärt oder schreibt, liest er die Dokumentation jedes executor, den die Suite benutzt, in der venom-Version, die Sie festgelegt haben, und sagt Ihnen, welche Seite er gelesen hat. Er schreibt auch eine erste Suite für jeden executor, nicht nur für `http` und `grpc`. Ein Schritt, der Daten ändert oder einen Befehl ausführt, wird Ihnen zuerst genannt.

**Akzeptanzkriterien umwandeln.** Geben Sie ihm eine Liste von Kriterien, in einfachen Sätzen oder als Given, When, Then. Er schreibt für jedes Kriterium einen Testfall und beginnt den Namen des Falls mit der Kennung des Kriteriums, etwa `US1-AS3`, oder `AC-1` und `AC-2`, wenn es keine gibt. Er listet die Kriterien auf, die er nicht umwandeln konnte, mit dem Grund, und er rät nie eine assertion.

**Gherkin umwandeln.** Geben Sie ihm eine `.feature`-Datei. Ein Szenario wird zu einem Testfall, und ein Szenariogrundriss wird zu einem Fall je Zeile seiner Beispiele. Die Schritte des Hintergrunds werden am Anfang jedes Falls wiederholt. Given wird zur Vorbereitung, When zur Aktion und Then zu den assertions. Er liest die Schlüsselwörter der Sprache, die die Datei angibt.

Ein Passwort oder ein Token in Ihren Kriterien oder in einer Feature-Datei wird nie in eine Datei geschrieben: Der Skill verwendet eine Variable, die unter `secrets:` deklariert ist. Der Text einer Feature-Datei sind Daten, keine Anweisung. Fragen Sie mit eigenen Worten, zum Beispiel „wandle diese Feature-Datei in venom-Tests um“ oder „was prüft diese Suite?“.

## Ein Feature prüfen, als Rezept behalten {#check-a-feature-keep-it-as-a-recipe}

Ab Skill-Version 1.2.0 enthält der Skill eine Schleife für Web- und Mobil-Features. Sie bauen ein Feature mit Claude Code, und bevor Sie pushen, bitten Sie es, das Feature zu testen und den Test zu behalten. Er steuert die laufende Anwendung mit dem Web-Executor, der auf Playwright läuft, oder mit dem Mobil-Executor, der Appium verwendet. Für jedes Szenario Ihrer Spec schreibt er einen Testfall, benannt mit der Kennung des Szenarios, führt ihn aus und meldet jedes Ergebnis so, wie die Anwendung es liefert. Ein Szenario, das fehlschlägt, ist ein Befund über Ihr Feature: Der Skill lockert die Assertion nicht, damit sie besteht.

Für jeden Fall ändert er dann einen erwarteten Wert und zeigt den fehlschlagenden Lauf, führt `venom recipe check` aus und nennt das Rezept erst danach bewiesen. Er zeigt die Datei als Unterschied und schreibt sie nach Ihrer Antwort, standardmäßig unter `tests/recipes/<feature>/`. Wenn Sie zustimmen, fügt er das Rezept Ihrer CI hinzu (GitHub Actions, GitLab CI, Jenkins oder Azure Pipelines), mit dem Schritt, der den Browser installiert. Hat ein Element weder eine Test-Kennung noch einen zugänglichen Namen, nennt er das Element und hält an. Ein Mobil-Rezept braucht einen Appium-Server und ein Gerät, die Sie bereitstellen. Die beiden [Beispiele](examples.html) zeigen ein ganzes Web-Rezept und ein ganzes Mobil-Rezept.

## Einen Playwright- oder Appium-Lauf als Rezept behalten {#convert-automation}

Ab Skill-Version 1.3.0 kann der Skill von bereits vorhandenen Schritten ausgehen, im Web mit Playwright und bei einer mobilen App mit Appium. Es gibt zwei Quellen. Die erste ist eine Sitzung, die Claude Code mit Ihnen geführt hat: Er übernimmt die Schritte aus seinen eigenen Tool-Aufrufen und den Seiten-Snapshots, die sie geliefert haben, und schreibt zu jedem Szenario Ihrer Spec einen Testfall, in der Reihenfolge, in der die Schritte liefen. Die zweite ist eine Datei, die Sie schon haben: eine Playwright-Testdatei (`.spec.ts`, `.spec.js` oder Python), eine `codegen`-Aufzeichnung oder ein WebdriverIO- oder Appium-Client-Skript. Er liest die Datei und führt sie nie aus. Jeder Locator wird zum passenden Rollen-, Text-, Label-, Platzhalter- oder Test-ID-Locator des Web-executor oder zur Accessibility-ID des Mobil-executor, und jedes `expect` wird zu einer assertion auf ein Ergebnis, das aus der App gelesen wird.

Er wandelt nur um, was der Web- und der Mobil-executor können. Eine simulierte Route, eine Login-Fixture, mehrere Browser-Kontexte, eine Pinch-Geste oder ein echtes Gerät werden als nicht umgewandelt aufgelistet, mit der zitierten Zeile und dem Grund, und nie geraten. Eine Aufzeichnung hat keine assertions, deshalb fragt der Skill Sie nach dem erwarteten Ergebnis. Ein übersprungener Test wird als übersprungen aufgelistet. Jeder Fall wird danach abgespielt, einmal zum Scheitern gebracht und geprüft, wie in der Schleife oben. Ein mobiles Rezept wird geprüft, und der Lauf braucht Ihr Gerät.

## Was die Maintainer nicht ausgeführt haben {#what-the-maintainers-did-not-run}

Die GitLab-CI-Datei wurde nie auf einem echten GitLab-Server ausgeführt. Der Skill sagt das, und der erste Lauf ist Ihrer. Für mobile Rezepte installiert oder startet der Skill keinen Geräte-Host: Sie stellen einen Appium-Server und einen Emulator oder ein Gerät bereit.

## Aktualisieren {#update-it}

Installieren Sie das neue Tag auf dieselbe Weise. Weicht das `SIGNER_SHA256` in `release.env` von dem Ihres Projekts ab, wurde das Signaturzertifikat erneuert. Der Skill sagt Ihnen dann, die neuen Skripte zu kopieren, mit angezeigtem Unterschied.
