package internal

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BurntSushi/toml"
	"golang.org/x/sync/errgroup"
	"gopkg.in/yaml.v3"
)

// Direction represents the conversion direction
type Direction string

// Format represents the front matter format
type Format string

// Conversion directions and formats
const (
	DirectionHexoToHugo Direction = "hexo2hugo"
	DirectionHugoToHexo Direction = "hugo2hexo"

	FormatYAML Format = "yaml"
	FormatTOML Format = "toml"

	DefaultFileExtension     = ".md"
	FrontMatterDelimiter     = "---"
	TOMLFrontMatterDelimiter = "+++"
)

// Common errors
var (
	ErrInvalidMarkdown      = errors.New("invalid markdown: missing front matter delimiters")
	ErrUnsupportedFormat    = errors.New("unsupported format")
	ErrInvalidDirection     = errors.New("unsupported direction")
	ErrInvalidConcurrency   = errors.New("max concurrency must be greater than zero")
	ErrInvalidFileExtension = errors.New("file extension must not be empty")
	ErrInvalidTimezone      = errors.New("invalid timezone")
)

// Config holds the conversion configuration
type Config struct {
	SourceFormat        Format
	TargetFormat        Format
	FileExtension       string
	MaxConcurrency      int
	ConversionDirection Direction
	Timezone            string
}

// Validate checks the configuration before conversion starts.
func (c *Config) Validate() error {
	if c == nil {
		return nil
	}
	if err := validateFormatAndDirection(c); err != nil {
		return err
	}
	if c.MaxConcurrency < 1 {
		return fmt.Errorf("%w: %d", ErrInvalidConcurrency, c.MaxConcurrency)
	}
	if c.FileExtension == "" {
		return ErrInvalidFileExtension
	}
	if _, err := resolveTimezone(c.Timezone); err != nil {
		return err
	}
	return nil
}

// ConversionError wraps errors that occur during conversion
type ConversionError struct {
	SourceFile string
	Err        error
}

// FormatHandler interface for handling different front matter formats
type FormatHandler interface {
	Unmarshal(data []byte, v interface{}) error
	Marshal(w io.Writer, v interface{}) error
}

// Error returns the error string
func (e *ConversionError) Error() string {
	return fmt.Sprintf("converting file %s: %v", e.SourceFile, e.Err)
}

// Unwrap returns the wrapped error
func (e *ConversionError) Unwrap() error {
	return e.Err
}

// YAMLHandler implements FormatHandler for YAML
type YAMLHandler struct{}

// TOMLHandler implements FormatHandler for TOML
type TOMLHandler struct{}

// Unmarshal parses YAML data
func (h YAMLHandler) Unmarshal(data []byte, v interface{}) error {
	return yaml.Unmarshal(data, v)
}

// Marshal serializes data to YAML
func (h YAMLHandler) Marshal(w io.Writer, v interface{}) error {
	encoder := yaml.NewEncoder(w)
	encoder.SetIndent(4)
	if err := encoder.Encode(v); err != nil {
		_ = encoder.Close()
		return err
	}
	return encoder.Close()
}

// Unmarshal parses TOML data
func (h TOMLHandler) Unmarshal(data []byte, v interface{}) error {
	return toml.Unmarshal(data, v)
}

// Marshal serializes data to TOML
func (h TOMLHandler) Marshal(w io.Writer, v interface{}) error {
	return toml.NewEncoder(w).Encode(v)
}

// Pre-initialized format handlers and key mappings
var (
	formatHandlers = map[Format]FormatHandler{
		FormatYAML: YAMLHandler{},
		FormatTOML: TOMLHandler{},
	}

	keyMappings = map[Direction]map[string]string{
		DirectionHexoToHugo: {
			"permalink": "slug",
			"updated":   "lastmod",
			"sticky":    "weight",
		},
		DirectionHugoToHexo: {
			"slug":    "permalink",
			"lastmod": "updated",
			"weight":  "sticky",
		},
	}
)

