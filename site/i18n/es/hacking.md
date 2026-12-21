---
translates: hacking
title: Desarrollo de venom
description: Cómo trabajar en el propio venom.
fingerprint: 282b84b94c07c163f88f7d46c5f11e4f24a1c8f70f5d606401eaf7c6d39b211d
drafted_by: claude
drafted_on: 2026-12-10
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-21
reviewed_fingerprint: 282b84b94c07c163f88f7d46c5f11e4f24a1c8f70f5d606401eaf7c6d39b211d
---
# Desarrollo de venom {#hacking}

[¿Cómo escribir su propio executor?](https://github.com/pluries/venom/tree/master/executors#venom-executor)

## ¿Cómo compilar? {#how-to-compile}
```bash
$ make build
```

## ¿Cómo probar? {#how-to-test}

### Pruebas unitarias: {#unit-tests}

```bash
make test
```

### Pruebas de integración: {#integration-tests}

Prepare el stack:

```bash
make build OS=linux ARCH=amd64
cp dist/venom.linux-amd64 tests/venom
cd tests
make start-test-stack  # (wait a few seconds)
make build-test-binary-docker
```

Ejecute las pruebas de integración:

```bash
make run-test
```

Ejecute las suites de `tests/`: las suites acceden al stack a través de `{{.stackHost}}`, cuyo valor predeterminado (`localhost`) está
en `tests/.venomrc`, y venom lee ese archivo desde el directorio actual. Para ejecutarlas contra un stack en otra
máquina, indique su dirección: `make start-test-stack STACK_HOST=<address>` y `make run-test STACK_HOST=<address>`.

Limpieza:

```bash
make clean
make stop-test-stack
```
