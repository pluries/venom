---
translates: examples
title: 示例
description: Venom Pluries 测试套件的可运行示例：一个 HTTP API、一个 gRPC 服务、一个 Web 配方和一个移动配方。
fingerprint: 32255f72fe5fccb81ce8d535b0b1fbf44d2962758cc8c676adb80982ecaf6683
drafted_by: claude
drafted_on: 2026-12-10
status: machine-drafted
---
几个小示例展示了 Venom Pluries 测试套件的样子：针对 HTTP API 和 gRPC 服务的第一个测试套件，以及针对网页和移动应用的配方。每个示例都是独立的文件夹，附带说明运行方法的 README。其中的数据都是虚构的。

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

## 一个 Web 配方 {#a-web-recipe}

一个很小的网页，有标题、输入框、Add 按钮和列表，它的四个场景写在一份 spec 中，还有一个用 `web` 执行器（基于 Playwright）证明它们的配方。每个测试用例都以其场景的编号开头。元素通过测试 ID 查找，页面地址是一个变量。您需要 Go 和 Playwright 浏览器，每台机器安装一次。[在 GitHub 上打开示例](https://github.com/pluries/venom/tree/master/examples/web-recipe)。

```bash
$ go run .
$ venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081
$ venom recipe check --specs-dir specs --coverage items-page tests/venom
```

运行在一台机器上用了约 7 秒。要证明配方会失败，请在副本中改动一个期望值并运行该副本；README 说明了方法。检查会把每个场景列为已证明。

## 一个移动配方 {#a-mobile-recipe}

Flutter 计数器应用的配方，包含它的两个场景以及 Android 和 iOS 的变量示例。`mobile` 执行器通过 Appium 3 服务器驱动应用。服务器、设备以及（iOS 模拟器所需的）通过 SSH 访问的 Mac 都由您提供；venom 不会安装或启动其中任何一项。[在 GitHub 上打开示例](https://github.com/pluries/venom/tree/master/examples/mobile-recipe)。

```bash
$ venom recipe check --specs-dir specs --coverage counter-app tests/venom
$ venom run --var-from-file ios.vars.yml tests/venom/counter.yml
```

检查不需要设备。该配方于 2026-11-18 在 iOS 26.5 和 Android 14 上运行过，本示例没有重新运行。

## 在您自己的项目中设置 {#set-it-up-in-your-own-project}

想让 Claude Code 为您自己的服务写出这样的第一个测试套件，请安装 `venom-pluries` 技能。页面[在 Claude Code 中使用](skill.html)说明了方法。 Claude Code 还可以在运行中的应用里检查新功能，并把检查保留为配方：见同一页面。