// NewDefaultConfig returns a default configuration
func NewDefaultConfig() *Config {
	return &Config{
		SourceFormat:        FormatYAML,
		TargetFormat:        FormatYAML,
		FileExtension:       DefaultFileExtension,
		MaxConcurrency:      runtime.NumCPU(),
		ConversionDirection: DirectionHexoToHugo,
		Timezone:            "UTC",
	}
}

// FrontMatterConverter handles front matter conversion
type FrontMatterConverter struct {
	keyMap        map[string]string
	sourceFormat  Format
	targetFormat  Format
	sourceHandler FormatHandler
	targetHandler FormatHandler
	location      *time.Location
}

// NewFrontMatterConverter creates a new FrontMatterConverter
func NewFrontMatterConverter(cfg *Config) (*FrontMatterConverter, error) {
	if cfg == nil {
		cfg = NewDefaultConfig()
	}
	if err := validateFormatAndDirection(cfg); err != nil {
		return nil, err
	}

	sourceHandler, ok := formatHandlers[cfg.SourceFormat]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedFormat, cfg.SourceFormat)
	}

	targetHandler, ok := formatHandlers[cfg.TargetFormat]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedFormat, cfg.TargetFormat)
	}

	keyMap := keyMappings[cfg.ConversionDirection]
	if keyMap == nil {
		keyMap = make(map[string]string)
	}
	location, err := resolveTimezone(cfg.Timezone)
	if err != nil {
		return nil, err
	}

	return &FrontMatterConverter{
		keyMap:        keyMap,
		sourceFormat:  cfg.SourceFormat,
		targetFormat:  cfg.TargetFormat,
		sourceHandler: sourceHandler,
		targetHandler: targetHandler,
		location:      location,
	}, nil
}

func resolveTimezone(name string) (*time.Location, error) {
	if name == "" {
		return time.UTC, nil
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %q", ErrInvalidTimezone, name)
	}
	return location, nil
}

func validateFormatAndDirection(cfg *Config) error {
	if cfg == nil {
		return nil
	}
	if _, ok := formatHandlers[cfg.SourceFormat]; !ok {
		return fmt.Errorf("%w: %s", ErrUnsupportedFormat, cfg.SourceFormat)
	}
	if _, ok := formatHandlers[cfg.TargetFormat]; !ok {
		return fmt.Errorf("%w: %s", ErrUnsupportedFormat, cfg.TargetFormat)
	}
	switch cfg.ConversionDirection {
	case DirectionHexoToHugo, DirectionHugoToHexo:
	default:
		return fmt.Errorf("%w: %s", ErrInvalidDirection, cfg.ConversionDirection)
	}
	return nil
}

func validateConfig(cfg *Config) error {
	return cfg.Validate()
}

func delimiterFor(format Format) string {
	if format == FormatTOML {
		return TOMLFrontMatterDelimiter
	}
	return FrontMatterDelimiter
}

// splitFrontMatter splits content into its front matter and body. Delimiters
// must occupy their own line, so values containing "---" are not truncated.
func splitFrontMatter(content, delimiter string) (string, string, error) {
	content = strings.TrimPrefix(content, "\ufeff")
	nl := strings.IndexByte(content, '\n')
	if nl < 0 || strings.TrimRight(strings.TrimSuffix(content[:nl], "\r"), " \t") != delimiter {
		return "", "", ErrInvalidMarkdown
	}

	rest := content[nl+1:]
	offset := 0
	for offset <= len(rest) {
		lineEnd := strings.IndexByte(rest[offset:], '\n')
		end := len(rest)
		if lineEnd >= 0 {
			end = offset + lineEnd
		}
		line := strings.TrimRight(strings.TrimSuffix(rest[offset:end], "\r"), " \t")
		if line == delimiter {
			body := ""
			if end < len(rest) {
				body = rest[end:]
			}
			return rest[:offset], body, nil
		}
		if lineEnd < 0 {
			break
		}
		offset = end + 1
	}
	return "", "", ErrInvalidMarkdown
}

