---
translates: examples
title: Esempi
description: Due esempi eseguibili di una prima suite Venom Pluries: un'API HTTP e un servizio gRPC.
fingerprint: c368a4530c7e868bc76a3aa3c2c5fbb717ab66100a9bc375fe48d5bd7f42fcd7
drafted_by: claude
drafted_on: 2026-11-28
status: machine-drafted
---
Due piccoli esempi mostrano come si presenta una prima suite Venom Pluries. Ognuno è un modulo Go a sé, con il servizio da testare, una prima suite e un README che spiega come eseguirlo. I dati sono inventati.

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

## Configurarla nel vostro progetto {#set-it-up-in-your-own-project}

Perché Claude Code scriva una prima suite come queste per il vostro servizio, installate la skill `venom-pluries`. La pagina [Usarla da Claude Code](skill.html) spiega come.
