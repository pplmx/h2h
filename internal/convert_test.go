package internal

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func defaultConfig() *Config {
	return NewDefaultConfig()
}

func TestConvertFrontMatterMappings(t *testing.T) {
	tests := []struct {
		name      string
		direction Direction
		input     string
		wantKeys  map[string]string
	}{
		{
			name:      "hexo to hugo",
			direction: DirectionHexoToHugo,
			input:     "title: Post\npermalink: my-post\nupdated: 2024-01-02 03:04:05\nsticky: 5\n",
			wantKeys:  map[string]string{"slug": "my-post", "lastmod": "2024-01-02T03:04:05Z", "weight": "-5"},
		},
		{
			name:      "hugo to hexo",
			direction: DirectionHugoToHexo,
			input:     "title: Post\nslug: my-post\nlastmod: 2024-01-02T03:04:05Z\nweight: 5\n",
			wantKeys:  map[string]string{"permalink": "my-post", "updated": "2024-01-02T03:04:05Z", "sticky": "-5"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := defaultConfig()
			cfg.ConversionDirection = tc.direction
			fmc, err := NewFrontMatterConverter(cfg)
			if err != nil {
				t.Fatal(err)
			}
			out, err := fmc.ConvertFrontMatter(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(out, FrontMatterDelimiter+"\n") {
				t.Fatalf("expected YAML delimiter, got %q", out)
			}
			for key, value := range tc.wantKeys {
				if !strings.Contains(out, key+": "+value) {
					t.Errorf("output missing %s: %s\ngot:\n%s", key, value, out)
				}
			}
		})
	}
}

func TestConvertFrontMatterDelimitersByTargetFormat(t *testing.T) {
	cfg := defaultConfig()
	cfg.TargetFormat = FormatTOML
	fmc, err := NewFrontMatterConverter(cfg)
	if err != nil {
		t.Fatal(err)
	}
	out, err := fmc.ConvertFrontMatter("title: Post\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, TOMLFrontMatterDelimiter+"\n") {
		t.Fatalf("expected TOML delimiter, got %q", out)
	}
	if !strings.HasSuffix(out, TOMLFrontMatterDelimiter) {
		t.Fatalf("expected TOML closing delimiter, got %q", out)
	}
}

func TestConvertMarkdownBodySpacingContract(t *testing.T) {
	mc, err := NewMarkdownConverter(defaultConfig())
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		body     string
		wantBody string
	}{
		{"one newline", "\nBody\n", "\n\n\nBody\n"},
		{"two newlines", "\n\nBody\n", "\n\n\n\nBody\n"},
		{"three newlines preserved", "\n\n\nBody\n", "\n\n\nBody\n"},
		{"four newlines preserved", "\n\n\n\nBody\n", "\n\n\n\nBody\n"},
		{"no leading newline preserved", "Body\n", "Body\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := "---\ntitle: Post\n---\n" + tc.body
			var out strings.Builder
			if err := mc.ConvertMarkdown(strings.NewReader(src), &out); err != nil {
				t.Fatal(err)
			}
			if !strings.HasSuffix(out.String(), tc.wantBody) {
				t.Fatalf("body spacing mismatch:\nwant suffix %q\ngot %q", tc.wantBody, out.String())
			}
		})
	}
}

