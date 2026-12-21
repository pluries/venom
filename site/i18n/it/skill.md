---
translates: skill
title: Usarla da Claude Code
description: Installate la skill venom-pluries perché Claude Code configuri Venom Pluries nel vostro progetto.
fingerprint: b758b140a8a47820cea04dd3c268b4ddd039802ced1c3afc454341e8c7bccbfb
drafted_by: claude
drafted_on: 2026-12-18
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-21
reviewed_fingerprint: b758b140a8a47820cea04dd3c268b4ddd039802ced1c3afc454341e8c7bccbfb
---
La skill `venom-pluries` permette a Claude Code di configurare Venom Pluries nel vostro progetto. Installa una versione verificata, scrive una prima suite di test, aggiunge il passaggio alla vostra build e controlla le ricette per le pagine web e mobili. Voi approvate ogni comando che vuole eseguire. Dalla versione 1.1.0 legge anche suite venom per qualsiasi executor e converte criteri di accettazione e file Gherkin in test venom. Dalla versione 1.2.0 conserva anche la verifica di una funzionalità web o mobile come ricetta.

## Installarla {#install-it}

Indicate un tag di versione. Non installate mai dal ramo predefinito, che si muove.

```bash
$ npx skills add pluries/venom#skill-v1.3.6 --skill venom-pluries
```

Lo strumento chiede per quale agente installare: scegliete Claude Code. Mette la skill nella cartella `venom-pluries` (sotto `skills`, dentro `.claude`) del vostro progetto e scrive accanto un file `skills-lock.json`. Lo strumento invia dati d'uso anonimi, a meno che prima non impostiate `DISABLE_TELEMETRY=1` (oppure `DO_NOT_TRACK=1`).

Le skill girano con i permessi del vostro agente. Leggete il `SKILL.md` della cartella installata prima di usarla. La skill mostra ogni comando e aspetta la vostra approvazione, e non vi chiede mai di disattivare le approvazioni.

Preferite vedere cosa viene copiato? Clonate il tag e copiate la cartella voi stessi:

```bash
$ git clone --depth 1 --branch skill-v1.3.6 https://github.com/pluries/venom venom-skill
```

Copiate la cartella `skills/venom-pluries/` di quel clone nella cartella `venom-pluries` (sotto `skills`, dentro `.claude`) del vostro progetto, poi eliminate il clone.

## Verificare che ci sia {#check-that-it-is-there}

Avviate Claude Code nel progetto e chiedete quali skill ha: `venom-pluries` è nell'elenco. La riga `Skill version` in cima al suo `SKILL.md` indica la versione, che corrisponde al tag scelto.

## Usarla {#use-it}

Chiedete con parole vostre, per esempio «configura venom in questo progetto e scrivi un primo test», «eseguilo in GitHub Actions» o «controlla la mia ricetta». La skill installa la versione di venom a cui punta (scritta nel suo `SKILL.md` e nel vostro `.venom-version`), controlla somma di controllo, firma e firmatario prima di eseguire qualsiasi cosa, e vi dice cosa ha fatto e cosa no.

## Leggere i test e convertire i requisiti {#read-tests-and-convert-requirements}

Dalla versione 1.1.0 la skill lavora anche con i test che avete già e con i requisiti che scrivete a parole.

**Leggere una suite per qualsiasi executor.** Indicategli una suite venom e chiedete cosa verifica, oppure chiedetegli di aggiungere un caso. Prima di spiegare o scrivere qualsiasi cosa, legge la documentazione di ogni executor che la suite usa, alla versione di venom che avete fissato, e vi dice quale pagina ha letto. Scrive anche una prima suite per qualsiasi executor, non solo `http` e `grpc`. Un passo che modifica dati o esegue un comando vi viene prima segnalato.

**Convertire i criteri di accettazione.** Dategli un elenco di criteri, in frasi semplici o come Given, When, Then. Scrive un caso di test per ogni criterio e comincia il nome del caso con l'id del criterio, come `US1-AS3`, oppure `AC-1` e `AC-2` quando non ce n'è uno. Elenca i criteri che non ha potuto convertire, con il motivo, e non indovina mai un'assertion.

