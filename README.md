# h2h: Hexo to Hugo FrontMatter Converter

[![CI](https://github.com/pplmx/h2h/workflows/CI/badge.svg)](https://github.com/pplmx/h2h/actions)

`h2h` is a CLI tool that migrates Markdown posts between Hexo and Hugo by
converting their front matter. It processes every matching Markdown file under
a source directory and writes the converted files to a destination directory.
The directory layout and body bytes are preserved except for the leading
newline policy after the closing front matter delimiter: one or two leading
line breaks are normalized by adding two more (the historical 1→3 and 2→4
layout), while zero or three-or-more leading line breaks are kept as-is, so
repeated conversions are idempotent.

## Features

- Converts between Hexo and Hugo front matter (`hexo2hugo` or `hugo2hexo`)
- Reads and writes YAML (`---`) and TOML (`+++`) front matter
- Maps `permalink`/`slug`, `updated`/`lastmod`, and `sticky`/`weight`;
  numeric `sticky` and `weight` signs are inverted because Hexo ranks higher
  `sticky` first while Hugo ranks lower `weight` first; values outside the
  negatable integer range are rejected instead of overflowing
- Interprets timezone-less dates, including nested maps and lists, in the
  configured `--timezone` (default UTC), independently of the process timezone
- Preserves YAML block scalar content and rejects `null` values that TOML
  cannot represent rather than silently dropping them
- Writes each output atomically, so a failed conversion never truncates an
  existing destination file

## Installation

Requires Go 1.26 or newer.

```shell
go install github.com/pplmx/h2h@latest
```

## Usage

```shell
h2h --src /path/to/hexo/posts --dst /path/to/hugo/posts
```

Convert Hugo TOML front matter back to Hexo YAML:

```shell
h2h --src /path/to/hugo/posts --dst /path/to/hexo/posts \
    --direction hugo2hexo --source-format toml --target-format yaml
```

Interpret Hexo dates in the blog timezone:

```shell
h2h --src source/_posts --dst content/posts --timezone Asia/Shanghai
```

### Options

| Flag | Description | Default |
| --- | --- | --- |
| `--src` | Source directory containing Markdown files (required) | |
| `--dst` | Destination directory for converted files (required) | |
| `--direction` | `hexo2hugo` or `hugo2hexo` | `hexo2hugo` |
| `--source-format` | Source front matter format: `yaml` or `toml` | `yaml` |
| `--target-format` | Target front matter format: `yaml` or `toml` | `yaml` |
| `--file-extension` | File extension to convert (case-insensitive) | `.md` |
| `--max-concurrency` | Maximum concurrent file conversions | number of CPUs |
| `--timezone` | IANA timezone for timezone-less dates, e.g. `Asia/Shanghai` | `UTC` |

### Behaviour

- Front matter delimiters are recognised only on their own line; values that
  contain `---` are no longer truncated.
- Unknown flags, invalid directions or formats, non-positive concurrency, and
  invalid timezones fail immediately with an error and a non-zero exit code.
- Empty/whitespace source or destination paths, a non-directory source, a
  destination that is an existing non-directory file, and using the same path
  for source and destination are rejected before any file is written.
- Invalid files are reported to stderr in sorted path order; valid files are
  still converted. The command exits non-zero if any file failed.
- If the destination directory is inside the source directory, it is skipped
  during the walk so repeated runs do not convert their own output.
- `--file-extension md` and `.md` are equivalent and normalized to `.md`.

See [docs/usage.md](docs/usage.md) and
[docs/troubleshooting.md](docs/troubleshooting.md) for details.

## Development

```shell
git clone https://github.com/pplmx/h2h.git
cd h2h
make init   # download modules
make build  # build bin/h2h
make test   # go test -race ./...
make lint   # go vet and gofmt check
```

See [docs/development.md](docs/development.md) for the full workflow.

## License

Licensed under either of

- Apache License, Version 2.0
  ([LICENSE-APACHE](LICENSE-APACHE) or <http://www.apache.org/licenses/LICENSE-2.0>)
- MIT license
  ([LICENSE-MIT](LICENSE-MIT) or <http://opensource.org/licenses/MIT>)

at your option.

## Contribution

Unless you explicitly state otherwise, any contribution intentionally submitted
for inclusion in the work by you, as defined in the Apache-2.0 license, shall be
dual licensed as above, without any additional terms or conditions.

See [CONTRIBUTING.md](CONTRIBUTING.md).
