---
translates: examples
title: Exemples
description: Exemples exécutables de suites Venom Pluries : une API HTTP, un service gRPC, une recette web, une recette d'application Angular et une recette mobile.
fingerprint: 42393b5e50e93ddfb2e66f1baa7d0e47f2d0e0f8276ddbd84197d66881261982
drafted_by: claude
drafted_on: 2026-12-17
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-21
reviewed_fingerprint: 42393b5e50e93ddfb2e66f1baa7d0e47f2d0e0f8276ddbd84197d66881261982
---
De petits exemples montrent à quoi ressemblent les suites Venom Pluries : une première suite pour une API HTTP et pour un service gRPC, et une recette pour une page web, pour une application Angular d'une seule page et pour une application mobile. Chacun est son propre dossier avec un README qui explique comment l'exécuter. Les données sont inventées.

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

## Une application Angular {#an-angular-app}

Une petite application Angular d'une seule page avec deux routes et une liste de tâches qui arrive après l'ouverture de la page, ses six scénarios dans une spec, et une recette qui les prouve. Le contenu est dessiné dans le navigateur : la recette attend donc les données avec `waitFor`, trouve les éléments par rôle, nom accessible et identifiant de test, suit le routeur de l'application et vérifie l'adresse et le titre, puis revient en arrière dans l'historique. Il vous faut Node 22.22.3 ou plus récent, comme l'exige la ligne de commande d'Angular 22, et un navigateur Playwright. [Ouvrir l'exemple sur GitHub](https://github.com/pluries/venom/tree/master/examples/angular-recipe).

```bash
$ npm install
$ npx ng serve
$ venom run tests/venom/tasks-app.yml --var appUrl=http://127.0.0.1:4200
$ venom recipe check --specs-dir specs --coverage tasks-app tests/venom
```

Chacun des six cas a échoué sur son propre contrôle négatif, et la vérification liste chaque scénario comme prouvé. Le README dit ce qui a été exécuté et à quelle date.

## Une recette mobile {#a-mobile-recipe}

La recette de l'application compteur Flutter, avec ses deux scénarios et des exemples de variables pour Android et iOS. L'executor `mobile` pilote l'application par un serveur Appium 3. Vous fournissez le serveur, l'appareil et, pour un simulateur iOS, un Mac atteint par SSH ; venom n'installe ni ne démarre rien de tout cela. [Ouvrir l'exemple sur GitHub](https://github.com/pluries/venom/tree/master/examples/mobile-recipe).

```bash
$ venom recipe check --specs-dir specs --coverage counter-app tests/venom
$ venom run --var-from-file ios.vars.yml tests/venom/counter.yml
```

La vérification n'a pas besoin d'appareil. La recette a été exécutée sur iOS 26.5 et Android 14 le 2026-11-18, puis relancée pour cet exemple le 2026-12-13, sur un émulateur Android 14 et un simulateur iOS 26.5 : les deux cas ont réussi. L'application a été installée sur l'appareil à la main, donc la copie de l'application par l'executor lui-même via `mobile.ssh` n'a pas été exercée.

Le rapport de cette exécution, avec l'onglet Attachments d'une étape ouvert (la hiérarchie des vues de l'écran et une image de l'appareil) :

![Le rapport HTML de la recette mobile : l'onglet Attachments d'une étape, avec la hiérarchie des vues et une image de l'appareil](../../examples/mobile-recipe/report.png)

L'exemple a aussi une seconde application, une petite liste de notes : un bouton Add, un compteur, et sur chaque note une bascule « fait » et un bouton de suppression, avec une spécification et une recette de cinq cas (`US2-AS1` à `US2-AS5`). Le 2026-12-17, la recette a réussi sur un émulateur Android 14 et un simulateur iOS 26.5, et cinq contrôles négatifs sur chaque plateforme ont échoué sur leur propre cas. L'application n'a volontairement pas de champ de texte : Flutter montre un champ de texte à Android comme une indication (hint) et non comme un identifiant d'accessibilité, donc la recette ne peut pas le trouver. Aucune capture de rapport n'a été faite pour cette recette, et l'application a été installée à la main.

## Le rapport HTML {#the-html-report}

Venom peut écrire son résultat dans un seul fichier HTML. Ajoutez `--html-report --output-dir results` à la commande de lancement, puis ouvrez `results/test_results.html` dans un navigateur : les suites à gauche, les cas avec leur résultat et les onglets de chaque étape. Un seul fichier est facile à envoyer à un collègue ou à garder avec un build. L'aide de `--format` ne le liste pas, et `--format html` est refusé : le rapport a son propre drapeau.

```bash
$ venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081 --html-report --output-dir results
```

![Le rapport HTML de la recette web : quatre cas, tous réussis](../../examples/web-recipe/report.png)

Voici le rapport de la recette web ci-dessus, pris le 2026-12-11 depuis un dossier neutre.

## L'installer dans votre propre projet {#set-it-up-in-your-own-project}

Pour que Claude Code écrive une première suite comme celles-ci pour votre propre service, installez la compétence `venom-pluries`. La page [L'utiliser depuis Claude Code](skill.html) explique comment. Claude Code peut aussi vérifier une nouvelle fonctionnalité dans l'application en cours d'exécution et conserver la vérification comme recette : voir la même page.
