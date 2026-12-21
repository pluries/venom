---
translates: examples
title: Ejemplos
description: Ejemplos ejecutables de suites de Venom Pluries: una API HTTP, un servicio gRPC, una receta web, una receta de app Angular y una receta móvil.
fingerprint: 42393b5e50e93ddfb2e66f1baa7d0e47f2d0e0f8276ddbd84197d66881261982
drafted_by: claude
drafted_on: 2026-12-17
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-21
reviewed_fingerprint: 42393b5e50e93ddfb2e66f1baa7d0e47f2d0e0f8276ddbd84197d66881261982
---
Pequeños ejemplos muestran cómo son las suites de Venom Pluries: una primera suite para una API HTTP y para un servicio gRPC, y una receta para una página web, para una app Angular de una sola página y para una app móvil. Cada uno es su propia carpeta con un README que explica cómo ejecutarlo. Los datos son inventados.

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

## Una app Angular {#an-angular-app}

Una pequeña app Angular de una sola página con dos rutas y una lista de tareas que llega después de abrir la página, sus seis escenarios en una spec y una receta que los prueba. El contenido se dibuja en el navegador, así que la receta espera los datos con `waitFor`, encuentra los elementos por rol, nombre accesible e id de prueba, sigue el enrutador de la app, comprueba la dirección y el título y vuelve atrás en el historial. Necesita Node 22.22.3 o posterior, como exige la línea de comandos de Angular 22, y un navegador de Playwright. [Abrir el ejemplo en GitHub](https://github.com/pluries/venom/tree/master/examples/angular-recipe).

```bash
$ npm install
$ npx ng serve
$ venom run tests/venom/tasks-app.yml --var appUrl=http://127.0.0.1:4200
$ venom recipe check --specs-dir specs --coverage tasks-app tests/venom
```

Cada uno de los seis casos falló en su propio control negativo, y la comprobación lista cada escenario como probado. El README dice qué se ejecutó y en qué fecha.

## Una receta móvil {#a-mobile-recipe}

La receta de la app contador de Flutter, con sus dos escenarios y ejemplos de variables para Android e iOS. El executor `mobile` controla la app mediante un servidor Appium 3. Usted proporciona el servidor, el dispositivo y, para un simulador de iOS, un Mac al que se llega por SSH; venom no instala ni inicia nada de eso. [Abrir el ejemplo en GitHub](https://github.com/pluries/venom/tree/master/examples/mobile-recipe).

```bash
$ venom recipe check --specs-dir specs --coverage counter-app tests/venom
$ venom run --var-from-file ios.vars.yml tests/venom/counter.yml
```

La comprobación no necesita un dispositivo. La receta se ejecutó en iOS 26.5 y Android 14 el 2026-11-18, y se volvió a ejecutar para este ejemplo el 2026-12-13, en un emulador Android 14 y un simulador iOS 26.5: los dos casos pasaron. La app se instaló en el dispositivo a mano, así que la copia de la app que hace el propio executor mediante `mobile.ssh` no se ejercitó.

El informe de esa ejecución, con la pestaña Attachments de un paso abierta (la jerarquía de vistas de la pantalla y una imagen del dispositivo):

![El informe HTML de la receta móvil: la pestaña Attachments de un paso, con la jerarquía de vistas y una imagen del dispositivo](../../examples/mobile-recipe/report.png)

El ejemplo también tiene una segunda app, una pequeña lista de notas: un botón Add, un contador y, en cada nota, un interruptor de «hecha» y un botón de borrar, con una especificación y una receta de cinco casos (`US2-AS1` a `US2-AS5`). El 2026-12-17 la receta pasó en un emulador Android 14 y en un simulador iOS 26.5, y cinco controles negativos por plataforma fallaron cada uno en su propio caso. La app no tiene un campo de texto a propósito: Flutter muestra un campo de texto a Android como una pista (hint) y no como un identificador de accesibilidad, así que la receta no puede encontrarlo. No se hizo ninguna imagen del informe para esta receta y la app se instaló a mano.

## El informe HTML {#the-html-report}

Venom puede escribir su resultado en un solo archivo HTML. Añada `--html-report --output-dir results` al comando de ejecución y abra `results/test_results.html` en un navegador: las suites a la izquierda, los casos con su resultado y las pestañas de cada paso. Un solo archivo es fácil de enviar a un colega o de guardar con una compilación. La ayuda de `--format` no lo lista y `--format html` se rechaza: el informe tiene su propia opción.

```bash
$ venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081 --html-report --output-dir results
```

![El informe HTML de la receta web: cuatro casos, todos superados](../../examples/web-recipe/report.png)

Este es el informe de la receta web de arriba, tomado el 2026-12-11 desde una carpeta neutra.

## Configurarla en su propio proyecto {#set-it-up-in-your-own-project}

Para que Claude Code escriba una primera suite como estas para su propio servicio, instale la skill `venom-pluries`. La página [Usarlo desde Claude Code](skill.html) explica cómo. Claude Code también puede comprobar una nueva funcionalidad en la aplicación en ejecución y conservar la comprobación como receta: vea la misma página.
