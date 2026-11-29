---
translates: docker
title: Docker 镜像
description: 如何通过 Docker 镜像运行 venom。
fingerprint: 2a582d8f313a62df7f52aa3c1d0c781d3e9055563c3341da4603d4c31d0b18ed
drafted_by: claude
drafted_on: 2026-11-28
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-11-28
reviewed_fingerprint: 2a582d8f313a62df7f52aa3c1d0c781d3e9055563c3341da4603d4c31d0b18ed
---
# Docker 镜像 {#docker-image}

您不必在本地安装（和更新）Venom，也可以用下面的命令将 Venom 作为 Docker 镜像启动。
此分支的镜像是 `ghcr.io/pluries/venom`。

假设您的测试套件（testsuite）位于当前目录下的 `./tests` 目录中，测试库位于 `./tests/lib` 下，那么结果将保存在 `results` 目录中。

```bash
$ mkdir -p results
$ docker run --mount type=bind,source=$(pwd)/tests,target=/workdir/tests --mount type=bind,source=$(pwd)/results,target=/workdir/results ghcr.io/pluries/venom:latest
```

每个发布版本还有自己的镜像标签，例如 `ghcr.io/pluries/venom:v1.5.0-pluries.1`。请在流水线中使用发布标签，这样镜像就不会在您不知情的情况下发生变化。

镜像有意以 root 身份运行。`tests` 和 `results` 文件夹是从您的机器绑定挂载的，没有 root 权限的用户无法写入不属于自己的文件夹。
