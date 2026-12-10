---
translates: examples
title: Ejemplos
description: Ejemplos ejecutables de suites de Venom Pluries: una API HTTP, un servicio gRPC, una receta web y una receta móvil.
fingerprint: 32255f72fe5fccb81ce8d535b0b1fbf44d2962758cc8c676adb80982ecaf6683
drafted_by: claude
drafted_on: 2026-12-10
status: machine-drafted
---
Pequeños ejemplos muestran cómo son las suites de Venom Pluries: una primera suite para una API HTTP y para un servicio gRPC, y una receta para una página web y para una app móvil. Cada uno es su propia carpeta con un README que explica cómo ejecutarlo. Los datos son inventados.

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

## Una receta web {#a-web-recipe}

Una diminuta página web con un título, un campo, un botón Add y una lista, sus cuatro escenarios en una spec y una receta que los prueba con el executor `web`, que se apoya en Playwright. Cada caso de prueba empieza con el id de su escenario. Los elementos se encuentran por id de prueba y la dirección de la página es una variable. Necesita Go y un navegador de Playwright, instalado una vez por máquina. [Abrir el ejemplo en GitHub](https://github.com/pluries/venom/tree/master/examples/web-recipe).

```bash
$ go run .
$ venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081
$ venom recipe check --specs-dir specs --coverage items-page tests/venom
```

La ejecución tardó unos 7 segundos en una máquina. Para probar que la receta puede fallar, cambie un valor esperado en una copia y ejecute la copia; el README explica cómo. La comprobación lista cada escenario como probado.

## Una receta móvil {#a-mobile-recipe}

La receta de la app contador de Flutter, con sus dos escenarios y ejemplos de variables para Android e iOS. El executor `mobile` controla la app mediante un servidor Appium 3. Usted proporciona el servidor, el dispositivo y, para un simulador de iOS, un Mac al que se llega por SSH; venom no instala ni inicia nada de eso. [Abrir el ejemplo en GitHub](https://github.com/pluries/venom/tree/master/examples/mobile-recipe).

```bash
$ venom recipe check --specs-dir specs --coverage counter-app tests/venom
$ venom run --var-from-file ios.vars.yml tests/venom/counter.yml
```

La comprobación no necesita un dispositivo. La receta se ejecutó en iOS 26.5 y Android 14 el 2026-11-18 y no se volvió a ejecutar para este ejemplo.

## Configurarla en su propio proyecto {#set-it-up-in-your-own-project}

Para que Claude Code escriba una primera suite como estas para su propio servicio, instale la skill `venom-pluries`. La página [Usarlo desde Claude Code](skill.html) explica cómo. Claude Code también puede comprobar una nueva funcionalidad en la aplicación en ejecución y conservar la comprobación como receta: vea la misma página.
