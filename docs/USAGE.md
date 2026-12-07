# Usage

## Scope

`omc-qwenwork-alias-router` is a routing-only plugin. It does not authenticate to QwenWork, store credentials, or execute upstream requests itself. It requires an existing QwenWork OAuth provider registered as `qwenwork`.

Install and configure that provider before enabling this plugin. Otherwise the aliases can be listed while requests fail because no upstream provider is available.

## Install

1. Add the OMC community source to `config.yaml`:
   ```yaml
   plugins:
     enabled: true
     store-sources:
       - https://raw.githubusercontent.com/omc-community/omc-plugins/main/community.json
   ```
2. Install `omc-qwenwork-alias-router` from the plugin store.
3. Enable it:
   ```yaml
   plugins:
     configs:
       omc-qwenwork-alias-router:
         enabled: true
   ```
4. Restart CLIProxyAPI if the host reports that a restart is required.

## Verify

Request the model list and confirm that aliases are present:

```sh
curl http://127.0.0.1:8317/v1/models \
  -H "Authorization: Bearer $CPA_API_KEY"
```

Send a minimal request:

```sh
curl http://127.0.0.1:8317/v1/chat/completions \
  -H "Authorization: Bearer $CPA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"qwenwork--flash","messages":[{"role":"user","content":"ping"}],"max_tokens":16}'
```

The request should be executed by the existing `qwenwork` provider. The response model field may contain the upstream model name returned by QwenWork.

## Alias catalog

| Alias | Source model |
| --- | --- |
| `qwenwork--flash` | `qwenwork/flash` |
| `qwenwork--pro` | `qwenwork/pro` |
| `qwenwork--qwen4-max` | `qwenwork/qwen4-max` |
| `qwenwork--qwen3.8-max-preview` | `qwenwork/qwen3.8-max-preview` |
| `qwenwork--qwen3.8-flash` | `qwenwork/qwen3.8-flash` |
| `qwenwork--minimax-m3.1-flash` | `qwenwork/minimax-m3.1-flash` |
| `qwenwork--glm-5.4` | `qwenwork/glm-5.4` |
| `qwenwork--ling-3.1-flash` | `qwenwork/ling-3.1-flash` |
| `qwenwork--deepseek-flash` | `qwenwork/deepseek-flash` |
| `qwenwork--deepseek-v4-pro` | `qwenwork/deepseek-v4-pro` |
| `qwenwork--glm-5.3` | `qwenwork/glm-5.3` |
| `qwenwork--glm-5.3-flash` | `qwenwork/glm-5.3-flash` |
| `qwenwork--kimi-k3.1-pro` | `qwenwork/kimi-k3.1-pro` |
| `qwenwork--step-5-preview` | `qwenwork/step-5-preview` |

The catalog is generated from the pinned upstream snapshot in `go/catalog.json`. Run `python3 .github/scripts/check_upstream_catalog.py --ref main` to detect upstream additions, removals, or metadata changes. The scheduled CI workflow performs the same check weekly.

The host may display a `qwenwork-alias` provider for catalog registration. This provider intentionally cannot execute requests; a misrouted request returns HTTP 502 with guidance to configure the QwenWork OAuth provider.

## Troubleshooting

- **Aliases are missing**: confirm the plugin is registered and enabled, then refresh the model list or restart CPA.
- **404 or unavailable `qwenwork` provider**: install and configure the QwenWork OAuth plugin first; this alias router does not provide credentials or upstream execution.
- **`unknown qwenwork model`**: confirm the QwenWork OAuth plugin still exposes the source model and that the credential is active.
- **401/403 from QwenWork**: inspect the QwenWork provider credential; this plugin does not change authentication.
- **Alias request falls through**: confirm the client sends the exact alias, including the double hyphen.
