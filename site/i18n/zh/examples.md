---
translates: examples
title: 示例
description: 第一个 Venom Pluries 测试套件的两个可运行示例：一个 HTTP API 和一个 gRPC 服务。
fingerprint: c368a4530c7e868bc76a3aa3c2c5fbb717ab66100a9bc375fe48d5bd7f42fcd7
drafted_by: claude
drafted_on: 2026-11-28
status: machine-drafted
---
两个小示例展示了第一个 Venom Pluries 测试套件的样子。每个示例都是独立的 Go 模块，包含被测服务、第一个测试套件和说明运行方法的 README。其中的数据都是虚构的。

## 一个 HTTP API {#an-http-api}

一个很小的 HTTP API，有两个端点，没有数据库。`GET /health` 返回 200 和状态 ok。`GET /items` 需要 bearer 令牌，返回两个条目的列表，没有令牌则返回 401。测试套件把地址和令牌作为变量，在 `secrets:` 下声明令牌以便报告隐藏它，并且只使用读取调用。`.venomrc` 文件打开了 `strict_variables`，所以变量名中的拼写错误会让该步骤失败。

请在示例所在的文件夹中运行。[在 GitHub 上打开示例](https://github.com/pluries/venom/tree/master/examples/http-api)。

```bash
$ go run .
$ export VENOM_VAR_token=sample-token
$ venom run tests/venom/first.yml --var base_url=http://127.0.0.1:8080
```

该令牌是为示例虚构的值。切勿把真实凭据写进测试套件。

## 一个 gRPC 服务 {#a-grpc-service}

一个很小的 gRPC 服务器，提供标准健康服务 `grpc.health.v1.Health`，并开启了服务器反射。grpc executor通过反射访问服务器，因此服务器必须启用反射。第一个测试检查服务名为空的 `Check` 返回 `SERVING`，第二个测试检查未知服务名返回状态 `NotFound`。

请在示例所在的文件夹中运行。[在 GitHub 上打开示例](https://github.com/pluries/venom/tree/master/examples/grpc-service)。

```bash
$ go run .
$ venom run tests/venom/first.yml --var grpc_address=127.0.0.1:50051
```

## 在您自己的项目中设置 {#set-it-up-in-your-own-project}

想让 Claude Code 为您自己的服务写出这样的第一个测试套件，请安装 `venom-pluries` 技能。页面[在 Claude Code 中使用](skill.html)说明了方法。
