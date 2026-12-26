# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

### Added

- Add `--timezone` flag to interpret timezone-less YAML and TOML dates in an
  IANA timezone (default UTC), keeping the wall-clock time and emitting an
  explicit offset.
- Add unit tests covering TOML front matter, key mappings, delimiters,
  timezone handling, configuration validation, and atomic output.

### Changed

- Preserve numeric ordering when mapping `sticky` to Hugo `weight` and back by
  negating the value (Hexo ranks higher values first, Hugo lower values first).
- Detect conflicting front matter keys after mapping instead of silently
  overwriting one of them.
- CI uses `go-version-file`, runs `go vet`, `gofmt` check, and `go test -race`.
- Replace the incomplete Dockerfile with a multi-stage build; fix Docker
  workflow tag matching and permissions; run the image with `--help` smoke test.
- Build from the repository without running `go get -u` in `make init`.

### Fixed

- Read TOML front matter delimited by `+++` and write TOML output with `+++`
  delimiters.
- Parse front matter delimiters only on their own line so values containing
  `---` are not truncated.
- Reject invalid conversion direction, formats, non-positive concurrency, and
  empty file extension instead of failing silently or hanging.
- Write output through a temporary file and rename on success so a failed
  conversion does not truncate or delete an existing destination file.
- Skip the destination directory when it is inside the source directory to
  avoid converting previous output recursively.

## [0.1.2](https://github.com/pplmx/h2h/compare/v0.1.1..v0.1.2) - 2025-03-22

### 🚀 Features

