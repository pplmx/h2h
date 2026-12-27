package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pplmx/h2h/internal"
)

func resetRootState(t *testing.T) {
	t.Helper()
	oldSrc, oldDst, oldConfig := srcDir, dstDir, *config
	t.Cleanup(func() {
		srcDir, dstDir = oldSrc, oldDst
		*config = oldConfig
	})
	srcDir, dstDir = "", ""
	*config = *internal.NewDefaultConfig()
}

func runRoot(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var stderr bytes.Buffer
	rootCmd.SetOut(&stderr)
	rootCmd.SetErr(&stderr)
	rootCmd.SetArgs(args)
	err := rootCmd.Execute()
	return stderr.String(), err
}

func TestRunConversionNormalizesExtension(t *testing.T) {
	resetRootState(t)
	src := t.TempDir()
	dst := filepath.Join(t.TempDir(), "out")
	if err := os.WriteFile(filepath.Join(src, "post.md"), []byte("---\ntitle: Post\n---\n\nBody\n"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := runRoot(t, "--src", src, "--dst", dst, "--file-extension", "md", "--timezone", "Asia/Shanghai"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "post.md")); err != nil {
		t.Fatalf("expected converted file: %v", err)
	}
}

func TestRunConversionRejectsEmptyPathsBeforeWriting(t *testing.T) {
	resetRootState(t)
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "post.md"), []byte("---\ntitle: Post\n---\n\nBody\n"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := runRoot(t, "--src", src, "--dst", " ")
	if err == nil || !strings.Contains(err.Error(), "destination directory must not be empty") {
		t.Fatalf("expected empty destination error, got %v", err)
	}
}

func TestRunConversionPrintsSingleErrorWithoutUsage(t *testing.T) {
	resetRootState(t)
	output, err := runRoot(t, "--src", t.TempDir(), "--dst", t.TempDir(), "--timezone", "Mars/Phobos")
	if err == nil {
		t.Fatal("expected invalid timezone error")
	}
	if strings.Count(output, "Error:") != 1 {
		t.Fatalf("expected exactly one error line, got %q", output)
	}
	if strings.Contains(output, "Usage:") {
		t.Fatalf("runtime error should not print usage: %q", output)
	}
}

func TestRunConversionDirectEmptyPaths(t *testing.T) {
	resetRootState(t)
	srcDir, dstDir = "", ""
	if err := runConversion(rootCmd, nil); err == nil {
		t.Fatal("expected empty source path error")
	}
	dstDir = t.TempDir()
	if err := runConversion(rootCmd, nil); err == nil || !strings.Contains(err.Error(), "source directory must not be empty") {
		t.Fatalf("unexpected error: %v", err)
	}
}
