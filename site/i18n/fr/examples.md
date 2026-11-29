---
translates: examples
title: Exemples
description: Deux exemples exécutables d'une première suite Venom Pluries : une API HTTP et un service gRPC.
fingerprint: c368a4530c7e868bc76a3aa3c2c5fbb717ab66100a9bc375fe48d5bd7f42fcd7
drafted_by: claude
drafted_on: 2026-11-28
status: machine-drafted
---
Deux petits exemples montrent à quoi ressemble une première suite Venom Pluries. Chacun est son propre module Go avec le service à tester, une première suite et un README qui explique comment l'exécuter. Les données sont inventées.

## Une API HTTP {#an-http-api}

Une minuscule API HTTP avec deux points d'entrée et sans base de données. `GET /health` répond 200 et un statut ok. `GET /items` exige un jeton bearer et répond une liste de deux éléments, ou 401 sans le jeton. La suite reçoit l'adresse et le jeton comme variables, déclare le jeton sous `secrets:` pour que les rapports le masquent, et n'utilise que des appels en lecture. Le fichier `.venomrc` active `strict_variables`, donc une faute de frappe dans un nom de variable fait échouer l'étape.

Lancez-la depuis le dossier de l'exemple. [Ouvrir l'exemple sur GitHub](https://github.com/pluries/venom/tree/master/examples/http-api).

```bash
$ go run .
$ export VENOM_VAR_token=sample-token
$ venom run tests/venom/first.yml --var base_url=http://127.0.0.1:8080
```

Le jeton est une valeur inventée pour l'exemple. N'écrivez jamais un vrai identifiant dans une suite.

## Un service gRPC {#a-grpc-service}

Un minuscule serveur gRPC qui sert le service de santé standard `grpc.health.v1.Health` avec la réflexion activée. L'executor grpc atteint un serveur par réflexion, le serveur doit donc l'avoir activée. Le premier test vérifie que `Check` avec un nom de service vide répond `SERVING`, et le second vérifie qu'un nom de service inconnu répond le statut `NotFound`.

Lancez-le depuis le dossier de l'exemple. [Ouvrir l'exemple sur GitHub](https://github.com/pluries/venom/tree/master/examples/grpc-service).

```bash
$ go run .
$ venom run tests/venom/first.yml --var grpc_address=127.0.0.1:50051
```

## L'installer dans votre propre projet {#set-it-up-in-your-own-project}

Pour que Claude Code écrive une première suite comme celles-ci pour votre propre service, installez la compétence `venom-pluries`. La page [L'utiliser depuis Claude Code](skill.html) explique comment.
