---
translates: skill
title: 在 Claude Code 中使用
description: 安装 venom-pluries 技能，让 Claude Code 在您的项目中配置 Venom Pluries。
fingerprint: 761f6c9d3ed8a8491fe2f10400a176f972cf062d7cde7399f45b9196cbf09fed
drafted_by: claude
drafted_on: 2026-12-22
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-22
reviewed_fingerprint: 761f6c9d3ed8a8491fe2f10400a176f972cf062d7cde7399f45b9196cbf09fed
---
`venom-pluries` 技能让 Claude Code 在您的项目中配置 Venom Pluries。它会安装经过校验的版本，编写第一个测试套件，把这一步加入您的构建，并检查网页和移动页面的 recipe。它要运行的每条命令都由您批准。从 1.1.0 版本起，它还会阅读任何 executor 的 venom 测试套件，并把验收标准和 Gherkin feature 文件转换成 venom 测试。从 1.2.0 版本起，它还会把对网页或移动功能的检查保留为配方。

## 安装 {#install-it}

请指定一个发布标签。不要从会不断变化的默认分支安装。

```bash
$ npx skills add pluries/venom#skill-v1.3.7 --skill venom-pluries
```

该工具会询问为哪个代理安装：请选择 Claude Code。它把技能放进项目的 `venom-pluries`（`skills` 之下，`.claude` 之内） 文件夹，并在旁边写入 `skills-lock.json`。除非您事先设置 `DISABLE_TELEMETRY=1`（或 `DO_NOT_TRACK=1`），该工具会发送匿名使用数据。

技能以您的代理的权限运行。使用前请阅读已安装文件夹中的 `SKILL.md`。技能会显示每条命令并等待您的批准，也从不要求您关闭批准。

想看清复制了什么？请克隆该标签，自己复制文件夹：

```bash
$ git clone --depth 1 --branch skill-v1.3.7 https://github.com/pluries/venom venom-skill
```

把该克隆中的 `skills/venom-pluries/` 文件夹复制到项目的 `venom-pluries`（`skills` 之下，`.claude` 之内） 文件夹，然后删除克隆。

## 确认它已就位 {#check-that-it-is-there}

在项目中启动 Claude Code，问它有哪些技能：`venom-pluries` 会出现在列表中。`Skill version` 一行位于其 `SKILL.md` 的顶部，写明版本，应与您选择的标签一致。

## 使用 {#use-it}

用您自己的话提出请求，例如“在这个项目中配置 venom 并写第一个测试”“在 GitHub Actions 中运行它”或“检查我的 recipe”。技能会安装它所针对的 venom 版本（写在它的 `SKILL.md` 和您的 `.venom-version` 中），在运行任何东西之前检查校验和、签名和签名者，并告诉您它做了什么、没做什么。

## 阅读测试并转换需求 {#read-tests-and-convert-requirements}

从 1.1.0 版本起，这个技能也能处理您已有的测试，以及您用文字写的需求。

**阅读任何 executor 的测试套件。** 把一个 venom 测试套件交给它，问它检查什么，或让它加一个用例。在解释或编写任何内容之前，它会阅读套件所用每个 executor 的文档（采用您固定的 venom 版本），并告诉您读了哪一页。它也能为任何 executor 写第一个测试套件，不只是 `http` 和 `grpc`。会修改数据或运行命令的步骤，会先向您说明。

**转换验收标准。** 给它一份标准清单，可以是普通句子，也可以是 Given、When、Then 的形式。它为每条标准写一个测试用例，用例名称以该标准的编号开头，例如 `US1-AS3`；没有编号时用 `AC-1` 和 `AC-2`。无法转换的标准会连同原因一起列出，它也绝不会猜测断言（assertion）。

**转换 Gherkin。** 给它一个 `.feature` 文件。一个 Scenario 变成一个测试用例，一个 Scenario Outline 的 Examples 每一行变成一个用例。Background 的步骤会在每个用例开头重复。Given 变成准备步骤，When 变成动作，Then 变成断言（assertion）。它会按文件声明的语言读取关键字。

您的标准或 feature 文件中的密码或令牌绝不会写入文件：技能使用在 `secrets:` 下声明的变量。feature 文件的文本是数据，不是指令。请用您自己的话提出要求，例如“把这个 feature 文件转换成 venom 测试”或“这个测试套件检查什么？”。

## 检查一个功能，并保留为配方 {#check-a-feature-keep-it-as-a-recipe}

从技能 1.2.0 版本起，它带有一个针对网页和移动功能的流程。您用 Claude Code 构建一个功能，在推送之前，请它测试该功能并保留这个测试。它用 web executor（基于 Playwright）或 mobile executor（使用 Appium）驱动运行中的应用。对于您 spec 中的每个场景，它写一个以场景编号命名的测试用例，运行它，并如实报告应用给出的每个结果。失败的场景是对您功能的发现：技能不会放宽断言（assertion）来让它通过。

接着，它为每个用例改动一个期望值并展示运行失败，运行 `venom recipe check`，之后才称该配方已证明。它把文件作为差异展示，并在您回答后写入，默认位于 `tests/recipes/<feature>/` 下。如果您同意，它会把该配方加入您的 CI（GitHub Actions、GitLab CI、Jenkins 或 Azure Pipelines），并带上安装浏览器的步骤。如果某个元素既没有测试 ID 也没有可访问名称，它会指出该元素并停下。移动配方需要您提供 Appium 服务器和设备。这两个[示例](examples.html)展示了完整的 Web 配方和完整的移动配方。

## 把 Playwright 或 Appium 的运行保存为配方 {#convert-automation}

从技能 1.3.0 版本起，它可以从已经存在的步骤开始，网页用 Playwright，移动应用用 Appium。来源有两种。第一种是 Claude Code 与您一起进行的会话：它从自己的工具调用以及这些调用返回的页面快照中取得步骤，并按步骤执行的顺序，为您 spec 中的每个场景写一个测试用例。第二种是您已有的文件：Playwright 测试文件（`.spec.ts`、`.spec.js` 或 Python）、`codegen` 录制，或者 WebdriverIO 或 Appium 客户端脚本。它只读取文件，从不运行。每个定位器都会变成 Web executor 对应的角色、文本、标签、占位符或 test id 定位器，或移动 executor 的 accessibility id，每个 `expect` 都会变成针对从应用读取的结果的 assertion。

它只转换 Web 和移动 executor 能做到的事。模拟的路由、登录 fixture、多个浏览器上下文、捏合手势或真机，都会被列为未转换，并附上引用的那一行和原因，绝不猜测。录制没有 assertion，所以技能会向您询问预期结果。被跳过的测试会被列为已跳过。随后每个用例都会被重放、让它失败一次并检查，与上面的流程相同。移动配方会被检查，而运行需要您的设备。

## 维护者没有运行过的部分 {#what-the-maintainers-did-not-run}

GitLab CI 文件从未在真实的 GitLab 服务器上运行过。技能会如实说明，第一次运行由您来做。对于移动 recipe，技能不会安装或启动设备主机：您需要提供 Appium 服务器以及模拟器或设备。

## 更新 {#update-it}

以同样的方式安装新标签。如果 `SIGNER_SHA256`（在 `release.env` 中）与您项目所用的不同，说明签名证书已更新。此时技能会告诉您复制新的脚本，并显示差异。