- *(convert)* Optimize file processing and error handling - ([527398d](https://github.com/pplmx/h2h/commit/527398d6333ef321b635c12cee01b57640c2e554))
- *(convert)* Optimize and refactor the conversion process - ([5f96181](https://github.com/pplmx/h2h/commit/5f961811d32819eba1a6595a5cc343ec9996ff3e))

### 🚜 Refactor

- Improve code structure and readability - ([e8b5906](https://github.com/pplmx/h2h/commit/e8b5906d6279a4ef8960c724f2fd007ad5afb5bd))
- Improve code structure and maintainability - ([8eadcd4](https://github.com/pplmx/h2h/commit/8eadcd48ff97c62f7e6d9c79cd816b0abeb87bec))
- Reorganize and optimize conversion logic - ([abfa627](https://github.com/pplmx/h2h/commit/abfa62729fd73802e77f113bec44067907667e9d))

### Build

- *(deps)* Update the package - ([8234fd5](https://github.com/pplmx/h2h/commit/8234fd57dbf968881298a1956eec5df433694aac))

## [0.1.1](https://github.com/pplmx/h2h/compare/v0.1.0..v0.1.1) - 2025-01-23

### 🚀 Features

- *(convert)* Add support for Hexo sticky posts - ([d826ff3](https://github.com/pplmx/h2h/commit/d826ff3dbe9cc6d57e786624c402de5d98255eed))

## New Contributors (0.1.1) ❤️

- @github-actions[bot] made their first contribution

## [0.1.0] - 2024-10-20

### 🚀 Features

- *(cli)* Optimize the cli - ([9334953](https://github.com/pplmx/h2h/commit/933495390b455a5ac992ebfaf5ae0ebafdffeaec))
- Add log - ([d9d2e0b](https://github.com/pplmx/h2h/commit/d9d2e0bbb010edee2a0250971a7c6afff732b65d))
- Optimization - ([5db3ea1](https://github.com/pplmx/h2h/commit/5db3ea147854ea02a0279b0ee1727cb04270757f))
- Use cobra instead of flags - ([345ac6e](https://github.com/pplmx/h2h/commit/345ac6e282e3ef3a6919b97502a671655be828fb))
- Add cli - ([54e5317](https://github.com/pplmx/h2h/commit/54e5317f4cd913878e69804140b1f7b0c0e473ad))
- Optimization - ([a07074b](https://github.com/pplmx/h2h/commit/a07074b689d81f4c67a1c05514c309bf328a3ee7))
- Init - ([650e075](https://github.com/pplmx/h2h/commit/650e0754d52a61e01f16c67bf1d6a655b73157d1))
- H2h - ([454cc93](https://github.com/pplmx/h2h/commit/454cc937bb89ee12c47aaa49c95eb53a39a1e9c4))

### 🐛 Bug Fixes

- Nested dir cannot be copied - ([a09abb8](https://github.com/pplmx/h2h/commit/a09abb84c5085044791691cf18afef98db13140f))
- Remove improperly transformed files - ([5ab7c3f](https://github.com/pplmx/h2h/commit/5ab7c3ffd9b797f07613599a114c2d749ae16f21))
- Error occurred due to --- appear many times in the content - ([eefb231](https://github.com/pplmx/h2h/commit/eefb2317bf74aca88ed92fae07c95f4209b92e68))

### 🚜 Refactor

- Optimize it - ([dbb589f](https://github.com/pplmx/h2h/commit/dbb589f98ca4d03edd80a611e0d6a1689d257ca1))
- Optimize it - ([85bd330](https://github.com/pplmx/h2h/commit/85bd3305f0aaef218a5567e7fcf41a2a75a6bce5))
- Optimize it - ([ade105a](https://github.com/pplmx/h2h/commit/ade105a627d240de51e584715dcb7b3bf64e12b8))
- Optimize the root.go - ([860456f](https://github.com/pplmx/h2h/commit/860456f9d3799efc22bd8ab2578bacfee3c51359))
- Optimize it - ([4ce01e3](https://github.com/pplmx/h2h/commit/4ce01e3eb461d2992029ac1d55f4d31a68bb0476))
- Optimize it - ([07dd4dd](https://github.com/pplmx/h2h/commit/07dd4dd08237f4a0ad423bdde349a522f203c3a3))

### 📚 Documentation

- Add some empty docs - ([3e5b82a](https://github.com/pplmx/h2h/commit/3e5b82a6361a9fc02498c2ec3be72c84027c22da))
- Update the instruction - ([e674caa](https://github.com/pplmx/h2h/commit/e674caa08527e5ea6d68db5232d607c0e5a77204))
- Update the README - ([10ccda9](https://github.com/pplmx/h2h/commit/10ccda9afd2303359a618d375e3c5d4deac2e370))
- Add some docs - ([00d959f](https://github.com/pplmx/h2h/commit/00d959ffc12aeda5b35d447c0cf34511a92401f9))
- Add some docs - ([dfa0871](https://github.com/pplmx/h2h/commit/dfa087102f3f6a2f30f7963d62f95afd5cf3bf08))

### 🧪 Testing

- Add more cases - ([9a74bfb](https://github.com/pplmx/h2h/commit/9a74bfb4c622b1935d2289145c0c9bd58ac044ee))
- Add more cases - ([ff4c135](https://github.com/pplmx/h2h/commit/ff4c1359e947f7cc85d07dcc70980f4de0753c00))
- Optimize the code - ([6ca4cb4](https://github.com/pplmx/h2h/commit/6ca4cb4d14b9b5e17167988b874d8313d98a7a81))

### ⚙️ Miscellaneous Tasks

- Some minor changes - ([5332a1a](https://github.com/pplmx/h2h/commit/5332a1a459157178b0d9992558094da2143ec1d3))
- Remove something redundant - ([e4fe08f](https://github.com/pplmx/h2h/commit/e4fe08f499e358858523a5023570caa8114ef612))
- Some minor changes - ([4c44b29](https://github.com/pplmx/h2h/commit/4c44b2927ed542ed00b281234e2156c3e1bf5777))
- Update go mod module name - ([177057b](https://github.com/pplmx/h2h/commit/177057b274096850b3c68be3f04b31c7d560e312))
- Update go mod module name - ([29784d6](https://github.com/pplmx/h2h/commit/29784d67250ce72ce4bfc59d92cab2ed5ad1a153))

### Build

- *(deps)* Upgrade go 1.21 - ([2b236e6](https://github.com/pplmx/h2h/commit/2b236e648ac5a4c0428c6170545a4c30fe3fb729))
- Add fmt command - ([d495314](https://github.com/pplmx/h2h/commit/d4953148a297c19b5071abb7a362da30935c2cc6))
- Remove the op of creating bin dir - ([8c1c80d](https://github.com/pplmx/h2h/commit/8c1c80de9934aab0eed7810a0ccaa318e89cd938))
- Sync the deps - ([cc2956e](https://github.com/pplmx/h2h/commit/cc2956ef37c4de00896c1b2db79dcabd625a9d5f))
- Add basic config for project - ([43e9dcb](https://github.com/pplmx/h2h/commit/43e9dcb6dd88c7321c99196d1e2f45e1f013f66f))

## New Contributors (0.1.0) ❤️

- @pplmx made their first contribution

<!-- generated by git-cliff -->