// ConvertFrontMatter converts front matter between formats
func (fmc *FrontMatterConverter) ConvertFrontMatter(frontMatter string) (string, error) {
	frontMatterMap := make(map[string]interface{})

	// Parse source format
	if err := fmc.unmarshalFrontMatter([]byte(frontMatter), &frontMatterMap); err != nil {
		return "", fmt.Errorf("unmarshaling front matter: %w", err)
	}

	// Apply key mappings in a deterministic order and reject collisions.
	convertedMap := make(map[string]interface{}, len(frontMatterMap))
	convertedKeys := make(map[string]string, len(frontMatterMap))
	keys := make([]string, 0, len(frontMatterMap))
	for key := range frontMatterMap {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value := frontMatterMap[key]
		targetKey := key
		if mapped, ok := fmc.keyMap[key]; ok {
			targetKey = mapped
			if (key == "sticky" && fmc.keyMap != nil && fmc.keyMap["sticky"] == "weight") ||
				(key == "weight" && fmc.keyMap != nil && fmc.keyMap["weight"] == "sticky") {
				negated, err := negateNumber(value)
				if err != nil {
					return "", fmt.Errorf("mapping %s to %s: %w", key, targetKey, err)
				}
				value = negated
			}
		}
		if existing, ok := convertedKeys[targetKey]; ok {
			return "", fmt.Errorf("front matter key conflict: %q and %q both map to %q", existing, key, targetKey)
		}
		convertedKeys[targetKey] = key
		convertedMap[targetKey] = value
	}

	// Convert to target format
	var buf bytes.Buffer
	if err := fmc.targetHandler.Marshal(&buf, convertedMap); err != nil {
		return "", fmt.Errorf("marshaling front matter: %w", err)
	}

	delimiter := delimiterFor(fmc.targetFormat)
	return fmt.Sprintf("%s\n%s%s", delimiter, buf.String(), delimiter), nil
}

func (fmc *FrontMatterConverter) unmarshalFrontMatter(data []byte, out *map[string]interface{}) error {
	location := fmc.location
	if location == nil {
		location = time.UTC
	}
	if fmc.sourceFormat == FormatTOML {
		if err := fmc.sourceHandler.Unmarshal(data, out); err != nil {
			return err
		}
		for key, value := range *out {
			if t, ok := value.(time.Time); ok {
				(*out)[key] = convertLocalTime(t, location)
			}
		}
		return nil
	}

	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return err
	}
	if node.Kind == 0 {
		*out = map[string]interface{}{}
		return nil
	}
	if err := node.Decode(out); err != nil {
		return err
	}
	if node.Content[0].Kind != yaml.MappingNode {
		return fmt.Errorf("front matter must be a mapping")
	}
	content := node.Content[0].Content
	for i := 0; i+1 < len(content); i += 2 {
		key := content[i].Value
		value := content[i+1]
		if value.Kind != yaml.ScalarNode || value.Tag != "!!timestamp" {
			continue
		}
		parsed, err := parseYAMLTimestamp(value.Value, location)
		if err != nil {
			return fmt.Errorf("parsing timestamp %q: %w", value.Value, err)
		}
		(*out)[key] = parsed
	}
	return nil
}

var timestampLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02 15:04:05Z07:00",
	"2006-01-02 15:04:05 -0700",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04",
	"2006-01-02T15:04",
	"2006-01-02",
}

