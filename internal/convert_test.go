package internal

import (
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

func TestConfigValidateRejectsInvalidTimezone(t *testing.T) {
	cfg := defaultConfig()
	cfg.Timezone = "Mars/Phobos"
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected invalid timezone error")
	}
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