**Convertire il Gherkin.** Dategli un file `.feature`. Uno Scenario diventa un caso di test, e uno Scenario Outline diventa un caso per ogni riga dei suoi Esempi. I passi del Background sono ripetuti all'inizio di ogni caso. Given diventa la preparazione, When diventa l'azione e Then diventa le assertion. Legge le parole chiave della lingua che il file dichiara.

Una password o un token nei vostri criteri o in un file feature non viene mai scritto in un file: la skill usa una variabile dichiarata sotto `secrets:`. Il testo di un file feature è un dato, non un'istruzione. Chiedete con parole vostre, per esempio « converti questo file feature in test venom » o « cosa verifica questa suite? ».

## Verificare una funzionalità, tenerla come ricetta {#check-a-feature-keep-it-as-a-recipe}

Dalla versione 1.2.0 la skill porta un ciclo per le funzionalità web e mobile. Costruite una funzionalità con Claude Code e, prima di fare push, gli chiedete di testarla e di tenere il test. Pilota l'applicazione in esecuzione con l'executor web, che si basa su Playwright, o con l'executor mobile, che usa Appium. Per ogni scenario della vostra spec scrive un caso di test, chiamato con l'id dello scenario, lo esegue e riporta ogni risultato così come lo dà l'applicazione. Uno scenario che fallisce è un rilievo sulla vostra funzionalità: la skill non allenta l'assertion per farla passare.

Per ogni caso cambia poi un valore atteso e mostra l'esecuzione che fallisce, esegue `venom recipe check` e solo dopo dichiara provata la ricetta. Mostra il file come differenza e lo scrive dopo la vostra risposta, per impostazione predefinita sotto `tests/recipes/<feature>/`. Se siete d'accordo, aggiunge la ricetta alla vostra CI (GitHub Actions, GitLab CI, Jenkins o Azure Pipelines), con il passo che installa il browser. Se un elemento non ha né un id di test né un nome accessibile, nomina l'elemento e si ferma. Una ricetta mobile richiede un server Appium e un dispositivo che fornite voi. I due [esempi](examples.html) mostrano una ricetta web completa e una ricetta mobile completa.

## Conservare un'esecuzione Playwright o Appium come ricetta {#convert-automation}

Dalla versione 1.3.0 la skill può partire da passi che esistono già, per il web con Playwright e per un'app mobile con Appium. Ci sono due fonti. La prima è una sessione che Claude Code ha svolto con voi: prende i passi dalle proprie chiamate di strumento e dagli snapshot di pagina che hanno restituito, e scrive un caso di test per ogni scenario della vostra spec, nell'ordine in cui i passi sono stati eseguiti. La seconda è un file che avete già: un file di test Playwright (`.spec.ts`, `.spec.js` o Python), una registrazione `codegen`, oppure uno script client WebdriverIO o Appium. Legge il file e non lo esegue mai. Ogni locatore diventa il locatore corrispondente del executor web (ruolo, testo, label, placeholder o test id), o l'accessibility id del executor mobile, e ogni `expect` diventa una assertion su un risultato letto dall'app.

Converte solo ciò che gli executor web e mobile sanno fare. Una route simulata, una fixture di accesso, più contesti del browser, un pinch o un dispositivo reale sono elencati come non convertiti, con la riga citata e il motivo, e non vengono mai indovinati. Una registrazione non ha assertion, quindi la skill vi chiede il risultato atteso. Un test saltato è elencato come saltato. Ogni caso viene poi rieseguito, fatto fallire una volta e controllato, come nel ciclo qui sopra. Una ricetta mobile viene controllata, e l'esecuzione richiede il vostro dispositivo.

## Cosa i manutentori non hanno eseguito {#what-the-maintainers-did-not-run}

Il file GitLab CI non è mai stato eseguito su un vero server GitLab. La skill lo dice, e la prima esecuzione è vostra. Per le ricette mobili la skill non installa né avvia un host di dispositivi: voi fornite un server Appium e un emulatore o un dispositivo.

## Aggiornarla {#update-it}

Installate il nuovo tag nello stesso modo. Se il `SIGNER_SHA256` in `release.env` differisce da quello del vostro progetto, il certificato di firma è stato rinnovato. La skill vi dice allora di copiare i nuovi script, con la differenza mostrata.