func parseYAMLTimestamp(value string, location *time.Location) (time.Time, error) {
	var lastErr error
	for _, layout := range timestampLayouts {
		if strings.Contains(layout, "07") {
			if parsed, err := time.Parse(layout, value); err == nil {
				return parsed, nil
			}
			continue
		}
		if parsed, err := time.ParseInLocation(layout, value, location); err == nil {
			return parsed, nil
		} else {
			lastErr = err
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("unsupported timestamp format")
	}
	return time.Time{}, lastErr
}

func convertLocalTime(value time.Time, location *time.Location) time.Time {
	name := value.Location().String()
	if name != "datetime-local" && name != "date-local" {
		return value
	}
	return time.Date(value.Year(), value.Month(), value.Day(), value.Hour(), value.Minute(), value.Second(), value.Nanosecond(), location)
}

// negateNumber inverts numeric ordering. Hexo's sticky ranks higher values
// first, while Hugo's weight ranks lower values first.
func negateNumber(value interface{}) (interface{}, error) {
	switch v := value.(type) {
	case int:
		return -v, nil
	case int8:
		return -v, nil
	case int16:
		return -v, nil
	case int32:
		return -v, nil
	case int64:
		return -v, nil
	case uint:
		return -int64(v), nil
	case uint8:
		return -int64(v), nil
	case uint16:
		return -int64(v), nil
	case uint32:
		return -int64(v), nil
	case uint64:
		return -int64(v), nil
	case float32:
		return -v, nil
	case float64:
		return -v, nil
	default:
		return nil, fmt.Errorf("expected a number, got %T", value)
	}
}

// MarkdownConverter handles Markdown file conversion
type MarkdownConverter struct {
	fmc *FrontMatterConverter
}

// NewMarkdownConverter creates a new MarkdownConverter
func NewMarkdownConverter(cfg *Config) (*MarkdownConverter, error) {
	fmc, err := NewFrontMatterConverter(cfg)
	if err != nil {
		return nil, err
	}
	return &MarkdownConverter{fmc: fmc}, nil
}

// ConvertMarkdown converts a single Markdown file
func (mc *MarkdownConverter) ConvertMarkdown(r io.Reader, w io.Writer) error {
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		return fmt.Errorf("reading content: %w", err)
	}

	content := buf.String()
	frontMatter, body, err := splitFrontMatter(content, delimiterFor(mc.fmc.sourceFormat))
	if err != nil {
		return err
	}

	convertedFrontMatter, err := mc.fmc.ConvertFrontMatter(strings.TrimSpace(frontMatter))
	if err != nil {
		return fmt.Errorf("converting front matter: %w", err)
	}

	writer := bufio.NewWriter(w)
	if _, err := writer.WriteString(convertedFrontMatter); err != nil {
		return err
	}

	// Preserve the historical output layout: the converted front matter is
	// followed by two newlines, then the original body starting at the closing
	// delimiter line break.
	if _, err := writer.WriteString("\n\n"); err != nil {
		return err
	}

	if _, err := writer.WriteString(body); err != nil {
		return err
	}

	return writer.Flush()
}

// FileProcessor encapsulates logic for processing a single file
type FileProcessor struct {
	converter *MarkdownConverter
	srcDir    string
	dstDir    string
	fileExt   string
}

// NewFileProcessor creates a new FileProcessor
func NewFileProcessor(converter *MarkdownConverter, srcDir, dstDir, fileExt string) *FileProcessor {
	return &FileProcessor{
		converter: converter,
		srcDir:    srcDir,
		dstDir:    dstDir,
		fileExt:   fileExt,
	}
}

