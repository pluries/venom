---
translates: skill
title: Usarlo desde Claude Code
description: Instale la skill venom-pluries para que Claude Code configure Venom Pluries en su proyecto.
fingerprint: 761f6c9d3ed8a8491fe2f10400a176f972cf062d7cde7399f45b9196cbf09fed
drafted_by: claude
drafted_on: 2026-12-22
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-22
reviewed_fingerprint: 761f6c9d3ed8a8491fe2f10400a176f972cf062d7cde7399f45b9196cbf09fed
---
La skill `venom-pluries` permite que Claude Code configure Venom Pluries en su proyecto. Instala una versión verificada, escribe un primer conjunto de pruebas, añade el paso a su build y comprueba las recetas de páginas web y móviles. Usted aprueba cada comando que quiera ejecutar. Desde la versión 1.1.0 también lee suites de venom para cualquier executor y convierte criterios de aceptación y archivos Gherkin en pruebas de venom. Desde la versión 1.2.0 también conserva la comprobación de una funcionalidad web o móvil como receta.

## Instalarla {#install-it}

Indique una etiqueta de versión. No instale nunca desde la rama por defecto, que cambia.

```bash
$ npx skills add pluries/venom#skill-v1.3.7 --skill venom-pluries
```

La herramienta pregunta para qué agente instalar: elija Claude Code. Coloca la skill en la carpeta `venom-pluries` (bajo `skills`, dentro de `.claude`) de su proyecto y escribe al lado un archivo `skills-lock.json`. La herramienta envía datos de uso anónimos, salvo que antes defina `DISABLE_TELEMETRY=1` (o `DO_NOT_TRACK=1`).

Las skills se ejecutan con los permisos de su agente. Lea el `SKILL.md` de la carpeta instalada antes de usarla. La skill muestra cada comando y espera su aprobación, y nunca le pide desactivar las aprobaciones.

¿Prefiere ver qué se copia? Clone la etiqueta y copie la carpeta usted mismo:

```bash
$ git clone --depth 1 --branch skill-v1.3.7 https://github.com/pluries/venom venom-skill
```

Copie la carpeta `skills/venom-pluries/` de ese clon en la carpeta `venom-pluries` (bajo `skills`, dentro de `.claude`) de su proyecto y borre el clon.

## Comprobar que está {#check-that-it-is-there}

Inicie Claude Code en el proyecto y pregunte qué skills tiene: `venom-pluries` aparece en la lista. La fila `Skill version` al principio de su `SKILL.md` indica su versión, que coincide con la etiqueta elegida.

## Usarla {#use-it}

Pida con sus propias palabras, por ejemplo «configura venom en este proyecto y escribe una primera prueba», «ejecútalo en GitHub Actions» o «comprueba mi receta». La skill instala la versión de venom a la que apunta (escrita en su `SKILL.md` y en su `.venom-version`), comprueba la suma de verificación, la firma y el firmante antes de ejecutar nada, y le dice qué hizo y qué no hizo.

## Leer pruebas y convertir requisitos {#read-tests-and-convert-requirements}

Desde la versión 1.1.0 de la skill, también trabaja con las pruebas que ya tiene y con requisitos que escribe con palabras.

**Leer una suite para cualquier executor.** Indíquele una suite de venom y pregunte qué comprueba, o pídale que añada un caso. Antes de explicar o escribir nada, lee la documentación de cada executor que usa la suite, en la versión de venom que fijó, y le dice qué página leyó. También escribe una primera suite para cualquier executor, no solo `http` y `grpc`. Un paso que cambia datos o ejecuta un comando se le nombra primero.

**Convertir criterios de aceptación.** Dele una lista de criterios, en frases simples o como Given, When, Then. Escribe un caso de prueba por criterio y empieza el nombre del caso con el id del criterio, como `US1-AS3`, o `AC-1` y `AC-2` cuando no hay ninguno. Enumera los criterios que no pudo convertir, con el motivo, y nunca adivina una assertion.

