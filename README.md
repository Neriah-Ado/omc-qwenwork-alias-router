<p align="center">
  <img src="assets/logo.png" width="96" height="96" alt="OMC QwenWork Alias Router logo">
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
  Client-prefixed model aliases for
  <a href="https://github.com/router-for-me/CLIProxyAPI">CLIProxyAPI</a>
  and <a href="https://github.com/WizisCool/oh-my-cpa">Oh-My-CPA</a>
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

OMC QwenWork Alias Router publishes stable, client-prefixed aliases for models exposed by an existing QwenWork OAuth provider. It does not start another process, proxy HTTP traffic, or duplicate QwenWork credentials. A request for an alias is rewritten by CPA's model router and executed by the existing `qwenwork` provider.

## Why this plugin

CLIProxyAPI applies OAuth model aliases before appending static models returned by some plugin providers. The QwenWork OAuth plugin publishes a static model catalog, so global `oauth-model-alias` entries are not enough to expose aliases for those models.

This plugin registers the aliases as its own static model catalog and implements `ModelRouter` to send each alias directly to the matching `qwenwork/<model>` source. The result is a native CPA route without an extra OpenAI-compatible hop.

## Alias format

| Client | Alias | Upstream model |
| --- | --- | --- |
| QwenWork | `qwenwork--flash` | `qwenwork/flash` |
| QwenWork | `qwenwork--pro` | `qwenwork/pro` |
| QwenWork | `qwenwork--glm-5.3` | `qwenwork/glm-5.3` |
| QwenWork | `qwenwork--step-5-preview` | `qwenwork/step-5-preview` |

The full catalog contains 14 aliases. Display names use the form `QwenWork · Model Name`.

## Requirements

- CLIProxyAPI `v8.1.15` or newer with dynamic plugin support.
- An active QwenWork OAuth credential and the QwenWork OAuth plugin that registers provider `qwenwork`.
- Go `1.27.1+` with `CGO_ENABLED=1` only when building from source.

## Installation

Add the OMC community source to your CPA configuration:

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

Install `omc-qwenwork-alias-router` from the plugin store. The plugin store identifier and native library name are `omc-qwenwork-alias-router`; the routed provider remains `qwenwork`.

## Configuration

The plugin has no user-facing configuration fields. It always routes the 14 documented aliases to the existing `qwenwork` provider.

## Development

The implementation lives in [`go/`](go/).

```sh
cd go
go mod download
GOPROXY=off GOSUMDB=off go test ./...
GOPROXY=off GOSUMDB=off go vet ./...
CGO_ENABLED=1 go build -buildmode=c-shared -o ../build/omc-qwenwork-alias-router.so .
```

Use `.dylib` on macOS and `.dll` on Windows. `build/` is ignored by Git.

Pushing a `v*` tag builds six platform archives, `checksums.txt`, and the public `omc-qwenwork-alias-router.omc.json` declaration through GitHub Actions.

## Project structure

```text
assets/logo.png       Plugin store logo
go/                   Go/cgo implementation and tests
go/assets/            Embedded logo and OMC declaration
docs/USAGE.md         Installation and operations guide
.github/workflows/    Build and release workflow
```

## License

[MIT](LICENSE)
