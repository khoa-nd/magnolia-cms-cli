# magcli

A command-line tool for interacting with [Magnolia CMS](https://www.magnolia-cms.com/) instances.

## Installation

### From source

```sh
go install github.com/khoanguyen/magcli/cmd/magcli@latest
```

### Build locally

```sh
make build        # outputs to bin/magcli
make install      # installs to $GOPATH/bin
```

## Quick start

```sh
# Point at your Magnolia instance
magcli config set --base-url http://localhost:8080/magnoliaAuthor

# Authenticate
magcli login --username superuser --password superuser

# List pages
magcli pages list

# Get page details as JSON
magcli pages get /home --json
```

## Commands

| Command                | Description                              |
|------------------------|------------------------------------------|
| `config show`          | Display current configuration            |
| `config set`           | Set configuration values                 |
| `login`                | Authenticate with Magnolia               |
| `logout`               | Clear stored credentials                 |
| `pages list`           | List pages in the website workspace      |
| `pages get <path>`     | Get details of a page                    |
| `pages publish <path>` | Publish a page                           |
| `modules list`         | List installed Magnolia modules          |
| `versions`             | Show CLI and Magnolia version info       |

### Global flags

| Flag       | Description                                  |
|------------|----------------------------------------------|
| `--config` | Override config file path                    |
| `--json`   | Output as JSON (where supported)             |
| `--help`   | Help for any command                         |

## Architecture

```
cmd/magcli/          Entry point
internal/
  cli/               Cobra command wiring, shared state, output helpers
  config/            Config schema, load/save, env overrides, validation
  magnolia/          HTTP client, API types, auth helpers
  version/           Build-time version info (injected via ldflags)
```

### Design principles

- **Separation of concerns**: CLI commands in `internal/cli/` know nothing about HTTP. The Magnolia client in `internal/magnolia/` knows nothing about cobra. Config is its own package.
- **Testability**: Commands use a `State` struct with injectable writers and config path. The Magnolia client uses `httptest` servers in tests. No global state.
- **Extensibility**: Adding a new command group (e.g., `assets`, `templates`) means adding a new `cmd_*.go` file in `internal/cli/` and new methods in `internal/magnolia/`.

## Configuration

Config is stored as JSON at the OS config directory:

| OS      | Default path                                         |
|---------|------------------------------------------------------|
| macOS   | `~/Library/Application Support/magcli/config.json`   |
| Linux   | `~/.config/magcli/config.json`                       |
| Windows | `%APPDATA%\magcli\config.json`                       |

Override with `--config /path/to/config.json`.

### Environment variable overrides

All config values can be overridden with environment variables:

| Variable            | Config field |
|---------------------|-------------|
| `MAGCLI_BASE_URL`   | `base_url`  |
| `MAGCLI_USERNAME`   | `username`  |
| `MAGCLI_PASSWORD`   | `password`  |
| `MAGCLI_TOKEN`      | `token`     |
| `MAGCLI_AUTH_TYPE`  | `auth_type` |

Environment variables take precedence over config file values.

## Development

### Prerequisites

- Go 1.22+
- [golangci-lint](https://golangci-lint.run/) (for linting)
- [goreleaser](https://goreleaser.com/) (for releases)

### Build and test

```sh
make            # lint + test + build
make test       # run tests with race detector
make lint       # run golangci-lint
make build      # compile binary
make clean      # remove build artifacts
```

### Release

```sh
make snapshot   # test goreleaser locally
git tag v0.1.0 && git push --tags  # trigger release
```

## License

MIT - see [LICENSE](LICENSE).
