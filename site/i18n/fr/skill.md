---
translates: skill
title: L'utiliser depuis Claude Code
description: Installez la compétence venom-pluries pour que Claude Code configure Venom Pluries dans votre projet.
fingerprint: 761f6c9d3ed8a8491fe2f10400a176f972cf062d7cde7399f45b9196cbf09fed
drafted_by: claude
drafted_on: 2026-12-22
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-22
reviewed_fingerprint: 761f6c9d3ed8a8491fe2f10400a176f972cf062d7cde7399f45b9196cbf09fed
---
La compétence `venom-pluries` permet à Claude Code de configurer Venom Pluries dans votre projet. Elle installe une version vérifiée, écrit une première suite de tests, ajoute l'étape à votre build et vérifie les recettes des pages web et mobiles. Vous approuvez chaque commande qu'elle veut exécuter. Depuis la version 1.1.0, elle lit aussi des suites venom pour n'importe quel executor et convertit des critères d'acceptation et des fichiers Gherkin en tests venom. Depuis la version 1.2.0, elle conserve aussi la vérification d'une fonctionnalité web ou mobile comme recette.

## L'installer {#install-it}

Indiquez une étiquette de version. N'installez jamais depuis la branche par défaut, qui bouge.

```bash
$ npx skills add pluries/venom#skill-v1.3.7 --skill venom-pluries
```

L'outil demande pour quel agent installer : choisissez Claude Code. Il place la compétence dans le dossier `venom-pluries` (sous `skills`, dans `.claude`) de votre projet et écrit un fichier `skills-lock.json` à côté. L'outil envoie des données d'usage anonymes, sauf si vous définissez d'abord `DISABLE_TELEMETRY=1` (ou `DO_NOT_TRACK=1`).

Les compétences s'exécutent avec les droits de votre agent. Lisez le `SKILL.md` du dossier installé avant de l'utiliser. La compétence affiche chaque commande et attend votre approbation, et elle ne vous demande jamais de désactiver les approbations.

Vous préférez voir ce qui est copié ? Clonez l'étiquette et copiez le dossier vous-même :

```bash
$ git clone --depth 1 --branch skill-v1.3.7 https://github.com/pluries/venom venom-skill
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

## Garder une exécution Playwright ou Appium comme recette {#convert-automation}

À partir de la version 1.3.0, la skill peut partir d'étapes qui existent déjà, pour le web avec Playwright et pour une application mobile avec Appium. Il y a deux sources. La première est une session que Claude Code a menée avec vous : il reprend les étapes de ses propres appels d'outils et des instantanés de page qu'ils ont renvoyés, et écrit un cas de test par scénario de votre spec, dans l'ordre où les étapes ont été jouées. La seconde est un fichier que vous avez déjà : un fichier de test Playwright (`.spec.ts`, `.spec.js` ou Python), un enregistrement `codegen`, ou un script client WebdriverIO ou Appium. Elle lit le fichier et ne l'exécute jamais. Chaque localisateur devient le localisateur correspondant du executor web (rôle, texte, label, placeholder ou test id), ou l'accessibility id du executor mobile, et chaque `expect` devient une assertion sur un résultat lu dans l'application.

Elle ne convertit que ce que les executors web et mobile savent faire. Une route simulée, une fixture de connexion, plusieurs contextes de navigateur, un pincement ou un vrai appareil sont listés comme non convertis, avec la ligne citée et la raison, et ne sont jamais devinés. Un enregistrement n'a pas d'assertion : la skill vous demande donc le résultat attendu. Un test ignoré est listé comme ignoré. Chaque cas est ensuite rejoué, mis en échec une fois et vérifié, comme dans la boucle ci-dessus. Une recette mobile est vérifiée, et son exécution demande votre appareil.

## Ce que les mainteneurs n'ont pas exécuté {#what-the-maintainers-did-not-run}

Le fichier GitLab CI n'a jamais été exécuté sur un vrai serveur GitLab. La compétence le dit, et le premier essai est le vôtre. Pour les recettes mobiles, la compétence n'installe ni ne démarre d'hôte d'appareil : vous fournissez un serveur Appium et un émulateur ou un appareil.

## La mettre à jour {#update-it}

Installez la nouvelle étiquette de la même façon. Si le `SIGNER_SHA256` de `release.env` diffère de celui de votre projet, le certificat de signature a été renouvelé. La compétence vous dit alors de copier les nouveaux scripts, avec la différence affichée.
