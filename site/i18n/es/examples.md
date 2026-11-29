---
translates: examples
title: Ejemplos
description: Dos ejemplos ejecutables de una primera suite de Venom Pluries: una API HTTP y un servicio gRPC.
fingerprint: c368a4530c7e868bc76a3aa3c2c5fbb717ab66100a9bc375fe48d5bd7f42fcd7
drafted_by: claude
drafted_on: 2026-11-28
status: machine-drafted
---
Dos pequeños ejemplos muestran cómo es una primera suite de Venom Pluries. Cada uno es su propio módulo de Go con el servicio a probar, una primera suite y un README que explica cómo ejecutarlo. Los datos son inventados.

## Una API HTTP {#an-http-api}

Una diminuta API HTTP con dos endpoints y sin base de datos. `GET /health` responde 200 y un estado ok. `GET /items` necesita un token bearer y responde una lista de dos elementos, o 401 sin el token. La suite recibe la dirección y el token como variables, declara el token bajo `secrets:` para que los informes lo oculten, y usa solo llamadas de lectura. El archivo `.venomrc` activa `strict_variables`, así que un error de escritura en el nombre de una variable hace fallar el paso.

Ejecútelo desde la carpeta del ejemplo. [Abrir el ejemplo en GitHub](https://github.com/pluries/venom/tree/master/examples/http-api).

```bash
$ go run .
$ export VENOM_VAR_token=sample-token
$ venom run tests/venom/first.yml --var base_url=http://127.0.0.1:8080
```

El token es un valor inventado para el ejemplo. No escriba nunca una credencial real en una suite.

## Un servicio gRPC {#a-grpc-service}

Un diminuto servidor gRPC que ofrece el servicio de salud estándar `grpc.health.v1.Health` con la reflexión activada. El executor grpc llega a un servidor mediante reflexión, así que el servidor debe tenerla habilitada. La primera prueba comprueba que `Check` con un nombre de servicio vacío responde `SERVING`, y la segunda que un nombre de servicio desconocido responde el estado `NotFound`.

Ejecútelo desde la carpeta del ejemplo. [Abrir el ejemplo en GitHub](https://github.com/pluries/venom/tree/master/examples/grpc-service).

```bash
$ go run .
$ venom run tests/venom/first.yml --var grpc_address=127.0.0.1:50051
```

## Configurarla en su propio proyecto {#set-it-up-in-your-own-project}

Para que Claude Code escriba una primera suite como estas para su propio servicio, instale la skill `venom-pluries`. La página [Usarlo desde Claude Code](skill.html) explica cómo.