// ProcessFile processes a single file conversion
func (fp *FileProcessor) ProcessFile(ctx context.Context, path string) (err error) {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// Skip non-matching files
	if !strings.EqualFold(filepath.Ext(path), fp.fileExt) {
		return nil
	}

	// Determine target path
	relPath, err := filepath.Rel(fp.srcDir, path)
	if err != nil {
		return fmt.Errorf("getting relative path: %w", err)
	}
	dstPath := filepath.Join(fp.dstDir, relPath)

	// Ensure target directory exists
	if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
		return fmt.Errorf("creating destination directory: %w", err)
	}

	// Open source file
	srcFile, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening source file: %w", err)
	}
	defer srcFile.Close()

	srcInfo, err := srcFile.Stat()
	if err != nil {
		return fmt.Errorf("stat source file: %w", err)
	}

	// Write to a temporary file and rename on success so a failed conversion
	// never truncates or removes an existing destination file.
	tmpFile, err := os.CreateTemp(filepath.Dir(dstPath), ".h2h-*")
	if err != nil {
		return fmt.Errorf("creating temporary destination file: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
	}
	defer func() {
		if err != nil {
			cleanup()
		}
	}()

	// Convert content
	if err = fp.converter.ConvertMarkdown(srcFile, tmpFile); err != nil {
		return err
	}
	if err = tmpFile.Chmod(srcInfo.Mode().Perm()); err != nil {
		return fmt.Errorf("setting destination permissions: %w", err)
	}
	if err = tmpFile.Close(); err != nil {
		return fmt.Errorf("closing temporary destination file: %w", err)
	}
	if err = os.Rename(tmpPath, dstPath); err != nil {
		return fmt.Errorf("replacing destination file: %w", err)
	}
	return nil
}

// ConvertPosts converts all Markdown posts in the source directory to the target format
func ConvertPosts(srcDir, dstDir string, cfg *Config) error {
	if cfg == nil {
		cfg = NewDefaultConfig()
	}

	if err := validateConfig(cfg); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	// Ensure destination directory exists
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return fmt.Errorf("creating destination directory %s: %w", dstDir, err)
	}

	// Create converter
	converter, err := NewMarkdownConverter(cfg)
	if err != nil {
		return fmt.Errorf("creating markdown converter: %w", err)
	}

	// Create file processor
	processor := NewFileProcessor(converter, srcDir, dstDir, cfg.FileExtension)

	// Setup error handling
	var (
		mu               sync.Mutex
		conversionErrors []*ConversionError
	)

	// Setup errgroup for concurrent processing
	g, ctx := errgroup.WithContext(context.Background())
	g.SetLimit(cfg.MaxConcurrency)

	// Track processed files count
	var fileCount atomic.Int64

	// Collect matching files first to avoid file system bottlenecks
	var files []string
	srcAbs, err := filepath.Abs(srcDir)
	if err != nil {
		return fmt.Errorf("getting absolute source path: %w", err)
	}
	dstAbs, err := filepath.Abs(dstDir)
	if err != nil {
		return fmt.Errorf("getting absolute destination path: %w", err)
	}
	err = filepath.WalkDir(srcDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			absPath, absErr := filepath.Abs(path)
			if absErr == nil && dstAbs != srcAbs && absPath == dstAbs {
				return filepath.SkipDir
			}
			return nil
		}

		if strings.EqualFold(filepath.Ext(path), cfg.FileExtension) {
			files = append(files, path)
		}
		return nil
	})

	if err != nil {
		return fmt.Errorf("walking source directory %s: %w", srcDir, err)
	}

	// Process files concurrently
	for _, path := range files {
		path := path // Capture loop variable
		g.Go(func() error {
			if err := processor.ProcessFile(ctx, path); err != nil {
				mu.Lock()
				conversionErrors = append(conversionErrors, &ConversionError{SourceFile: path, Err: err})
				mu.Unlock()
				return nil // Continue processing other files
			}
			fileCount.Add(1)
			return nil
		})
	}

	// Wait for all goroutines to complete
	if err := g.Wait(); err != nil {
		return err
	}

	// Report results
	fmt.Printf("Processed %d files\n", fileCount.Load())

	// Report errors (if any)
	if len(conversionErrors) > 0 {
		sort.Slice(conversionErrors, func(i, j int) bool {
			return conversionErrors[i].SourceFile < conversionErrors[j].SourceFile
		})
		for _, err := range conversionErrors {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		return fmt.Errorf("encountered %d errors during conversion", len(conversionErrors))
	}

	return nil
}
