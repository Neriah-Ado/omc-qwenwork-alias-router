# Contributing to OMC QwenWork Alias Router

`omc-qwenwork-alias-router` is part of the [Oh-My-CPA](https://github.com/WizisCool/oh-my-cpa) ecosystem. It publishes client-prefixed QwenWork model aliases and routes them to an existing QwenWork OAuth provider.

## Local development

Prerequisites:

- Go 1.27.1+ with `CGO_ENABLED=1`
- `gcc` or an equivalent C toolchain
- Python 3 for release tooling

```bash
cd go
go mod download
GOPROXY=off GOSUMDB=off go test ./...
GOPROXY=off GOSUMDB=off go vet ./...
CGO_ENABLED=1 go build -buildmode=c-shared -o ../build/omc-qwenwork-alias-router.so .
```

Use `.dylib` on macOS and `.dll` on Windows.

The embedded model catalog is a pinned snapshot of `wangxiaoshuai136/cpa-plugin-qwork-oauth`. When upstream changes, update `go/catalog.json`, including its source commit metadata, and run:

```bash
python3 .github/scripts/check_upstream_catalog.py --ref main
```

## Commit guidelines

Commits follow the Oh-My-CPA Conventional Commits style:

```text
<type>(<scope>): <imperative subject>
```

Recommended scopes: `models`, `router`, `resources`, `registry`, `readme`, `tooling`, `release`.

For non-trivial changes, record:

1. Why the change is needed.
2. What changed.
3. What was intentionally excluded.
4. How the change was verified.

Update `CHANGELOG.md` for user-visible changes and keep its latest version aligned with `go/assets/omc.json` and `go/dispatch.go`.

## Quality standards

- Keep unit tests offline and hermetic.
- Do not add live network calls to tests.
- Model IDs used for CPA routing must be lowercase.
- Do not commit credentials, tokens, auth files, or local configuration.
- Keep English and Chinese documentation in sync.

## Security

Never commit access tokens, refresh tokens, credential files, or API keys. Report security issues privately through GitHub Security Advisories.
