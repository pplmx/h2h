# Usage

## Basic conversion

Convert a Hexo posts directory to Hugo YAML front matter:

```shell
h2h --src source/_posts --dst content/posts
```

Each Markdown file below `--src` is written to the same relative path below
`--dst`. The body after the closing front matter delimiter is preserved
byte for byte.

## Front matter formats

YAML front matter is delimited by `---` lines and TOML front matter by `+++`
lines:

```yaml
---
title: Example
date: 2024-01-02 03:04:05
---
```

```toml
+++
title = "Example"
date = 2024-01-02T03:04:05Z
+++
```

Use `--source-format` and `--target-format` to select the input and output
formats:

```shell
h2h --src content/posts --dst source/_posts \
    --direction hugo2hexo --source-format toml --target-format yaml
```

## Key mappings

| Hexo | Hugo |
| --- | --- |
| `permalink` | `slug` |
| `updated` | `lastmod` |
| `sticky` | `weight` |

`sticky` and `weight` are numeric ranks with opposite ordering: Hexo pins the
highest `sticky` value first, Hugo lists the lowest `weight` first. h2h negates
the number during conversion so the ordering is preserved:

```yaml
sticky: 98
```

becomes:

```yaml
weight: -98
```

If both the source key and its mapped target key exist in the same front matter,
conversion fails with a key conflict error rather than silently overwriting one.

## Dates and timezones

A date without an explicit offset, such as `date: 2024-01-02 03:04:05`, is
interpreted in the timezone passed via `--timezone`. The default is `UTC`.
Pass the blog timezone to keep the wall-clock time and emit an explicit offset:

```shell
h2h --src source/_posts --dst content/posts --timezone Asia/Shanghai
```

The same applies to timezone-less TOML local datetimes.

## Concurrency and file selection

`--max-concurrency` limits how many files are converted at once (defaults to the
number of CPUs). `--file-extension` changes which extension is matched,
case-insensitively (default `.md`).

If `--dst` is a subdirectory of `--src`, it is skipped while walking the source
tree, so a second run does not convert earlier output again.
