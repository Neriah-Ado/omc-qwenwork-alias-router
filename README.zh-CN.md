<p align="center">
  <img src="assets/logo.png" width="96" height="96" alt="OMC QwenWork Alias Router 标识">
</p>

<h1 align="center">OMC QwenWork Alias Router</h1>

<p align="center">
  <a href="https://github.com/WizisCool/oh-my-cpa">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/WizisCool/oh-my-cpa/main/web/src/assets/brand/omc-wordmark-dark.svg">
      <img src="https://raw.githubusercontent.com/WizisCool/oh-my-cpa/main/web/src/assets/brand/omc-wordmark-light.svg" alt="Oh-My-CPA" height="22">
    </picture>
  </a>
</p>

<p align="center">
  为 <a href="https://github.com/router-for-me/CLIProxyAPI">CLIProxyAPI</a> 与
  <a href="https://github.com/WizisCool/oh-my-cpa">Oh-My-CPA</a> 提供带客户端前缀的 QwenWork 模型别名
</p>

<p align="center">
  <a href="https://github.com/Neriah-Ado/omc-qwenwork-alias-router/releases"><img src="https://img.shields.io/github/v/release/Neriah-Ado/omc-qwenwork-alias-router?label=release" alt="Release"></a>
  <a href="https://github.com/Neriah-Ado/omc-qwenwork-alias-router/actions/workflows/build.yml"><img src="https://github.com/Neriah-Ado/omc-qwenwork-alias-router/actions/workflows/build.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/CLIProxyAPI-v8.1.15+-4f46e5" alt="CLIProxyAPI v8.1.15+">
  <img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT license">
</p>

<p align="center">
  <a href="README.md">English</a> · <a href="README.zh-CN.md">简体中文</a>
</p>

OMC QwenWork Alias Router 为现有 QwenWork OAuth provider 暴露的模型生成稳定、带客户端前缀的别名。插件不启动独立进程，不代理 HTTP 流量，也不复制 QwenWork 凭据。别名请求由 CPA 的模型路由改写后，直接交给现有 `qwenwork` provider 执行。

## 为什么需要这个插件

CLIProxyAPI 会先应用 OAuth 模型别名，再追加部分插件 provider 返回的静态模型。QwenWork OAuth 插件发布的是静态模型目录，因此全局 `oauth-model-alias` 不足以暴露这些模型的别名。

本插件将别名注册为自身的静态模型目录，并通过 `ModelRouter` 把每个别名直接路由到对应的 `qwenwork/<model>` 源模型。整个链路使用 CPA 原生路由，不增加 OpenAI 兼容转发层。

## 别名格式

| 客户端 | 别名 | 上游模型 |
| --- | --- | --- |
| QwenWork | `qwenwork--flash` | `qwenwork/flash` |
| QwenWork | `qwenwork--pro` | `qwenwork/pro` |
| QwenWork | `qwenwork--glm-5.3` | `qwenwork/glm-5.3` |
| QwenWork | `qwenwork--step-5-preview` | `qwenwork/step-5-preview` |

完整目录包含 14 个别名，显示名统一为 `QwenWork · 模型名称`。

## 环境要求

- CLIProxyAPI `v8.1.15` 或更新版本，并启用动态插件。
- 已配置有效 QwenWork OAuth 凭据，以及注册 `qwenwork` provider 的 QwenWork OAuth 插件。
- 仅从源码构建时需要 Go `1.27.1+` 和 `CGO_ENABLED=1`。

> **前置条件**：本插件只注册别名，不提供 QwenWork OAuth 能力。若尚未安装并配置 `qwenwork` provider，别名会出现在模型列表中，但请求会失败。请先完成 QwenWork OAuth 插件的安装与凭据配置。

## 安装

将 OMC 社区源加入 CPA 配置：

```yaml
plugins:
  enabled: true
  dir: /path/to/plugins
  store-sources:
    - https://raw.githubusercontent.com/omc-community/omc-plugins/main/community.json
  configs:
    omc-qwenwork-alias-router:
      enabled: true
```

在插件商店安装 `omc-qwenwork-alias-router`。商店标识和动态库名称均为 `omc-qwenwork-alias-router`，最终路由 provider 仍为 `qwenwork`。

## 配置

插件没有用户可配置字段，始终将目录中的别名路由到现有 `qwenwork` provider。宿主可能显示一个仅供目录注册使用的 `qwenwork-alias` provider；它不是可执行上游，误路由到该 provider 的请求会快速返回 502，而不会被转发到其他服务。

别名目录来自 [`go/catalog.json`](go/catalog.json) 中记录的上游快照。每周一次的 CI 检查会将快照与上游模型目录比较；发现新增、删除或元数据变化时，需要更新快照及其来源提交信息。

## 开发

实现位于 [`go/`](go/)。

```sh
cd go
go mod download
GOPROXY=off GOSUMDB=off go test ./...
GOPROXY=off GOSUMDB=off go vet ./...
CGO_ENABLED=1 go build -buildmode=c-shared -o ../build/omc-qwenwork-alias-router.so .
```

macOS 使用 `.dylib`，Windows 使用 `.dll`。`build/` 已被 Git 忽略。

检查别名快照是否仍与上游目录一致（需要网络）：

```sh
python3 .github/scripts/check_upstream_catalog.py --ref main
```

推送 `v*` 标签后，GitHub Actions 会构建 6 个平台压缩包、`checksums.txt` 和公开声明文件 `omc-qwenwork-alias-router.omc.json`。

## 项目结构

```text
assets/logo.png      插件商店标识
go/                  Go/cgo 实现与测试
go/assets/           内嵌标识与 OMC 声明
docs/USAGE.md        安装与运维指南
.github/workflows/   构建与发布工作流
```

## 更新日志

发布说明维护在 [CHANGELOG.md](CHANGELOG.md)。

## 许可证

[MIT](LICENSE)