func TestConvertMarkdownIdempotent(t *testing.T) {
	mc, err := NewMarkdownConverter(defaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	src := "---\ntitle: Post\ndate: 2024-01-01 00:00:00\n---\n\nBody\n\n---\n"

	var first strings.Builder
	if err := mc.ConvertMarkdown(strings.NewReader(src), &first); err != nil {
		t.Fatal(err)
	}
	var second strings.Builder
	if err := mc.ConvertMarkdown(strings.NewReader(first.String()), &second); err != nil {
		t.Fatal(err)
	}
	if first.String() != second.String() {
		t.Fatalf("conversion is not idempotent:\nfirst:  %q\nsecond: %q", first.String(), second.String())
	}
}

func TestConvertMarkdownPreservesYAMLBlockScalarTrailingNewline(t *testing.T) {
	mc, err := NewMarkdownConverter(defaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	src := "---\ndescription: |\n  line1\n  line2\n\n---\n\nBody\n"
	var out strings.Builder
	if err := mc.ConvertMarkdown(strings.NewReader(src), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "description: |\n    line1\n    line2\n") {
		t.Fatalf("block scalar changed:\n%s", out.String())
	}
}

func TestConvertMarkdownCRLFPreservesLineEndings(t *testing.T) {
	mc, err := NewMarkdownConverter(defaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	src := "---\r\ntitle: Post\r\n---\r\n\r\nBody\r\n"
	var first strings.Builder
	if err := mc.ConvertMarkdown(strings.NewReader(src), &first); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(first.String(), "---\n\r\n\r\n\r\nBody\r\n") {
		t.Fatalf("unexpected CRLF output: %q", first.String())
	}
	var second strings.Builder
	if err := mc.ConvertMarkdown(strings.NewReader(first.String()), &second); err != nil {
		t.Fatal(err)
	}
	if first.String() != second.String() {
		t.Fatalf("CRLF conversion is not idempotent:\nfirst:  %q\nsecond: %q", first.String(), second.String())
	}
}

func TestSplitFrontMatterDoesNotTruncateOnInnerDelimiter(t *testing.T) {
	content := "---\ndescription: a --- b\ntitle: Post\n---\n\nBody\n"
	frontMatter, body, err := splitFrontMatter(content, FrontMatterDelimiter)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(frontMatter, "description: a --- b") {
		t.Fatalf("front matter truncated: %q", frontMatter)
	}
	if !strings.Contains(body, "Body") {
		t.Fatalf("body lost: %q", body)
	}
}

func TestConvertMarkdownRoundTrip(t *testing.T) {
	cfg := defaultConfig()
	mc, err := NewMarkdownConverter(cfg)
	if err != nil {
		t.Fatal(err)
	}
	src := "---\ntitle: Post\ndate: 2024-01-01 00:00:00\nupdated: 2024-01-02 00:00:00\n---\n\nBody with --- and +++\n"
	var out strings.Builder
	if err := mc.ConvertMarkdown(strings.NewReader(src), &out); err != nil {
		t.Fatal(err)
	}
	frontMatter, body, err := splitFrontMatter(out.String(), FrontMatterDelimiter)
	if err != nil {
		t.Fatalf("converted output has invalid delimiters: %v\n%s", err, out.String())
	}
	if !strings.Contains(frontMatter, "lastmod:") || !strings.Contains(body, "Body with --- and +++") {
		t.Fatalf("unexpected conversion output:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "Body with --- and +++") {
		t.Fatalf("body not preserved: %q", out.String())
	}
	if strings.Contains(out.String(), "updated:") {
		t.Errorf("updated should map to lastmod, got:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "lastmod:") {
		t.Errorf("missing lastmod, got:\n%s", out.String())
	}
}

func TestConvertPostsTOMLToYAML(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	content := "+++\ntitle = \"Toml Post\"\ndate = 2024-01-01T00:00:00Z\ntags = [\"a\", \"b\"]\n+++\n\nBody\n"
	if err := os.WriteFile(filepath.Join(src, "post.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := defaultConfig()
	cfg.SourceFormat = FormatTOML
	cfg.TargetFormat = FormatYAML
	if err := ConvertPosts(src, dst, cfg); err != nil {
		t.Fatal(err)
	}

	out, err := os.ReadFile(filepath.Join(dst, "post.md"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	if !strings.HasPrefix(got, "---\n") || strings.Contains(got, "+++") {
		t.Fatalf("expected YAML front matter, got:\n%s", got)
	}
	if !strings.Contains(got, "title: Toml Post") {
		t.Errorf("title lost:\n%s", got)
	}
	if !strings.Contains(got, "Body") {
		t.Errorf("body lost:\n%s", got)
	}
}

func TestConvertPostsYAMLToTOML(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	content := "---\ntitle: YAML Post\ndate: 2024-01-01 00:00:00\ntags: [a, b]\n---\n\nBody\n"
	if err := os.WriteFile(filepath.Join(src, "post.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := defaultConfig()
	cfg.TargetFormat = FormatTOML
	if err := ConvertPosts(src, dst, cfg); err != nil {
		t.Fatal(err)
	}

	out, err := os.ReadFile(filepath.Join(dst, "post.md"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	if !strings.HasPrefix(got, "+++\n") || !strings.Contains(got, "\n+++\n") {
		t.Fatalf("expected TOML delimiters, got:\n%s", got)
	}
	if strings.Contains(got, "\n---\n") {
		t.Errorf("unexpected YAML delimiters:\n%s", got)
	}
}

func TestConvertPostsValidatesConfig(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr string
	}{
		{"zero concurrency", func(c *Config) { c.MaxConcurrency = 0 }, "max concurrency"},
		{"negative concurrency", func(c *Config) { c.MaxConcurrency = -1 }, "max concurrency"},
		{"unknown direction", func(c *Config) { c.ConversionDirection = "bogus" }, "unsupported direction"},
		{"unknown source format", func(c *Config) { c.SourceFormat = "xml" }, "unsupported format"},
		{"unknown target format", func(c *Config) { c.TargetFormat = "xml" }, "unsupported format"},
		{"empty file extension", func(c *Config) { c.FileExtension = "" }, "file extension"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := defaultConfig()
			tc.mutate(cfg)
			err := ConvertPosts(src, dst, cfg)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestConvertPostsSkipsInvalidFilesAndRemovesPartialOutput(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	good := "---\ntitle: Good\n---\n\nBody\n"
	bad := "no front matter here\n"
	if err := os.WriteFile(filepath.Join(src, "good.md"), []byte(good), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "bad.md"), []byte(bad), 0644); err != nil {
		t.Fatal(err)
	}

	err := ConvertPosts(src, dst, defaultConfig())
	if err == nil {
		t.Fatal("expected conversion error for invalid markdown")
	}
	if !strings.Contains(err.Error(), "encountered 1 errors") {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(dst, "good.md")); statErr != nil {
		t.Fatalf("good file should be converted: %v", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(dst, "bad.md")); !os.IsNotExist(statErr) {
		t.Fatalf("invalid file should not leave output behind, stat err=%v", statErr)
	}
}

func TestConvertPostsPreservesBodyBytes(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	body := "\n# Heading\n\n```go\nfmt.Println(\"x\")\n```\n\n---\n\nend\n"
	content := "---\ntitle: Body\n---\n" + body
	if err := os.WriteFile(filepath.Join(src, "post.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ConvertPosts(src, dst, defaultConfig()); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(dst, "post.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(out), body) {
		t.Fatalf("body bytes changed:\nwant suffix %q\ngot %q", body, string(out))
	}
}

func TestConvertFrontMatterRejectsKeyConflict(t *testing.T) {
	fmc, err := NewFrontMatterConverter(defaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fmc.ConvertFrontMatter("permalink: a\nslug: b\n"); err == nil {
		t.Fatal("expected key conflict error")
	}
}

func TestConvertFrontMatterTimezone(t *testing.T) {
	cfg := defaultConfig()
	cfg.Timezone = "Asia/Shanghai"
	fmc, err := NewFrontMatterConverter(cfg)
	if err != nil {
		t.Fatal(err)
	}
	out, err := fmc.ConvertFrontMatter("date: 2024-01-02 03:04:05\nupdated: 2024-01-03 04:05:06\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "date: 2024-01-02T03:04:05+08:00") {
		t.Errorf("date not interpreted in configured timezone:\n%s", out)
	}
	if !strings.Contains(out, "lastmod: 2024-01-03T04:05:06+08:00") {
		t.Errorf("updated not interpreted in configured timezone:\n%s", out)
	}
}

func TestConvertFrontMatterTOMLTimezone(t *testing.T) {
	cfg := defaultConfig()
	cfg.SourceFormat = FormatTOML
	cfg.Timezone = "Asia/Shanghai"
	fmc, err := NewFrontMatterConverter(cfg)
	if err != nil {
		t.Fatal(err)
	}
	out, err := fmc.ConvertFrontMatter("date = 2024-01-02 03:04:05\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "date: 2024-01-02T03:04:05+08:00") {
		t.Errorf("TOML local datetime not interpreted in configured timezone:\n%s", out)
	}
}

func TestConvertFrontMatterNestedTimezone(t *testing.T) {
	t.Setenv("TZ", "UTC")
	cfg := defaultConfig()
	cfg.Timezone = "Asia/Shanghai"
	fmc, err := NewFrontMatterConverter(cfg)
	if err != nil {
		t.Fatal(err)
	}
	input := "date: 2024-01-02 03:04:05\ncustom:\n  date: 2024-01-02 03:04:05\ndates:\n  - 2024-01-02 03:04:05\nd: &d 2024-01-02 03:04:05\nx: *d\n"
	out, err := fmc.ConvertFrontMatter(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"date: 2024-01-02T03:04:05+08:00",
		"custom:\n    date: 2024-01-02T03:04:05+08:00",
		"dates:\n    - 2024-01-02T03:04:05+08:00",
		"d: 2024-01-02T03:04:05+08:00",
		"x: 2024-01-02T03:04:05+08:00",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

func TestConvertFrontMatterTOMLNestedTimezone(t *testing.T) {
	for _, envTZ := range []string{"UTC", "Asia/Shanghai"} {
		t.Run(envTZ, func(t *testing.T) {
			t.Setenv("TZ", envTZ)
			cfg := defaultConfig()
			cfg.SourceFormat = FormatTOML
			cfg.Timezone = "Asia/Shanghai"
			fmc, err := NewFrontMatterConverter(cfg)
			if err != nil {
				t.Fatal(err)
			}
			input := "date = 2024-01-02T03:04:05\n[meta]\ndate = 2024-01-02T03:04:05\ndates = [2024-01-02T03:04:05]\n[[posts]]\ndate = 2024-01-02T03:04:05\n"
			out, err := fmc.ConvertFrontMatter(input)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{
				"date: 2024-01-02T03:04:05+08:00",
				"meta:\n    date: 2024-01-02T03:04:05+08:00",
				"dates:\n        - 2024-01-02T03:04:05+08:00",
				"posts:\n    - date: 2024-01-02T03:04:05+08:00",
			} {
				if !strings.Contains(out, want) {
					t.Errorf("missing %q:\n%s", want, out)
				}
			}
		})
	}
}

func TestConvertFrontMatterRejectsYAMLBlockScalarNullForTOML(t *testing.T) {
	cfg := defaultConfig()
	cfg.TargetFormat = FormatTOML
	fmc, err := NewFrontMatterConverter(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"tags: [a, null]\n", "description:\n"} {
		if _, err := fmc.ConvertFrontMatter(input); err == nil {
			t.Fatalf("expected nil conversion error for %q", input)
		}
	}
}

func TestConvertFrontMatterYAMLTimestampVariants(t *testing.T) {
	cfg := defaultConfig()
	cfg.Timezone = "Asia/Shanghai"
	fmc, err := NewFrontMatterConverter(cfg)
	if err != nil {
		t.Fatal(err)
	}
	out, err := fmc.ConvertFrontMatter("date: 2024-1-2 3:04:05\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "date: 2024-01-02T03:04:05+08:00") {
		t.Fatalf("non-padded timestamp not converted:\n%s", out)
	}
}

func TestConvertFrontMatterYAMLTSeparatorTimezone(t *testing.T) {
	t.Setenv("TZ", "UTC")
	cfg := defaultConfig()
	cfg.Timezone = "Asia/Shanghai"
	fmc, err := NewFrontMatterConverter(cfg)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "unquoted T separator",
			input: "date: 2024-01-02T03:04:05\n",
			want:  "date: 2024-01-02T03:04:05+08:00",
		},
		{
			name:  "unquoted T separator without seconds",
			input: "date: 2024-01-02T03:04\n",
			want:  "date: 2024-01-02T03:04:00+08:00",
		},
		{
			name:  "unquoted non-padded T separator",
			input: "date: 2024-1-2T03:04:05\n",
			want:  "date: 2024-01-02T03:04:05+08:00",
		},
		{
			name:  "explicit timestamp tag with T separator",
			input: "date: !!timestamp 2024-01-02T03:04:05\n",
			want:  "date: 2024-01-02T03:04:05+08:00",
		},
		{
			name:  "unquoted space separator",
			input: "date: 2024-01-02 03:04:05\n",
			want:  "date: 2024-01-02T03:04:05+08:00",
		},
		{
			name:  "single-quoted string stays string",
			input: "date: '2024-01-02T03:04:05'\n",
			want:  "date: 2024-01-02T03:04:05\n",
		},
		{
			name:  "double-quoted string stays string",
			input: "date: \"2024-01-02T03:04:05\"\n",
			want:  "date: 2024-01-02T03:04:05\n",
		},
		{
			name:  "explicit str tag stays string",
			input: "date: !!str 2024-01-02T03:04:05\n",
			want:  "date: 2024-01-02T03:04:05\n",
		},
		{
			name:  "explicit offset preserved",
			input: "date: 2024-01-02T03:04:05Z\n",
			want:  "date: 2024-01-02T03:04:05Z",
		},
		{
			name:  "regular string with T untouched",
			input: "title: 2024-01-02Tnotes\n",
			want:  "title: 2024-01-02Tnotes\n",
		},
		{
			name:  "nested and aliased unquoted T separator",
			input: "custom:\n  date: 2024-01-02T03:04:05\ndates:\n  - 2024-01-02T03:04:05\nd: &d 2024-01-02T03:04:05\nx: *d\n",
			want:  "custom:\n    date: 2024-01-02T03:04:05+08:00\nd: 2024-01-02T03:04:05+08:00\ndates:\n    - 2024-01-02T03:04:05+08:00\nx: 2024-01-02T03:04:05+08:00",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := fmc.ConvertFrontMatter(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out, tc.want) {
				t.Fatalf("output missing %q:\n%s", tc.want, out)
			}
		})
	}

	// Verify YAML-to-TOML distinguishes !!timestamp from !!str unambiguously.
	tomlCfg := defaultConfig()
	tomlCfg.Timezone = "Asia/Shanghai"
	tomlCfg.TargetFormat = FormatTOML
	tomlFMC, err := NewFrontMatterConverter(tomlCfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("unquoted T decodes as timestamp in TOML output", func(t *testing.T) {
		out, err := tomlFMC.ConvertFrontMatter("date: 2024-01-02T03:04:05\n")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, "date = 2024-01-02T03:04:05+08:00\n") {
			t.Fatalf("expected TOML datetime with offset, got:\n%s", out)
		}
	})
	t.Run("quoted and !!str T stay strings in TOML output", func(t *testing.T) {
		for _, input := range []string{
			"date: '2024-01-02T03:04:05'\n",
			"date: \"2024-01-02T03:04:05\"\n",
			"date: !!str 2024-01-02T03:04:05\n",
		} {
			out, err := tomlFMC.ConvertFrontMatter(input)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out, `date = "2024-01-02T03:04:05"`) {
				t.Fatalf("expected TOML string for %q, got:\n%s", input, out)
			}
		}
	})
}

func TestNegateNumberOverflowBoundaries(t *testing.T) {
	cases := []interface{}{
		int64(math.MinInt64),
		int8(math.MinInt8),
		uint64(math.MaxUint64),
		uint64(math.MaxInt64) + 1,
	}
	for _, value := range cases {
		_, err := negateNumber(value)
		if !errors.Is(err, ErrNumericOverflow) {
			t.Errorf("negateNumber(%T(%v)) error = %v, want ErrNumericOverflow", value, value, err)
		}
	}
	got, err := negateNumber(uint64(math.MaxInt64))
	if err != nil || got != -int64(math.MaxInt64) {
		t.Fatalf("negateNumber(MaxInt64) = %v, %v", got, err)
	}
}

func TestConfigValidateRejectsInvalidTimezone(t *testing.T) {
	cfg := defaultConfig()
	cfg.Timezone = "Mars/Phobos"
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected invalid timezone error")
	}
}

func TestConfigNormalizesFileExtension(t *testing.T) {
	cfg := defaultConfig()
	cfg.FileExtension = "md"
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if cfg.FileExtension != ".md" {
		t.Fatalf("FileExtension = %q, want .md", cfg.FileExtension)
	}
	cfg.FileExtension = "   "
	if err := cfg.Validate(); !errors.Is(err, ErrInvalidFileExtension) {
		t.Fatalf("empty extension error = %v", err)
	}
}

func TestConvertPostsRejectsInvalidPathsBeforeWriting(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "post.md"), []byte("---\ntitle: Post\n---\n\nBody\n"), 0644); err != nil {
		t.Fatal(err)
	}
	nonDir := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(nonDir, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		src  string
		dst  string
	}{
		{"empty source", "", t.TempDir()},
		{"whitespace source", "   ", t.TempDir()},
		{"empty destination", src, ""},
		{"whitespace destination", src, " \t "},
		{"source is file", filepath.Join(src, "post.md"), t.TempDir()},
		{"destination is file", src, nonDir},
		{"same path", src, src},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dstParent := filepath.Dir(tc.dst)
			if tc.dst == "" || strings.TrimSpace(tc.dst) == "" {
				dstParent = t.TempDir()
			}
			before := snapshotDir(t, dstParent)
			err := ConvertPosts(tc.src, tc.dst, defaultConfig())
			if err == nil {
				t.Fatal("expected path validation error")
			}
			after := snapshotDir(t, dstParent)
			if before != after {
				t.Fatalf("directory changed after rejected conversion: before=%q after=%q", before, after)
			}
		})
	}
}

func TestConvertPostsDoesNotCreateDestinationOnInvalidConfig(t *testing.T) {
	src := t.TempDir()
	dst := filepath.Join(t.TempDir(), "new-output")
	cfg := defaultConfig()
	cfg.ConversionDirection = "bad"
	if err := ConvertPosts(src, dst, cfg); err == nil {
		t.Fatal("expected invalid configuration error")
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatalf("destination created before validation: %v", err)
	}
}

func TestConvertPostsAcceptsExtensionWithoutDot(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "post.md"), []byte("---\ntitle: Post\n---\n\nBody\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := defaultConfig()
	cfg.FileExtension = "md"
	if err := ConvertPosts(src, dst, cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "post.md")); err != nil {
		t.Fatalf("converted file missing: %v", err)
	}
}

func snapshotDir(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return strings.Join(names, "\x00")
}

func TestConvertPostsPreservesExistingDestinationOnFailure(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "bad.md"), []byte("no front matter\n"), 0644); err != nil {
		t.Fatal(err)
	}
	existing := "existing content\n"
	if err := os.WriteFile(filepath.Join(dst, "bad.md"), []byte(existing), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ConvertPosts(src, dst, defaultConfig()); err == nil {
		t.Fatal("expected error")
	}
	got, err := os.ReadFile(filepath.Join(dst, "bad.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != existing {
		t.Fatalf("existing destination changed: %q", got)
	}
	entries, err := os.ReadDir(dst)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "bad.md" {
		t.Fatalf("temporary files left behind: %v", entries)
	}
}

func TestConvertPostsSkipsDestinationInsideSource(t *testing.T) {
	src := t.TempDir()
	dst := filepath.Join(src, "out")
	if err := os.MkdirAll(dst, 0755); err != nil {
		t.Fatal(err)
	}
	content := "---\ntitle: Post\n---\n\nBody\n"
	if err := os.WriteFile(filepath.Join(src, "post.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := defaultConfig()
	if err := ConvertPosts(src, dst, cfg); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(filepath.Join(dst, "post.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ConvertPosts(src, dst, cfg); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(filepath.Join(dst, "post.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("second run modified output while destination was inside source")
	}
	if _, err := os.Stat(filepath.Join(dst, "out")); !os.IsNotExist(err) {
		t.Fatalf("destination was traversed recursively: %v", err)
	}
}

func TestConvertPostsAcceptsUppercaseExtension(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	content := "---\ntitle: Post\n---\n\nBody\n"
	if err := os.WriteFile(filepath.Join(src, "POST.MD"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ConvertPosts(src, dst, defaultConfig()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "POST.MD")); err != nil {
		t.Fatalf("uppercase extension not converted: %v", err)
	}
}
