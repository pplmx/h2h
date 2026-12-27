# Troubleshooting

## `invalid markdown: missing front matter delimiters`

The file does not start with a front matter block. YAML files must begin with a
`---` line and TOML files with a `+++` line, and the closing delimiter must also
be on its own line. `--source-format` must match the file's actual format.

The converter strips a leading UTF-8 BOM and accepts CRLF line endings.

## `front matter key conflict: ... both map to ...`

The front matter contains both a source key and the key it maps to. For
example, a Hexo post with both `permalink` and `slug` in `hexo2hugo` mode.
Remove or rename one of the keys so the conversion is unambiguous.

## `mapping sticky to weight: expected a number`

Numeric sorting is only preserved for numeric `sticky` and `weight` values.
Use an integer or float in the front matter (quoted numeric strings are
rejected rather than silently dropped).

## `mapping sticky to weight: numeric overflow`

`sticky`/`weight` are negated to preserve ordering. Values that cannot be
negated without overflowing their integer type (for example `int64` minimum or
unsigned values above `math.MaxInt64`) are rejected.

## `invalid timezone: ...`

`--timezone` expects an IANA timezone name such as `Asia/Shanghai` or `UTC`.
Regions must be present; an empty value falls back to UTC.

## `invalid configuration: max concurrency must be greater than zero`

`--max-concurrency` must be a positive integer.

## `invalid configuration: invalid path` / `directory must not be empty`

`--src` and `--dst` must be non-empty paths, `--src` must be an existing
directory, `--dst` must not be an existing regular file, and the two paths
must differ. Validation runs before the destination directory is created or
any file is written.

## Partial results after an error

Conversion continues past an invalid file and reports all failures to stderr
in sorted path order, then exits non-zero. Valid files are still written. A
failed conversion never truncates or deletes an existing destination file
because files are written through a temporary file and renamed on success.

## `--dst` is inside `--src`

The destination directory is skipped while walking the source tree to avoid
converting output from a previous run. Using a separate directory is still
recommended.

## Leading newlines between front matter and body

One or two leading newlines after the closing delimiter are normalized to three
or four by adding two newlines (the historical output layout); zero or
three-or-more leading newlines are preserved. The remaining body is not
modified, so repeated conversions are idempotent.
