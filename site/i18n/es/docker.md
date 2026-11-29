---
translates: docker
title: Imagen Docker
description: Cómo ejecutar venom desde una imagen Docker.
fingerprint: 2a582d8f313a62df7f52aa3c1d0c781d3e9055563c3341da4603d4c31d0b18ed
drafted_by: claude
drafted_on: 2026-11-28
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-11-28
reviewed_fingerprint: 2a582d8f313a62df7f52aa3c1d0c781d3e9055563c3341da4603d4c31d0b18ed
---
# Imagen Docker {#docker-image}

En lugar de instalar (y actualizar) Venom localmente, puede iniciarlo como una imagen Docker con los siguientes comandos.
La imagen de este fork es `ghcr.io/pluries/venom`.

Suponiendo que sus suites de pruebas (testsuites) están en el directorio `./tests` de su directorio actual y que su biblioteca de pruebas está en `./tests/lib`, los resultados estarán disponibles en el directorio `results`.

```bash
$ mkdir -p results
$ docker run --mount type=bind,source=$(pwd)/tests,target=/workdir/tests --mount type=bind,source=$(pwd)/results,target=/workdir/results ghcr.io/pluries/venom:latest
```

Cada versión tiene además su propia etiqueta de imagen, por ejemplo `ghcr.io/pluries/venom:v1.5.0-pluries.1`. Use una etiqueta de versión en un pipeline para que la imagen no cambie sin que usted lo note.

La imagen se ejecuta como root a propósito. Las carpetas `tests` y `results` se montan desde su máquina (bind mount), y un usuario sin derechos de root no podría escribir en una carpeta que no le pertenece.
