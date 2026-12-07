# Changelog

All notable changes to this project are documented in this file.

## [0.1.2] - 2026-12-08

### Added

- Added a pinned QwenWork model catalog snapshot with upstream repository, path, commit, and date metadata.
- Added an upstream catalog comparison tool and a weekly GitHub Actions check to detect model additions, removals, and metadata drift.
- Expanded Go, Python, and native ABI tests for catalog integrity, routing, prerequisites, and fail-fast behavior.

### Changed

- Alias definitions are now generated from the embedded catalog snapshot instead of a separate hardcoded list.
- Executor methods, including token counting, now fail fast with HTTP 502 and guidance to configure the QwenWork OAuth provider.
- Store descriptions and user documentation now state that the `qwenwork` OAuth provider is a prerequisite.
- Documented the host-visible `qwenwork-alias` provider and its routing-only behavior.

### Compatibility

- The 14 public aliases and their upstream model mappings are unchanged.
- An existing QwenWork OAuth provider registered as `qwenwork` is still required.

[0.1.2]: https://github.com/Neriah-Ado/omc-qwenwork-alias-router/releases/tag/v0.1.2
