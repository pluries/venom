---
translates: examples
title: Esempi
description: Esempi eseguibili di suite Venom Pluries: un'API HTTP, un servizio gRPC, una ricetta web, una ricetta per un'app Angular e una ricetta mobile.
fingerprint: 42393b5e50e93ddfb2e66f1baa7d0e47f2d0e0f8276ddbd84197d66881261982
drafted_by: claude
drafted_on: 2026-12-17
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-21
reviewed_fingerprint: 42393b5e50e93ddfb2e66f1baa7d0e47f2d0e0f8276ddbd84197d66881261982
---
Piccoli esempi mostrano come sono fatte le suite Venom Pluries: una prima suite per un'API HTTP e per un servizio gRPC, e una ricetta per una pagina web, per un'app Angular a pagina singola e per un'app mobile. Ognuno è una cartella a sé con un README che spiega come eseguirlo. I dati sono inventati.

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

## Un'app Angular {#an-angular-app}

Una piccola app Angular a pagina singola con due rotte e un elenco di attività che arriva dopo l'apertura della pagina, i suoi sei scenari in una spec e una ricetta che li prova. Il contenuto è disegnato nel browser, quindi la ricetta attende i dati con `waitFor`, trova gli elementi per ruolo, nome accessibile e id di test, segue il router dell'app, verifica l'indirizzo e il titolo e torna indietro nella cronologia. Servono Node 22.22.3 o successivo, come richiede la riga di comando di Angular 22, e un browser Playwright. [Aprire l'esempio su GitHub](https://github.com/pluries/venom/tree/master/examples/angular-recipe).

```bash
$ npm install
$ npx ng serve
$ venom run tests/venom/tasks-app.yml --var appUrl=http://127.0.0.1:4200
$ venom recipe check --specs-dir specs --coverage tasks-app tests/venom
```

Ciascuno dei sei casi è fallito sul proprio controllo negativo, e il controllo elenca ogni scenario come provato. Il README dice cosa è stato eseguito e in che data.

## Una ricetta mobile {#a-mobile-recipe}

La ricetta dell'app contatore Flutter, con i suoi due scenari e gli esempi di variabili per Android e iOS. L'executor `mobile` pilota l'app tramite un server Appium 3. Voi fornite il server, il dispositivo e, per un simulatore iOS, un Mac raggiunto via SSH; venom non installa né avvia nulla di tutto ciò. [Aprire l'esempio su GitHub](https://github.com/pluries/venom/tree/master/examples/mobile-recipe).

```bash
$ venom recipe check --specs-dir specs --coverage counter-app tests/venom
$ venom run --var-from-file ios.vars.yml tests/venom/counter.yml
```

Il controllo non richiede un dispositivo. La ricetta è stata eseguita su iOS 26.5 e Android 14 il 2026-11-18, e rieseguita per questo esempio il 2026-12-13, su un emulatore Android 14 e un simulatore iOS 26.5: entrambi i casi sono passati. L'app è stata installata sul dispositivo a mano, quindi la copia dell'app da parte dell'executor stesso tramite `mobile.ssh` non è stata esercitata.

Il report di quell'esecuzione, con la scheda Attachments di uno step aperta (la gerarchia delle view dello schermo e un'immagine del dispositivo):

![Il rapporto HTML della ricetta mobile: la scheda Attachments di uno step, con la gerarchia delle view e un'immagine del dispositivo](../../examples/mobile-recipe/report.png)

L'esempio ha anche una seconda app, una piccola lista di note: un pulsante Add, un contatore e, su ogni nota, un interruttore «fatto» e un pulsante di eliminazione, con una specifica e una ricetta di cinque casi (`US2-AS1` fino a `US2-AS5`). Il 2026-12-17 la ricetta è passata su un emulatore Android 14 e su un simulatore iOS 26.5, e cinque controlli negativi per piattaforma sono falliti ciascuno sul proprio caso. L'app non ha volutamente un campo di testo: Flutter mostra un campo di testo ad Android come suggerimento (hint) e non come identificatore di accessibilità, quindi la ricetta non può trovarlo. Per questa ricetta non è stata fatta alcuna immagine del rapporto e l'app è stata installata a mano.

## Il rapporto HTML {#the-html-report}

Venom può scrivere il suo risultato in un solo file HTML. Aggiungete `--html-report --output-dir results` al comando di esecuzione e aprite `results/test_results.html` in un browser: le suite a sinistra, i casi con il loro risultato e le schede di ogni passo. Un solo file è facile da inviare a un collega o da conservare con una build. L'aiuto di `--format` non lo elenca e `--format html` viene rifiutato: il rapporto ha un suo flag.

```bash
$ venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081 --html-report --output-dir results
```

![Il rapporto HTML della ricetta web: quattro casi, tutti superati](../../examples/web-recipe/report.png)

Questo è il rapporto della ricetta web qui sopra, preso il 2026-12-11 da una cartella neutra.

## Configurarla nel vostro progetto {#set-it-up-in-your-own-project}

Perché Claude Code scriva una prima suite come queste per il vostro servizio, installate la skill `venom-pluries`. La pagina [Usarla da Claude Code](skill.html) spiega come. Claude Code può anche verificare una nuova funzionalità nell'applicazione in esecuzione e conservare la verifica come ricetta: vedere la stessa pagina.
