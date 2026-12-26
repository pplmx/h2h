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

## `invalid timezone: ...`

`--timezone` expects an IANA timezone name such as `Asia/Shanghai` or `UTC`.
Regions must be present; an empty value falls back to UTC.

## `invalid configuration: max concurrency must be greater than zero`

`--max-concurrency` must be a positive integer.

## Partial results after an error

Conversion continues past an invalid file and reports all failures to stderr
in sorted path order, then exits non-zero. Valid files are still written. A
failed conversion never truncates or deletes an existing destination file
because files are written through a temporary file and renamed on success.

## `--dst` is inside `--src`

The destination directory is skipped while walking the source tree to avoid
converting output from a previous run. Using a separate directory is still
recommended.
