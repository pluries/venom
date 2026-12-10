---
translates: examples
title: Exemples
description: Exemples exécutables de suites Venom Pluries : une API HTTP, un service gRPC, une recette web et une recette mobile.
fingerprint: 32255f72fe5fccb81ce8d535b0b1fbf44d2962758cc8c676adb80982ecaf6683
drafted_by: claude
drafted_on: 2026-12-10
status: machine-drafted
---
De petits exemples montrent à quoi ressemblent les suites Venom Pluries : une première suite pour une API HTTP et pour un service gRPC, et une recette pour une page web et pour une application mobile. Chacun est son propre dossier avec un README qui explique comment l'exécuter. Les données sont inventées.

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

## Une recette web {#a-web-recipe}

Une toute petite page web avec un titre, un champ, un bouton Add et une liste, ses quatre scénarios dans une spec, et une recette qui les prouve avec l'executor `web`, qui s'appuie sur Playwright. Chaque cas de test commence par l'identifiant de son scénario. Les éléments sont trouvés par identifiant de test, et l'adresse de la page est une variable. Il vous faut Go et un navigateur Playwright, installé une fois par machine. [Ouvrir l'exemple sur GitHub](https://github.com/pluries/venom/tree/master/examples/web-recipe).

```bash
$ go run .
$ venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081
$ venom recipe check --specs-dir specs --coverage items-page tests/venom
```

L'exécution a pris environ 7 secondes sur une machine. Pour prouver que la recette peut échouer, changez une valeur attendue dans une copie et lancez la copie ; le README explique comment. La vérification liste chaque scénario comme prouvé.

## Une recette mobile {#a-mobile-recipe}

La recette de l'application compteur Flutter, avec ses deux scénarios et des exemples de variables pour Android et iOS. L'executor `mobile` pilote l'application par un serveur Appium 3. Vous fournissez le serveur, l'appareil et, pour un simulateur iOS, un Mac atteint par SSH ; venom n'installe ni ne démarre rien de tout cela. [Ouvrir l'exemple sur GitHub](https://github.com/pluries/venom/tree/master/examples/mobile-recipe).

```bash
$ venom recipe check --specs-dir specs --coverage counter-app tests/venom
$ venom run --var-from-file ios.vars.yml tests/venom/counter.yml
```

La vérification n'a pas besoin d'appareil. La recette a été exécutée sur iOS 26.5 et Android 14 le 2026-11-18, et n'a pas été relancée pour cet exemple.

## L'installer dans votre propre projet {#set-it-up-in-your-own-project}

Pour que Claude Code écrive une première suite comme celles-ci pour votre propre service, installez la compétence `venom-pluries`. La page [L'utiliser depuis Claude Code](skill.html) explique comment. Claude Code peut aussi vérifier une nouvelle fonctionnalité dans l'application en cours d'exécution et conserver la vérification comme recette : voir la même page.
