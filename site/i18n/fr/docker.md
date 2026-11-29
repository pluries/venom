---
translates: docker
title: Image Docker
description: Comment exécuter venom depuis une image Docker.
fingerprint: 2a582d8f313a62df7f52aa3c1d0c781d3e9055563c3341da4603d4c31d0b18ed
drafted_by: claude
drafted_on: 2026-11-28
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-11-28
reviewed_fingerprint: 2a582d8f313a62df7f52aa3c1d0c781d3e9055563c3341da4603d4c31d0b18ed
---
# Image Docker {#docker-image}

Au lieu d'installer (et de mettre à jour) Venom en local, vous pouvez le lancer sous forme d'image Docker avec les commandes suivantes.
L'image de ce fork est `ghcr.io/pluries/venom`.

Dans l'hypothèse où vos testsuites se trouvent dans le dossier `./tests` de votre répertoire courant et votre bibliothèque de tests sous `./tests/lib`, les résultats seront disponibles dans le dossier `results`.

```bash
$ mkdir -p results
$ docker run --mount type=bind,source=$(pwd)/tests,target=/workdir/tests --mount type=bind,source=$(pwd)/results,target=/workdir/results ghcr.io/pluries/venom:latest
```

Chaque release a aussi sa propre étiquette d'image, par exemple `ghcr.io/pluries/venom:v1.5.0-pluries.1`. Utilisez une étiquette de release dans un pipeline pour que l'image ne change pas sous vos pieds.

L'image s'exécute en root, volontairement. Les dossiers `tests` et `results` sont montés depuis votre machine (bind mount), et un utilisateur sans droits root ne pourrait pas écrire dans un dossier qui ne lui appartient pas.
