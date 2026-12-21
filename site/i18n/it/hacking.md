---
translates: hacking
title: Hacking
description: Come lavorare su venom stesso.
fingerprint: 282b84b94c07c163f88f7d46c5f11e4f24a1c8f70f5d606401eaf7c6d39b211d
drafted_by: claude
drafted_on: 2026-12-10
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-21
reviewed_fingerprint: 282b84b94c07c163f88f7d46c5f11e4f24a1c8f70f5d606401eaf7c6d39b211d
---
# Hacking {#hacking}

[Come scrivere il proprio executor?](https://github.com/pluries/venom/tree/master/executors#venom-executor)

## Come compilare? {#how-to-compile}
```bash
$ make build
```

## Come testare? {#how-to-test}

### Unit test: {#unit-tests}

```bash
make test
```

### Test di integrazione: {#integration-tests}

Prepara lo stack:

```bash
make build OS=linux ARCH=amd64
cp dist/venom.linux-amd64 tests/venom
cd tests
make start-test-stack  # (wait a few seconds)
make build-test-binary-docker
```

Esegui i test di integrazione:

```bash
make run-test
```

Esegui le suite da `tests/`: le suite raggiungono lo stack tramite `{{.stackHost}}`, il cui valore predefinito (`localhost`) si trova in
`tests/.venomrc`, e venom legge quel file dalla directory corrente. Per eseguirle contro uno stack su un'altra
macchina, passa il suo indirizzo: `make start-test-stack STACK_HOST=<address>` e `make run-test STACK_HOST=<address>`.

Pulizia:

```bash
make clean
make stop-test-stack
```
