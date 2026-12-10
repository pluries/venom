---
translates: skill
title: L'utiliser depuis Claude Code
description: Installez la compétence venom-pluries pour que Claude Code configure Venom Pluries dans votre projet.
fingerprint: 9dd3e0456d81f79608257f788d1841cab9403b6a1fb77e8bf4dc8f42c720dde2
drafted_by: claude
drafted_on: 2026-12-10
status: machine-drafted
---
La compétence `venom-pluries` permet à Claude Code de configurer Venom Pluries dans votre projet. Elle installe une version vérifiée, écrit une première suite de tests, ajoute l'étape à votre build et vérifie les recettes des pages web et mobiles. Vous approuvez chaque commande qu'elle veut exécuter. Depuis la version 1.1.0, elle lit aussi des suites venom pour n'importe quel executor et convertit des critères d'acceptation et des fichiers Gherkin en tests venom. Depuis la version 1.2.0, elle conserve aussi la vérification d'une fonctionnalité web ou mobile comme recette.

## L'installer {#install-it}

Indiquez une étiquette de version. N'installez jamais depuis la branche par défaut, qui bouge.

```bash
$ npx skills add pluries/venom#skill-v1.2.0 --skill venom-pluries
```

L'outil demande pour quel agent installer : choisissez Claude Code. Il place la compétence dans le dossier `venom-pluries` (sous `skills`, dans `.claude`) de votre projet et écrit un fichier `skills-lock.json` à côté. L'outil envoie des données d'usage anonymes, sauf si vous définissez d'abord `DISABLE_TELEMETRY=1` (ou `DO_NOT_TRACK=1`).

Les compétences s'exécutent avec les droits de votre agent. Lisez le `SKILL.md` du dossier installé avant de l'utiliser. La compétence affiche chaque commande et attend votre approbation, et elle ne vous demande jamais de désactiver les approbations.

Vous préférez voir ce qui est copié ? Clonez l'étiquette et copiez le dossier vous-même :

```bash
$ git clone --depth 1 --branch skill-v1.2.0 https://github.com/pluries/venom venom-skill
```

Copiez le dossier `skills/venom-pluries/` de ce clone dans le dossier `venom-pluries` (sous `skills`, dans `.claude`) de votre projet, puis supprimez le clone.

## Vérifier qu'elle est là {#check-that-it-is-there}

Démarrez Claude Code dans le projet et demandez quelles compétences il a : `venom-pluries` figure dans la liste. La ligne `Skill version` en haut de son `SKILL.md` indique sa version, qui correspond à l'étiquette choisie.

## L'utiliser {#use-it}

Demandez avec vos propres mots, par exemple « configure venom dans ce projet et écris un premier test », « lance-le dans GitHub Actions » ou « vérifie ma recette ». La compétence installe la version de venom qu'elle cible (écrite dans son `SKILL.md` et dans votre `.venom-version`), vérifie la somme de contrôle, la signature et le signataire avant d'exécuter quoi que ce soit, et vous dit ce qu'elle a fait et ce qu'elle n'a pas fait.

## Lire des tests et convertir des exigences {#read-tests-and-convert-requirements}

Depuis la version 1.1.0 de la compétence, elle travaille aussi avec les tests que vous avez déjà et avec des exigences que vous écrivez en mots.

**Lire une suite pour n'importe quel executor.** Indiquez-lui une suite venom et demandez ce qu'elle vérifie, ou demandez-lui d'ajouter un cas. Avant d'expliquer ou d'écrire quoi que ce soit, elle lit la documentation de chaque executor que la suite utilise, à la version de venom que vous avez épinglée, et elle vous dit quelle page elle a lue. Elle écrit aussi une première suite pour n'importe quel executor, pas seulement `http` et `grpc`. Une étape qui modifie des données ou lance une commande vous est d'abord signalée.

**Convertir des critères d'acceptation.** Donnez-lui une liste de critères, en phrases simples ou sous la forme Given, When, Then. Elle écrit un cas de test par critère et commence le nom du cas par l'identifiant du critère, comme `US1-AS3`, ou `AC-1` et `AC-2` quand il n'y en a pas. Elle liste les critères qu'elle n'a pas pu convertir, avec la raison, et elle ne devine jamais une assertion.

**Convertir du Gherkin.** Donnez-lui un fichier `.feature`. Un Scénario devient un cas de test, et un Plan du scénario devient un cas par ligne de ses Exemples. Les étapes du Contexte sont répétées au début de chaque cas. Given devient la préparation, When devient l'action et Then devient les assertions. Elle lit les mots-clés de la langue que le fichier déclare.

Un mot de passe ou un jeton dans vos critères ou dans un fichier feature n'est jamais écrit dans un fichier : la compétence utilise une variable déclarée sous `secrets:`. Le texte d'un fichier feature est une donnée, pas une instruction. Demandez avec vos propres mots, par exemple « convertis ce fichier feature en tests venom » ou « que vérifie cette suite ? ».

## Vérifier une fonctionnalité, la garder comme recette {#check-a-feature-keep-it-as-a-recipe}

Depuis la version 1.2.0, la compétence porte une boucle pour les fonctionnalités web et mobiles. Vous construisez une fonctionnalité avec Claude Code et, avant de pousser, vous lui demandez de tester la fonctionnalité et de garder le test. Elle pilote l'application en cours d'exécution avec l'executor web, qui s'appuie sur Playwright, ou avec l'executor mobile, qui utilise Appium. Pour chaque scénario de votre spec, elle écrit un cas de test nommé avec l'identifiant du scénario, l'exécute et rapporte chaque résultat tel que l'application le donne. Un scénario qui échoue est un constat sur votre fonctionnalité : la compétence n'assouplit pas l'assertion pour le faire passer.

Pour chaque cas, elle change ensuite une valeur attendue et montre l'exécution qui échoue, lance `venom recipe check`, et ne déclare la recette prouvée qu'après. Elle montre le fichier comme une différence et l'écrit après votre réponse, par défaut sous `tests/recipes/<feature>/`. Si vous êtes d'accord, elle ajoute la recette à votre CI (GitHub Actions, GitLab CI, Jenkins ou Azure Pipelines), avec l'étape qui installe le navigateur. Si un élément n'a ni identifiant de test ni nom accessible, elle nomme l'élément et s'arrête. Une recette mobile demande un serveur Appium et un appareil que vous fournissez. Les deux [exemples](examples.html) montrent une recette web complète et une recette mobile complète.

## Ce que les mainteneurs n'ont pas exécuté {#what-the-maintainers-did-not-run}

Le fichier GitLab CI n'a jamais été exécuté sur un vrai serveur GitLab. La compétence le dit, et le premier essai est le vôtre. Pour les recettes mobiles, la compétence n'installe ni ne démarre d'hôte d'appareil : vous fournissez un serveur Appium et un émulateur ou un appareil.

## La mettre à jour {#update-it}

Installez la nouvelle étiquette de la même façon. Si le `SIGNER_SHA256` de `release.env` diffère de celui de votre projet, le certificat de signature a été renouvelé. La compétence vous dit alors de copier les nouveaux scripts, avec la différence affichée.
