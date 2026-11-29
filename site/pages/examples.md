Two small examples show what a first Venom Pluries suite looks like. Each one is its own Go module with the service under test, a first suite and a README that says how to run it. The data in them is made up.

## An HTTP API

A tiny HTTP API with two endpoints and no database. `GET /health` answers 200 and a status of ok. `GET /items` needs a bearer token and answers a list of two items, or 401 without the token. The suite takes the address and the token as variables, declares the token under `secrets:` so that reports hide it, and uses only read calls. The `.venomrc` file turns on `strict_variables`, so a typo in a variable name fails the step.

Run it from the folder of the example. [Open the example on GitHub](https://github.com/pluries/venom/tree/master/examples/http-api).

```bash
$ go run .
$ export VENOM_VAR_token=sample-token
$ venom run tests/venom/first.yml --var base_url=http://127.0.0.1:8080
```

The token is a made-up value for the example. Never write a real credential into a suite.

## A gRPC service

A tiny gRPC server that serves the standard health service `grpc.health.v1.Health` with server reflection on. The grpc executor reaches a server through reflection, so the server must have it enabled. The first test checks that `Check` with an empty service name answers `SERVING`, and the second checks that an unknown service name answers the status `NotFound`.

Run it from the folder of the example. [Open the example on GitHub](https://github.com/pluries/venom/tree/master/examples/grpc-service).

```bash
$ go run .
$ venom run tests/venom/first.yml --var grpc_address=127.0.0.1:50051
```

## Set it up in your own project

To have Claude Code write a first suite like these for your own service, install the `venom-pluries` skill. The page [Use it from Claude Code](skill.html) shows how.
