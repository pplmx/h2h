# Usage

## Basic conversion

Convert a Hexo posts directory to Hugo YAML front matter:

```shell
h2h --src source/_posts --dst content/posts
```

Each Markdown file below `--src` is written to the same relative path below
`--dst`. All body bytes are preserved except for the leading newline policy
after the closing front matter delimiter: one or two leading line breaks gain
two additional newlines (the historical 1→3 and 2→4 layout), while zero or
three-or-more leading line breaks are kept unchanged. This makes repeated
conversions idempotent while remaining byte-compatible with the previously
generated layouts.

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
Timezone-less timestamps nested inside maps, lists, arrays of tables, and YAML
anchors/aliases are converted as well; the process `TZ` environment variable
does not affect the result.

## Front matter fidelity

YAML block scalar content is preserved without trimming its trailing newlines.
TOML has no `null` value: converting a front matter containing nil, or an array
containing nil, to TOML fails with an explicit error instead of silently
omitting the field.

Comments, formatting, key order, quoting style, and YAML anchors/aliases in
the source front matter are not preserved because front matter is parsed into
a map and re-serialized. The body outside the leading-newline rule is preserved
byte for byte.

## Concurrency and file selection

`--max-concurrency` limits how many files are converted at once (defaults to the
number of CPUs). `--file-extension` changes which extension is matched,
case-insensitively (default `.md`). A value without a leading dot, such as
`md`, is normalized to `.md`.

If `--dst` is a subdirectory of `--src`, it is skipped while walking the source
tree, so a second run does not convert earlier output again.

## Path validation

Before creating the destination directory or writing any files, h2h rejects
empty or whitespace-only `--src`/`--dst`, a source that is not a directory, a
destination that is an existing regular file, and identical source and
destination paths.
