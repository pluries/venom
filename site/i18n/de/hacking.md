---
translates: hacking
title: Hacking
description: So arbeiten Sie an venom selbst.
fingerprint: 282b84b94c07c163f88f7d46c5f11e4f24a1c8f70f5d606401eaf7c6d39b211d
drafted_by: claude
drafted_on: 2026-12-10
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-21
reviewed_fingerprint: 282b84b94c07c163f88f7d46c5f11e4f24a1c8f70f5d606401eaf7c6d39b211d
---
# Hacking {#hacking}

[Wie schreibe ich einen eigenen Executor?](https://github.com/pluries/venom/tree/master/executors#venom-executor)

## Wie wird kompiliert? {#how-to-compile}
```bash
$ make build
```

## Wie wird getestet? {#how-to-test}

### Unit-Tests: {#unit-tests}

```bash
make test
```

### Integrationstests: {#integration-tests}

Den Stack vorbereiten:

```bash
make build OS=linux ARCH=amd64
cp dist/venom.linux-amd64 tests/venom
cd tests
make start-test-stack  # (wait a few seconds)
make build-test-binary-docker
```

Integrationstests ausführen:

```bash
make run-test
```

Die Suites aus `tests/` ausführen: Die Suites erreichen den Stack über `{{.stackHost}}`, dessen Standardwert (`localhost`) in
`tests/.venomrc` steht, und venom liest diese Datei aus dem aktuellen Verzeichnis. Um sie gegen einen Stack auf einem anderen
Rechner auszuführen, übergeben Sie dessen Adresse: `make start-test-stack STACK_HOST=<address>` und `make run-test STACK_HOST=<address>`.

Aufräumen:

```bash
make clean
make stop-test-stack
```