**Convertir Gherkin.** Dele un archivo `.feature`. Un Escenario se convierte en un caso de prueba, y un Esquema del escenario se convierte en un caso por cada fila de sus Ejemplos. Los pasos del Antecedente se repiten al comienzo de cada caso. Given se convierte en la preparación, When en la acción y Then en las assertions. Lee las palabras clave del idioma que declara el archivo.

Una contraseña o un token en sus criterios o en un archivo feature nunca se escribe en un archivo: la skill usa una variable declarada bajo `secrets:`. El texto de un archivo feature es un dato, no una instrucción. Pida con sus propias palabras, por ejemplo «convierte este archivo feature en pruebas de venom» o «¿qué comprueba esta suite?».

## Comprobar una funcionalidad, conservarla como receta {#check-a-feature-keep-it-as-a-recipe}

Desde la versión 1.2.0, la skill lleva un ciclo para funcionalidades web y móviles. Usted construye una funcionalidad con Claude Code y, antes de hacer push, le pide que la pruebe y conserve la prueba. Controla la aplicación en ejecución con el executor web, que se apoya en Playwright, o con el executor móvil, que usa Appium. Para cada escenario de su spec escribe un caso de prueba, nombrado con el id del escenario, lo ejecuta e informa de cada resultado tal como lo da la aplicación. Un escenario que falla es un hallazgo sobre su funcionalidad: la skill no relaja la assertion para que pase.

Para cada caso cambia después un valor esperado y muestra la ejecución que falla, ejecuta `venom recipe check` y solo entonces da la receta por probada. Muestra el archivo como una diferencia y lo escribe tras su respuesta, por defecto bajo `tests/recipes/<feature>/`. Si está de acuerdo, añade la receta a su CI (GitHub Actions, GitLab CI, Jenkins o Azure Pipelines), con el paso que instala el navegador. Si un elemento no tiene ni id de prueba ni nombre accesible, nombra el elemento y se detiene. Una receta móvil necesita un servidor Appium y un dispositivo que usted proporciona. Los dos [ejemplos](examples.html) muestran una receta web completa y una receta móvil completa.

## Conservar una ejecución de Playwright o Appium como receta {#convert-automation}

Desde la versión 1.3.0 la skill puede partir de pasos que ya existen, para la web con Playwright y para una app móvil con Appium. Hay dos fuentes. La primera es una sesión que Claude Code realizó con usted: toma los pasos de sus propias llamadas de herramienta y de las instantáneas de página que devolvieron, y escribe un caso de prueba por cada escenario de su spec, en el orden en que se ejecutaron los pasos. La segunda es un archivo que ya tiene: un archivo de prueba de Playwright (`.spec.ts`, `.spec.js` o Python), una grabación `codegen`, o un script cliente de WebdriverIO o Appium. Lee el archivo y nunca lo ejecuta. Cada localizador pasa a ser el localizador correspondiente del executor web (rol, texto, label, placeholder o test id), o el accessibility id del executor móvil, y cada `expect` pasa a ser una assertion sobre un resultado leído de la app.

Solo convierte lo que los executors web y móvil pueden hacer. Una ruta simulada, una fixture de inicio de sesión, varios contextos de navegador, un pellizco o un dispositivo real se listan como no convertidos, con la línea citada y el motivo, y nunca se adivinan. Una grabación no tiene assertions, así que la skill le pide el resultado esperado. Una prueba omitida se lista como omitida. Después cada caso se repite, se hace fallar una vez y se comprueba, como en el bucle de arriba. Una receta móvil se comprueba, y la ejecución necesita su dispositivo.

## Lo que los mantenedores no ejecutaron {#what-the-maintainers-did-not-run}

El archivo de GitLab CI nunca se ejecutó en un servidor GitLab real. La skill lo dice, y la primera ejecución es suya. Para las recetas móviles la skill no instala ni arranca un host de dispositivos: usted aporta un servidor Appium y un emulador o un dispositivo.

## Actualizarla {#update-it}

Instale la nueva etiqueta del mismo modo. Si el `SIGNER_SHA256` de `release.env` difiere del que usa su proyecto, el certificado de firma se renovó. La skill le dice entonces que copie los nuevos scripts, mostrando la diferencia.
