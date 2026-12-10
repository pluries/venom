---
translates: examples
title: Esempi
description: Esempi eseguibili di suite Venom Pluries: un'API HTTP, un servizio gRPC, una ricetta web e una ricetta mobile.
fingerprint: 32255f72fe5fccb81ce8d535b0b1fbf44d2962758cc8c676adb80982ecaf6683
drafted_by: claude
drafted_on: 2026-12-10
status: machine-drafted
---
Piccoli esempi mostrano come sono fatte le suite Venom Pluries: una prima suite per un'API HTTP e per un servizio gRPC, e una ricetta per una pagina web e per un'app mobile. Ognuno è una cartella a sé con un README che spiega come eseguirlo. I dati sono inventati.

## Un'API HTTP {#an-http-api}

Una minuscola API HTTP con due endpoint e senza database. `GET /health` risponde 200 e uno stato ok. `GET /items` richiede un token bearer e risponde con un elenco di due elementi, oppure 401 senza il token. La suite riceve l'indirizzo e il token come variabili, dichiara il token sotto `secrets:` perché i rapporti lo nascondano, e usa solo chiamate in lettura. Il file `.venomrc` attiva `strict_variables`, quindi un errore di battitura nel nome di una variabile fa fallire il passo.

Eseguitelo dalla cartella dell'esempio. [Aprire l'esempio su GitHub](https://github.com/pluries/venom/tree/master/examples/http-api).

```bash
$ go run .
$ export VENOM_VAR_token=sample-token
$ venom run tests/venom/first.yml --var base_url=http://127.0.0.1:8080
```

Il token è un valore inventato per l'esempio. Non scrivete mai una vera credenziale in una suite.

## Un servizio gRPC {#a-grpc-service}

Un minuscolo server gRPC che offre il servizio di salute standard `grpc.health.v1.Health` con la reflection attiva. L'executor grpc raggiunge un server tramite reflection, quindi il server deve averla abilitata. Il primo test verifica che `Check` con un nome di servizio vuoto risponda `SERVING`, e il secondo che un nome di servizio sconosciuto risponda con lo stato `NotFound`.

Eseguitelo dalla cartella dell'esempio. [Aprire l'esempio su GitHub](https://github.com/pluries/venom/tree/master/examples/grpc-service).

```bash
$ go run .
$ venom run tests/venom/first.yml --var grpc_address=127.0.0.1:50051
```

## Una ricetta web {#a-web-recipe}

Una minuscola pagina web con un titolo, un campo, un pulsante Add e un elenco, i suoi quattro scenari in una spec e una ricetta che li prova con l'executor `web`, che si basa su Playwright. Ogni caso di test inizia con l'id del suo scenario. Gli elementi si trovano con un id di test e l'indirizzo della pagina è una variabile. Servono Go e un browser Playwright, installato una volta per macchina. [Aprire l'esempio su GitHub](https://github.com/pluries/venom/tree/master/examples/web-recipe).

```bash
$ go run .
$ venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081
$ venom recipe check --specs-dir specs --coverage items-page tests/venom
```

L'esecuzione è durata circa 7 secondi su una macchina. Per provare che la ricetta può fallire, cambiate un valore atteso in una copia ed eseguite la copia; il README spiega come. Il controllo elenca ogni scenario come provato.

## Una ricetta mobile {#a-mobile-recipe}

La ricetta dell'app contatore Flutter, con i suoi due scenari e gli esempi di variabili per Android e iOS. L'executor `mobile` pilota l'app tramite un server Appium 3. Voi fornite il server, il dispositivo e, per un simulatore iOS, un Mac raggiunto via SSH; venom non installa né avvia nulla di tutto ciò. [Aprire l'esempio su GitHub](https://github.com/pluries/venom/tree/master/examples/mobile-recipe).

```bash
$ venom recipe check --specs-dir specs --coverage counter-app tests/venom
$ venom run --var-from-file ios.vars.yml tests/venom/counter.yml
```

Il controllo non richiede un dispositivo. La ricetta è stata eseguita su iOS 26.5 e Android 14 il 2026-11-18 e non è stata rieseguita per questo esempio.

## Configurarla nel vostro progetto {#set-it-up-in-your-own-project}

Perché Claude Code scriva una prima suite come queste per il vostro servizio, installate la skill `venom-pluries`. La pagina [Usarla da Claude Code](skill.html) spiega come. Claude Code può anche verificare una nuova funzionalità nell'applicazione in esecuzione e conservare la verifica come ricetta: vedere la stessa pagina.
