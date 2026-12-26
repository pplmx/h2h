# Development

Requires Go 1.24 or newer.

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
  atomic file output.
- `tests/integration_test.go` covers directory conversion, concurrency, edge
  cases, and benchmarks.

Run the focused tests while iterating:

```shell
go test ./internal -run TestConvertFrontMatter
```

## Releases

Pushing a `v*.*.*` tag runs the release and container workflows. Changelog
sections are generated from Conventional Commits; add notable changes under
the `Unreleased` heading in `CHANGELOG.md` as part of your change.
