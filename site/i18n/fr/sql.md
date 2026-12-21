---
translates: sql
title: SQL
description: Comment utiliser l'executor SQL dans une testsuite venom.
fingerprint: 3f894c972db9710614e251686e0fcdd4e79bbb0320842bd24c31aaeebbfd4b9d
drafted_by: claude
drafted_on: 2026-11-16
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-21
reviewed_fingerprint: 3f894c972db9710614e251686e0fcdd4e79bbb0320842bd24c31aaeebbfd4b9d
---
# Venom - Executor SQL {#venom---executor-sql}

Étape qui exécute des requêtes SQL sur des bases de données :
* **MySQL**
* **PostgreSQL**
* **Oracle**
* **Sqlite**

Il utilise en interne le paquet `sqlx` : https://github.com/jmoiron/sqlx pour récupérer les lignes sous forme de liste de map[string]interface{}

## Entrée {#input}

Dans votre fichier YAML, vous déclarez votre étape ainsi

```yaml
  - driver mandatory [mysql/postgres/oracle/sqlite]
  - dsn mandatory
  - commands optional
  - file optional
 ```

- `commands` est une liste de requêtes SQL.
- Le paramètre `file` n'est utilisé qu'en repli, si `commands` n'est pas utilisé.

Exemple d'utilisation (_mysql_, _oracle_, _SQLServer_) :

```yaml
name: Title of TestSuite
testcases:

  - name: Query database
    steps:
      - type: sql
        driver: mysql
        dsn: user:password@(localhost:3306)/venom
        commands:
          - "SELECT * FROM employee;"
          - "SELECT * FROM person;"
        assertions:
          - result.queries.__Len__ ShouldEqual 2
          - result.queries.queries0.rows.rows0.name ShouldEqual Jack
          - result.queries.queries1.rows.rows0.age ShouldEqual 21

  - name: Oracle
    steps:
      - type: sql
        driver: oracle
        dsn: "oracle://system:oracle@localhost:49161/XE"
        commands:
          - select * from v$version
```

Exemple avec un fichier de requêtes :

```yaml
name: Title of TestSuite
testcases:

  - name: Query database
    steps:
      - type: sql
        database: mysql
        dsn: user:password@(localhost:3306)/venom
        file: ./test.sql
        assertions:
          - result.queries ShouldHaveLength 1
```

*note : dans l'exemple ci-dessus, les résultats de chaque commande sont stockés dans le tableau results*

## Pilotes SQL {#sql-drivers}

Cet executor utilise les pilotes SQL suivants :

- _MySQL_ : https://github.com/go-sql-driver/mysql
- _PostgreSQL_ : https://github.com/lib/pq
- _Oracle_ : https://github.com/sijms/go-ora
- _Sqlite_ : https://pkg.go.dev/modernc.org/sqlite
