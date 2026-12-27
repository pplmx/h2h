# Development

Requires Go 1.26 or newer.

## Setup

```shell
git clone https://github.com/pplmx/h2h.git
cd h2h
make init
```

## Common commands

| Command | Purpose |
| --- | --- |
| `make init` | Download Go modules without modifying `go.mod` |
| `make build` | Build `bin/h2h` |
| `make test` | Run all tests with the race detector |
| `make lint` | Run `go vet` and check `gofmt` formatting |
| `make fmt` | Format the code with `gofmt` |
| `make bench` | Run benchmarks |
| `make image` | Build the container image (requires Docker) |

## Tests

- `internal/convert_test.go` covers front matter parsing and writing, format
  conversion, key mappings, timezone handling, configuration validation, and
  atomic file output, body newline idempotence, nested timestamps, path
  validation, and front matter fidelity.
- `cmd/root_test.go` covers CLI path validation, extension normalization, and
  non-duplicated error reporting.
- `tests/integration_test.go` covers directory conversion, concurrency, edge
  cases, and benchmarks.

Run the focused tests while iterating:

```shell
go test ./internal -run TestConvertFrontMatter
```

## Releases

Pushing a `v*.*.*` tag runs the release and container workflows. Release notes
are generated from Conventional Commits and published on GitHub Releases; the
repository does not maintain a generated changelog file. Write commit messages
as [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) so
the generated notes remain useful.

## Container check

The CI workflow builds the container image and runs a real conversion with
`--timezone Asia/Shanghai` to verify embedded timezone data and non-root
execution.
