# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Initial CLI skeleton with cobra
- `config show` and `config set` commands
- `login` and `logout` commands
- `pages list`, `pages get`, `pages publish` commands
- `modules list` command
- `versions` command
- JSON output mode (`--json`)
- Config file with env var overrides (`MAGCLI_*`)
- Magnolia HTTP client with basic/bearer auth support
