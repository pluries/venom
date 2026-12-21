---
translates: examples
title: 示例
description: Venom Pluries 测试套件的可运行示例：一个 HTTP API、一个 gRPC 服务、一个 Web 配方、一个 Angular 应用配方和一个移动配方。
fingerprint: 42393b5e50e93ddfb2e66f1baa7d0e47f2d0e0f8276ddbd84197d66881261982
drafted_by: claude
drafted_on: 2026-12-17
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-21
reviewed_fingerprint: 42393b5e50e93ddfb2e66f1baa7d0e47f2d0e0f8276ddbd84197d66881261982
---
几个小示例展示了 Venom Pluries 测试套件的样子：针对 HTTP API 和 gRPC 服务的第一个测试套件，以及针对网页、Angular 单页应用和移动应用的配方。每个示例都是独立的文件夹，附带说明运行方法的 README。其中的数据都是虚构的。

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

一个很小的网页，有标题、输入框、Add 按钮和列表，它的四个场景写在一份 spec 中，还有一个用 `web` executor（基于 Playwright）证明它们的配方。每个测试用例都以其场景的编号开头。元素通过测试 ID 查找，页面地址是一个变量。您需要 Go 和 Playwright 浏览器，每台机器安装一次。[在 GitHub 上打开示例](https://github.com/pluries/venom/tree/master/examples/web-recipe)。

```bash
$ go run .
$ venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081
$ venom recipe check --specs-dir specs --coverage items-page tests/venom
```

运行在一台机器上用了约 7 秒。要证明配方会失败，请在副本中改动一个期望值并运行该副本；README 说明了方法。检查会把每个场景列为已证明。

## 一个 Angular 应用 {#an-angular-app}

一个小型 Angular 单页应用，有两条路由和一个在页面打开后才到达的任务列表，它的六个场景写在一份 spec 中，还有证明它们的配方。内容在浏览器中绘制，因此配方用 `waitFor` 等待数据，按角色、可访问名称和测试 ID 查找元素，跟随应用自己的路由器，并断言地址和标题，还会在历史记录中后退。您需要 Node 22.22.3 或更新版本（Angular 22 命令行要求），以及 Playwright 浏览器。[在 GitHub 上打开示例](https://github.com/pluries/venom/tree/master/examples/angular-recipe)。

```bash
$ npm install
$ npx ng serve
$ venom run tests/venom/tasks-app.yml --var appUrl=http://127.0.0.1:4200
$ venom recipe check --specs-dir specs --coverage tasks-app tests/venom
```

六个用例中的每一个都在自己的反向对照中失败了，检查会把每个场景列为已证明。README 说明了运行了什么以及日期。

## 一个移动配方 {#a-mobile-recipe}

Flutter 计数器应用的配方，包含它的两个场景以及 Android 和 iOS 的变量示例。`mobile` executor通过 Appium 3 服务器驱动应用。服务器、设备以及（iOS 模拟器所需的）通过 SSH 访问的 Mac 都由您提供；venom 不会安装或启动其中任何一项。[在 GitHub 上打开示例](https://github.com/pluries/venom/tree/master/examples/mobile-recipe)。

```bash
$ venom recipe check --specs-dir specs --coverage counter-app tests/venom
$ venom run --var-from-file ios.vars.yml tests/venom/counter.yml
```

检查不需要设备。该配方于 2026-11-18 在 iOS 26.5 和 Android 14 上运行过，并于 2026-12-13 为本示例重新运行，使用 Android 14 模拟器和 iOS 26.5 模拟器：两个用例均通过。应用是手动安装到设备上的，因此 executor 自行通过 `mobile.ssh` 复制应用的路径没有被执行到。

该次运行的报告，其中打开了某一步骤的 Attachments 标签页（屏幕的视图层级和设备截图）：

![移动配方的 HTML 报告：某一步骤的 Attachments 标签页，含视图层级和设备截图](../../examples/mobile-recipe/report.png)

该示例还有第二个应用，一个小型笔记列表：一个 Add 按钮、一个计数，以及每条笔记上的“完成”开关和删除按钮，配有一份规范和一份包含五个用例的配方（`US2-AS1` 至 `US2-AS5`）。2026-12-17，该配方在 Android 14 模拟器和 iOS 26.5 模拟器上通过，每个平台的五个反向对照都在各自的用例上失败。该应用有意不设文本框：Flutter 向 Android 暴露文本框的方式是提示（hint），而不是无障碍 ID，因此配方找不到它。没有为这份配方制作报告截图，应用是手动安装的。

## HTML 报告 {#the-html-report}

Venom 可以把结果写成一个 HTML 文件。在运行命令后加上 `--html-report --output-dir results`，然后在浏览器中打开 `results/test_results.html`：左边是套件，右边是各个用例及其结果，以及每一步的标签页。单个文件便于发给同事，或与构建一起保存。`--format` 的帮助里没有列出它，`--format html` 会被拒绝：报告有自己的选项。

```bash
$ venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081 --html-report --output-dir results
```

![Web 配方的 HTML 报告：四个用例，全部通过](../../examples/web-recipe/report.png)

这是上面 Web 配方的报告，于 2026-12-11 在一个中立的文件夹中截取。

## 在您自己的项目中设置 {#set-it-up-in-your-own-project}

想让 Claude Code 为您自己的服务写出这样的第一个测试套件，请安装 `venom-pluries` 技能。页面[在 Claude Code 中使用](skill.html)说明了方法。 Claude Code 还可以在运行中的应用里检查新功能，并把检查保留为配方：见同一页面。
